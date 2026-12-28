package engine

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"masir/internal/model"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/log"
	singbufio "github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

const (
	netbirdType = "netbird"
	// NetBirdProgram lies next to this service. See the folder netbird of the
	// repository for the reason that it is a program of its own.
	NetBirdProgram = "app.masir.netbird"
	// The user "nobody" of macOS. NetBird needs no rights on this Mac.
	nobody = ^uint32(1)
)

type netbirdOptions struct {
	Folder     string `json:"folder"`
	ID         string `json:"id"`
	Management string `json:"management"`
	SetupKey   string `json:"setup_key"`
}

// NetBirdFile keeps the identity of this Mac in the network of one exit.
func NetBirdFile(folder, id string) string { return filepath.Join(folder, "netbird", id+".json") }

// netbirdReport has the same form as report in netbird/main.go.
type netbirdReport struct {
	Status   string         `json:"status"`
	Error    string         `json:"error"`
	SignIn   string         `json:"signIn"`
	Address  string         `json:"address"`
	Networks []netip.Prefix `json:"networks"`
	Domains  []string       `json:"domains"`
	AllNames bool           `json:"allNames"`
}

// netbird is an outbound of sing-box that sends its connections through the
// NetBird program.
type netbird struct {
	outbound.Adapter
	options netbirdOptions
	network adapter.NetworkManager
	program string
	socket  string
	stop    context.CancelFunc
	done    chan struct{}

	mu     sync.Mutex
	report netbirdReport
	since  time.Time
	input  io.Writer
}

func newNetBird(ctx context.Context, _ adapter.Router, _ log.ContextLogger, tag string, options netbirdOptions) (adapter.Outbound, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return &netbird{
		Adapter: outbound.NewAdapter(netbirdType, tag, []string{N.NetworkTCP, N.NetworkUDP}, nil),
		options: options, network: service.FromContext[adapter.NetworkManager](ctx),
		program: filepath.Join(filepath.Dir(executable), NetBirdProgram),
		socket:  strings.TrimSuffix(NetBirdFile(options.Folder, options.ID), ".json") + ".sock",
		report:  netbirdReport{Status: model.StatusConnecting}, done: make(chan struct{}),
	}, nil
}

func (n *netbird) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStatePostStart {
		return nil
	}
	folder := filepath.Dir(n.socket)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	if os.Geteuid() == 0 {
		// The folder above holds the secrets of Masir. Nobody may pass it, but not look into it.
		if err := os.Chmod(n.options.Folder, 0o711); err != nil { // #nosec G302
			return err
		}
		if err := os.Chown(folder, int(nobody), int(nobody)); err != nil {
			return err
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	n.stop = stop
	go n.keep(ctx)
	scope.Add(func() error {
		stop()
		<-n.done
		return nil
	})
	return nil
}

// keep starts the program again if it ends by itself.
func (n *netbird) keep(ctx context.Context) {
	defer close(n.done)
	for {
		err := n.run(ctx)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			err = errors.New("the NetBird program ended")
		}
		log.Error("netbird: ", err)
		n.set(netbirdReport{Status: model.StatusError, Error: err.Error()})
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
}

func (n *netbird) run(ctx context.Context) error {
	if err := os.Remove(n.socket); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	command := exec.Command(n.program) // #nosec G204
	command.Env = []string{"HOME=" + filepath.Dir(n.socket), "PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	command.Dir = "/"
	command.Stderr = os.Stderr
	if os.Geteuid() == 0 {
		command.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: nobody, Gid: nobody}}
	}
	input, err := command.StdinPipe()
	if err != nil {
		return err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}
	name, _ := os.Hostname()
	settings := map[string]string{
		"socket": n.socket, "file": NetBirdFile(n.options.Folder, n.options.ID), "management": n.options.Management, "setupKey": n.options.SetupKey,
		"name": strings.TrimSuffix(name, ".local") + "-masir", "interface": n.card(),
	}
	if err := json.NewEncoder(input).Encode(settings); err != nil {
		log.Error("netbird: ", err)
	}
	n.mu.Lock()
	n.input = input
	n.mu.Unlock()

	// The program ends when its input closes. If it does not, it is killed.
	release := context.AfterFunc(ctx, func() {
		input.Close()
		time.AfterFunc(8*time.Second, func() { _ = command.Process.Kill() })
	})
	defer release()
	for lines := bufio.NewScanner(output); lines.Scan(); {
		var report netbirdReport
		if err := json.Unmarshal(lines.Bytes(), &report); err != nil {
			log.Error("netbird: ", err)
			continue
		}
		n.set(report)
	}
	return command.Wait()
}

func (n *netbird) set(report netbirdReport) {
	// The way to the internet is no internal network, also when a company offers one.
	report.Networks = slices.DeleteFunc(report.Networks, func(network netip.Prefix) bool { return network.Bits() < 2 })
	n.mu.Lock()
	defer n.mu.Unlock()
	if report.Status != model.StatusConnected {
		n.since = time.Time{}
	} else if n.since.IsZero() {
		n.since = time.Now()
	}
	n.report = report
}

// card is the network card that has the internet now.
func (n *netbird) card() string {
	if monitor := n.network.InterfaceMonitor(); monitor != nil {
		if card := monitor.DefaultInterface(); card != nil {
			return card.Name
		}
	}
	return ""
}

func (n *netbird) InterfaceUpdated(context.Context) {
	if card := n.card(); card != "" {
		_ = n.command(map[string]any{"interface": card})
	}
}

func (n *netbird) command(value map[string]any) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.input == nil {
		return errors.New("NetBird is not running")
	}
	return json.NewEncoder(n.input).Encode(value)
}

func (n *netbird) live() model.ExitLive {
	n.mu.Lock()
	defer n.mu.Unlock()
	live := model.ExitLive{Status: n.report.Status, Error: n.report.Error}
	if n.report.SignIn != "" {
		id := sha256.Sum256([]byte(n.report.SignIn))
		live.Challenge = &model.Challenge{ID: hex.EncodeToString(id[:8]), Browser: &model.BrowserSignIn{URL: n.report.SignIn}}
	}
	return live
}

func (n *netbird) info() tunnelInfo {
	n.mu.Lock()
	defer n.mu.Unlock()
	return tunnelInfo{address: n.report.Address, since: n.since, networks: n.report.Networks, domains: n.report.Domains}
}

// knows reports whether the DNS of NetBird answers this name: its own names
// only, or any name.
func (n *netbird) knows(domain string) (own, any bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	own = ownName(domain, n.report.Domains)
	return own, own || n.report.AllNames
}

func (n *netbird) lookup(ctx context.Context, domain string) ([]netip.Addr, error) {
	conn, answer, err := n.open(ctx, "name", net.JoinHostPort(domain, "1"))
	if err != nil {
		return nil, err
	}
	conn.Close()
	address, err := netip.ParseAddrPort(answer)
	return []netip.Addr{address.Addr().Unmap()}, err
}

// open asks the program for one connection. The form is in netbird/flows.go.
func (n *netbird) open(ctx context.Context, kind, address string) (net.Conn, string, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", n.socket)
	if err != nil {
		return nil, "", errors.New("NetBird is not connected")
	}
	fail := func(err error) (net.Conn, string, error) {
		conn.Close()
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, "", err
	}
	release := context.AfterFunc(ctx, func() { conn.Close() })
	raw, _ := json.Marshal(map[string]string{"kind": kind, "address": address})
	if err := writeFrame(conn, raw); err != nil {
		return fail(err)
	}
	if raw, err = readFrame(conn); err != nil {
		return fail(err)
	}
	var answer struct{ Error, Address string }
	if err := json.Unmarshal(raw, &answer); err != nil {
		return fail(err)
	}
	if answer.Error != "" {
		return fail(errors.New(answer.Error))
	}
	if !release() {
		return fail(ctx.Err())
	}
	return conn, answer.Address, nil
}

func (n *netbird) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	if N.NetworkName(network) == N.NetworkUDP {
		packets, err := n.ListenPacket(ctx, destination)
		if err != nil {
			return nil, err
		}
		return singbufio.NewBindPacketConn(packets, destination), nil
	}
	conn, _, err := n.open(ctx, "tcp", destination.String())
	return conn, err
}

func (n *netbird) ListenPacket(ctx context.Context, _ M.Socksaddr) (net.PacketConn, error) {
	conn, _, err := n.open(ctx, "udp", "")
	if err != nil {
		return nil, err
	}
	return &netbirdPackets{Conn: conn, reader: bufio.NewReaderSize(conn, 1<<16)}, nil
}

// netbirdPackets carries packets with their address over the socket.
type netbirdPackets struct {
	net.Conn
	reader *bufio.Reader
}

func (c *netbirdPackets) ReadFrom(p []byte) (int, net.Addr, error) {
	frame, err := readFrame(c.reader)
	if err != nil {
		return 0, nil, err
	}
	if len(frame) < 18 {
		return 0, nil, io.ErrUnexpectedEOF
	}
	from := netip.AddrPortFrom(netip.AddrFrom16([16]byte(frame[:16])).Unmap(), binary.BigEndian.Uint16(frame[16:]))
	return copy(p, frame[18:]), net.UDPAddrFromAddrPort(from), nil
}

func (c *netbirdPackets) WriteTo(p []byte, address net.Addr) (int, error) {
	target := M.SocksaddrFromNet(address)
	if !target.Addr.IsValid() || len(p)+18 > 0xffff {
		return 0, syscall.EINVAL
	}
	ip := target.Addr.As16()
	frame := binary.BigEndian.AppendUint16(append(make([]byte, 0, len(p)+18), ip[:]...), target.Port)
	if err := writeFrame(c.Conn, append(frame, p...)); err != nil {
		return 0, err
	}
	return len(p), nil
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
	_, err := w.Write(append(binary.BigEndian.AppendUint16(make([]byte, 0, len(frame)+2), uint16(len(frame))), frame...)) // #nosec G115
	return err
}
