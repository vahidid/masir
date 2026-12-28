package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"time"

	"github.com/netbirdio/netbird/client/embed"
)

// request opens one connection through NetBird. Each connection of the socket
// starts with it. The other side is in internal/engine/netbird.go.
type request struct {
	// Kind is tcp, udp (packets to any address) or name (only finds the address).
	Kind    string `json:"kind"`
	Address string `json:"address"` // host:port
}

type answer struct {
	Error   string `json:"error,omitempty"`
	Address string `json:"address,omitempty"`
}

func serve(listener net.Listener, current *current) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go handle(conn, current)
	}
}

func handle(conn net.Conn, current *current) {
	defer conn.Close()
	var asked request
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	raw, err := readFrame(conn)
	if err != nil || json.Unmarshal(raw, &asked) != nil {
		return
	}
	_ = conn.SetReadDeadline(time.Time{})
	reply := func(a answer) error {
		raw, _ := json.Marshal(a)
		return writeFrame(conn, raw)
	}
	client := current.get()
	if client == nil {
		_ = reply(answer{Error: "NetBird is not connected"})
		return
	}
	target, found, err := open(client, current, asked)
	if err != nil {
		_ = reply(answer{Error: err.Error()})
		return
	}
	if target != nil {
		defer target.Close()
	}
	if err := reply(found); err != nil || target == nil {
		return
	}
	if packets, ok := target.(net.PacketConn); ok && asked.Kind == "udp" {
		copyPackets(conn, packets)
		return
	}
	copyStream(conn, target.(net.Conn))
}

func open(client *embed.Client, current *current, asked request) (io.Closer, answer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	switch asked.Kind {
	case "tcp":
		conn, err := client.DialContext(ctx, "tcp", asked.Address)
		return conn, answer{}, err
	case "udp":
		packets, err := client.ListenUDP(":0")
		return packets, answer{}, err
	case "name":
		host, _, err := net.SplitHostPort(asked.Address)
		if err != nil {
			return nil, answer{}, err
		}
		if servers := current.serversFor(host); len(servers) > 0 {
			address, err := lookup(ctx, client, servers, host)
			return nil, answer{Address: netip.AddrPortFrom(address, 1).String()}, err
		}
		// The network of NetBird resolves the name; opening udp sends nothing.
		conn, err := client.DialContext(ctx, "udp", asked.Address)
		if err != nil {
			return nil, answer{}, err
		}
		defer conn.Close()
		return nil, answer{Address: conn.RemoteAddr().String()}, nil
	}
	return nil, answer{}, errors.New("unknown request")
}

// lookup asks DNS servers inside the network. The library asks them outside
// the tunnel, where they do not answer.
func lookup(ctx context.Context, client *embed.Client, servers []netip.AddrPort, host string) (address netip.Addr, err error) {
	for _, server := range servers {
		resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return client.DialContext(ctx, network, server.String())
		}}
		attempt, cancel := context.WithTimeout(ctx, 4*time.Second)
		var found []netip.Addr
		for _, family := range []string{"ip4", "ip6"} {
			if found, err = resolver.LookupNetIP(attempt, family, host+"."); err == nil && len(found) > 0 {
				break
			}
		}
		cancel()
		if err == nil && len(found) > 0 {
			return found[0], nil
		}
	}
	return address, err
}

func copyStream(a, b net.Conn) {
	done := make(chan struct{}, 2)
	oneWay := func(to, from net.Conn) {
		_, err := io.Copy(to, from)
		if half, ok := to.(interface{ CloseWrite() error }); ok && err == nil {
			_ = half.CloseWrite()
		} else {
			to.Close()
			from.Close()
		}
		done <- struct{}{}
	}
	go oneWay(a, b)
	go oneWay(b, a)
	<-done
	<-done
}

// copyPackets moves packets with their address: 16 bytes for the address, 2
// for the port, then the content.
func copyPackets(conn net.Conn, packets net.PacketConn) {
	go func() {
		defer conn.Close()
		buffer := make([]byte, 1<<16)
		for {
			n, from, err := packets.ReadFrom(buffer[18:])
			if err != nil {
				return
			}
			source, err := netip.ParseAddrPort(from.String())
			if err != nil || n+18 > 0xffff {
				continue
			}
			address := source.Addr().As16()
			copy(buffer, address[:])
			binary.BigEndian.PutUint16(buffer[16:], source.Port())
			if writeFrame(conn, buffer[:18+n]) != nil {
				return
			}
		}
	}()
	defer packets.Close()
	reader := bufio.NewReaderSize(conn, 1<<16)
	for {
		frame, err := readFrame(reader)
		if err != nil || len(frame) < 18 {
			return
		}
		target := net.UDPAddrFromAddrPort(netip.AddrPortFrom(netip.AddrFrom16([16]byte(frame[:16])).Unmap(), binary.BigEndian.Uint16(frame[16:])))
		_, _ = packets.WriteTo(frame[18:], target)
	}
}

// A frame is its length in 2 bytes, then the content.
func readFrame(r io.Reader) ([]byte, error) {
	var size [2]byte
	if _, err := io.ReadFull(r, size[:]); err != nil {
		return nil, err
	}
	frame := make([]byte, binary.BigEndian.Uint16(size[:]))
	_, err := io.ReadFull(r, frame)
	return frame, err
}

func writeFrame(w io.Writer, frame []byte) error {
	_, err := w.Write(append(binary.BigEndian.AppendUint16(make([]byte, 0, len(frame)+2), uint16(len(frame))), frame...))
	return err
}
