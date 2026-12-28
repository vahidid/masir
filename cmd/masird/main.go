// Command masird is the background service of Masir. launchd runs it as root,
// because only root can create the network tunnel.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"masir/internal/daemon"
	"masir/internal/engine"
	"masir/internal/model"
	"masir/lists"
)

func main() {
	folder := flag.String("folder", "/Library/Application Support/Masir", "settings folder")
	socket := flag.String("socket", "/var/run/masir.sock", "socket path")
	uid := flag.Int("uid", os.Getuid(), "user that may use the service")
	proxy := flag.Uint("proxy", 0, "for tests: use a local proxy on this port, not the system tunnel")
	source := flag.String("lists", "", "for tests: address of the site lists")
	version := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *version {
		fmt.Println(model.Version)
		return
	}
	sources := lists.Sources
	if *source != "" {
		sources = []string{*source}
	}
	if err := run(*folder, *socket, *uid, uint16(*proxy), sources); err != nil {
		log.Fatal(err)
	}
}

func run(folder, socket string, uid int, proxy uint16, sources []string) error {
	syscall.Umask(0o077)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	if err := os.Remove(socket); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	// The umask made the socket private to root. Give it to the one user who
	// installed the service.
	if err := os.Chown(socket, uid, -1); err != nil {
		return err
	}
	server, err := daemon.New(folder, engine.Options{ProxyPort: proxy}, sources)
	if err != nil {
		return err
	}
	web := &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = web.Close()
	}()
	if err := web.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return errors.Join(err, server.Close())
	}
	return server.Close()
}
