package engine

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"masir/internal/model"

	M "github.com/sagernet/sing/common/metadata"
)

// The test plays the NetBird program: the engine starts this file by its other name.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == NetBirdProgram {
		playNetBird()
		return
	}
	os.Exit(m.Run())
}

func playNetBird() {
	input := bufio.NewScanner(os.Stdin)
	input.Scan()
	var settings struct{ Socket, File, SetupKey, Management string }
	_ = json.Unmarshal(input.Bytes(), &settings)
	listener, err := net.Listen("unix", settings.Socket)
	if err != nil {
		os.Exit(1)
	}
	if settings.SetupKey == "crash" {
		os.Exit(1)
	}
	connected := `{"status":"connected","address":"100.90.0.5","networks":["100.90.0.0/16","10.60.0.0/16","0.0.0.0/0"],"domains":["corp.example"]}`
	if settings.SetupKey != "" {
		fmt.Println(connected)
	} else {
		fmt.Println(`{"status":"auth","signIn":"https://` + settings.Management + `/auth"}`)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				raw, _ := readFrame(conn)
				var asked struct{ Kind, Address string }
				_ = json.Unmarshal(raw, &asked)
				switch {
				case asked.Kind == "name":
					_ = writeFrame(conn, []byte(`{"address":"127.0.0.1:1"}`))
				case asked.Kind == "udp": // sends every packet back
					_ = writeFrame(conn, []byte(`{}`))
					for {
						frame, err := readFrame(conn)
						if err != nil || writeFrame(conn, frame) != nil {
							return
						}
					}
				default:
					target, err := net.Dial("tcp", asked.Address)
					if err != nil {
						_ = writeFrame(conn, []byte(`{"error":"connection refused"}`))
						return
					}
					defer target.Close()
					_ = writeFrame(conn, []byte(`{}`))
					go func() { _, _ = io.Copy(target, conn) }()
					_, _ = io.Copy(conn, target)
				}
			}()
		}
	}()
	for input.Scan() {
		if strings.Contains(input.Text(), "cancel") {
			fmt.Println(`{"status":"error","error":"login was not completed"}`)
		}
	}
}

func startNetBird(t *testing.T, exit model.Exit) runningExit {
	t.Helper()
	executable, _ := os.Executable()
	program := filepath.Join(filepath.Dir(executable), NetBirdProgram)
	if err := os.Symlink(executable, program); err != nil && !os.IsExist(err) {
		t.Fatal(err)
	}
	folder, err := os.MkdirTemp("/tmp", "masir") // the path of a socket must be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(folder) })
	exit.Kind = model.KindNetBird
	running, err := startExit(exit, folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { running.Close() })
	return running
}

func TestNetBird(t *testing.T) {
	web := hello(t)
	exit := startNetBird(t, model.Exit{ID: "nb", Password: "key"})
	if status := waitStatus(t, exit, model.StatusConnected); status.Address != "100.90.0.5" || status.Since == nil {
		t.Errorf("status %+v", status)
	}
	if got := fetch(t, exit, web.URL); got != "hello" {
		t.Errorf("got %q", got)
	}
	if got := fetch(t, exit, strings.Replace(web.URL, "127.0.0.1", "git.corp.example", 1)); got != "hello" {
		t.Errorf("by name: got %q", got)
	}
	if !exit.Internal("git.corp.example", noAddress) || !exit.Internal("", netip.MustParseAddr("10.60.1.1")) || exit.Internal("", netip.MustParseAddr("8.8.8.8")) {
		t.Error("the networks of NetBird are not right")
	}

	target := M.ParseSocksaddr("100.90.0.9:53")
	packets, _, err := exit.ListenPacket(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	defer packets.Close()
	_ = packets.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := packets.WriteTo([]byte("ping"), target.UDPAddr()); err != nil {
		t.Fatal(err)
	}
	buffer := make([]byte, 100)
	n, from, err := packets.ReadFrom(buffer)
	if err != nil || string(buffer[:n]) != "ping" || from.String() != target.String() {
		t.Errorf("%q from %v: %v", buffer[:n], from, err)
	}
	if _, err := exit.DialContext(t.Context(), "tcp", M.ParseSocksaddr(fmt.Sprintf("127.0.0.1:%d", freePort(t)))); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("error %v", err)
	}
}

func TestNetBirdSignIn(t *testing.T) {
	exit := startNetBird(t, model.Exit{ID: "nb", Server: "nb.example"})
	challenge := waitStatus(t, exit, model.StatusAuth).Challenge
	if challenge == nil || challenge.Browser == nil || challenge.Browser.URL != "https://nb.example/auth" {
		t.Fatalf("challenge %+v", challenge)
	}
	if err := exit.Answer(model.ChallengeAnswer{ID: challenge.ID, Cancel: true}); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); exit.Status().Status != model.StatusError; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("status %+v", exit.Status())
		}
	}
}

func TestNetBirdCrash(t *testing.T) {
	exit := startNetBird(t, model.Exit{ID: "nb", Password: "crash"})
	for deadline := time.Now().Add(5 * time.Second); exit.Status().Status != model.StatusError; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("status %+v", exit.Status())
		}
	}
	if _, err := exit.DialContext(t.Context(), "tcp", M.ParseSocksaddr("127.0.0.1:1")); err == nil {
		t.Error("a connection without NetBird must fail")
	}
}
