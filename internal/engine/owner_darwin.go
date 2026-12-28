package engine

/*
#include <dlfcn.h>
#include <arpa/inet.h>
#include <libproc.h>
#include <stdlib.h>
#include <sys/types.h>

// The system uses this call to show "Safari" for the helper processes that
// load Safari's pages. It is not in the public headers, so look it up at run
// time and fall back to the process itself.
static pid_t masir_responsible_pid(pid_t pid) {
	static pid_t (*lookup)(pid_t);
	static int loaded;
	if (!loaded) {
		lookup = (pid_t (*)(pid_t))dlsym(RTLD_DEFAULT, "responsibility_get_pid_responsible_for_pid");
		loaded = 1;
	}
	return lookup ? lookup(pid) : pid;
}

// masir_socket_owner asks every process for its sockets. It is slower than the
// socket table, but macOS 27 hides that table from some programs.
static pid_t masir_socket_owner(int udp, uint16_t port) {
	int size = proc_listpids(PROC_ALL_PIDS, 0, NULL, 0);
	if (size <= 0) return 0;
	size += 64 * sizeof(pid_t);
	pid_t *pids = malloc(size), found = 0;
	size = proc_listpids(PROC_ALL_PIDS, 0, pids, size);
	struct proc_fdinfo *files = NULL;
	int capacity = 0;
	for (int i = 0; i < size / (int)sizeof(pid_t) && !found; i++) {
		if (pids[i] <= 0) continue;
		int need = proc_pidinfo(pids[i], PROC_PIDLISTFDS, 0, NULL, 0);
		if (need <= 0) continue;
		if (need > capacity) {
			capacity = need * 2;
			files = reallocf(files, capacity);
			if (!files) break;
		}
		int got = proc_pidinfo(pids[i], PROC_PIDLISTFDS, 0, files, capacity);
		for (int j = 0; j < got / (int)sizeof(struct proc_fdinfo); j++) {
			if (files[j].proc_fdtype != PROX_FDTYPE_SOCKET) continue;
			struct socket_fdinfo info;
			if (proc_pidfdinfo(pids[i], files[j].proc_fd, PROC_PIDFDSOCKETINFO, &info, sizeof info) < (int)sizeof info) continue;
			struct in_sockinfo *in = NULL;
			if (!udp && info.psi.soi_kind == SOCKINFO_TCP) in = &info.psi.soi_proto.pri_tcp.tcpsi_ini;
			if (udp && info.psi.soi_kind == SOCKINFO_IN && info.psi.soi_protocol == IPPROTO_UDP) in = &info.psi.soi_proto.pri_in;
			if (in && ntohs((uint16_t)in->insi_lport) == port) {
				found = pids[i];
				break;
			}
		}
	}
	free(files);
	free(pids);
	return found;
}
*/
import "C"

import (
	"encoding/binary"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The socket table layout below follows sing-box (GPL-3.0),
// common/process/searcher_darwin_shared.go. Masir needs the process ID as
// well, which that package does not return.
const (
	socketHeader  = 24
	socketSize    = 408 // macOS 13 and later
	socketTCPSize = 208
	socketOffset  = 104
	socketLocal   = 18
	socketFlags   = 44
	socketAddress = 64
	socketPID     = 68
)

type owner struct {
	path        string // executable that opened the connection
	responsible string // app that this executable works for
}

type socketKey struct {
	udp  bool
	port uint16
}

type ownerFinder struct {
	mu     sync.Mutex
	loaded map[bool]time.Time
	pids   map[socketKey]map[netip.Addr]uint32
}

func newOwnerFinder() *ownerFinder {
	return &ownerFinder{loaded: map[bool]time.Time{}, pids: map[socketKey]map[netip.Addr]uint32{}}
}

func (f *ownerFinder) find(udp bool, source netip.AddrPort) (owner, bool) {
	address := source.Addr().Unmap()
	f.mu.Lock()
	defer f.mu.Unlock()
	pid, found := f.lookup(udp, address, source.Port())
	if !found || time.Since(f.loaded[udp]) > 200*time.Millisecond {
		if f.load(udp) == nil {
			pid, found = f.lookup(udp, address, source.Port())
		}
	}
	if !found {
		pid = scanOwner(udp, source.Port())
		found = pid != 0
	}
	if !found || pid == 0 {
		return owner{}, false
	}
	result := owner{path: processPath(pid)}
	if parent := uint32(C.masir_responsible_pid(C.pid_t(pid))); parent != 0 && parent != pid {
		result.responsible = processPath(parent)
	}
	return result, result.path != ""
}

func (f *ownerFinder) lookup(udp bool, address netip.Addr, port uint16) (uint32, bool) {
	entries := f.pids[socketKey{udp, port}]
	if pid, ok := entries[address]; ok {
		return pid, true
	}
	if udp { // an unconnected UDP socket has no local address
		for _, any := range []netip.Addr{netip.IPv4Unspecified(), netip.IPv6Unspecified()} {
			if pid, ok := entries[any]; ok {
				return pid, true
			}
		}
	}
	return 0, false
}

func (f *ownerFinder) load(udp bool) error {
	name, size := "net.inet.tcp.pcblist_n", socketSize+socketTCPSize
	if udp {
		name, size = "net.inet.udp.pcblist_n", socketSize
	}
	table, err := unix.SysctlRaw(name)
	if err != nil {
		return err
	}
	for key := range f.pids {
		if key.udp == udp {
			delete(f.pids, key)
		}
	}
	for i := socketHeader; i+size <= len(table); i += size {
		entry := table[i : i+size]
		var address netip.Addr
		switch flags := entry[socketFlags]; {
		case flags&1 != 0:
			address = netip.AddrFrom4([4]byte(entry[socketAddress+12 : socketAddress+16]))
		case flags&2 != 0:
			address = netip.AddrFrom16([16]byte(entry[socketAddress : socketAddress+16])).Unmap()
		default:
			continue
		}
		key := socketKey{udp, binary.BigEndian.Uint16(entry[socketLocal:])}
		if f.pids[key] == nil {
			f.pids[key] = map[netip.Addr]uint32{}
		}
		f.pids[key][address] = binary.NativeEndian.Uint32(entry[socketOffset+socketPID:])
	}
	f.loaded[udp] = time.Now()
	return nil
}

func scanOwner(udp bool, port uint16) uint32 {
	kind := C.int(0)
	if udp {
		kind = 1
	}
	return uint32(C.masir_socket_owner(kind, C.uint16_t(port)))
}

func processPath(pid uint32) string {
	var buffer [C.PROC_PIDPATHINFO_MAXSIZE]byte
	n := C.proc_pidpath(C.int(pid), unsafe.Pointer(&buffer[0]), C.uint32_t(len(buffer)))
	if n <= 0 {
		return ""
	}
	return cleanAppPath(string(buffer[:n]))
}

// cleanAppPath removes the sealed-volume prefix that macOS shows for Safari
// and other system apps, so that a path from the Applications folder matches.
func cleanAppPath(path string) string {
	for _, prefix := range []string{"/System/Volumes/Preboot/Cryptexes/App", "/System/Cryptexes/App"} {
		if rest, ok := strings.CutPrefix(path, prefix); ok {
			path = rest
			break
		}
	}
	return path
}

// rulePath resolves the path that the user picked to the form that running
// processes report.
func rulePath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return cleanAppPath(filepath.Clean(path))
}

// display returns the outermost app bundle of a connection, or the program
// itself, with a readable name.
func (o owner) display() (name, path string) {
	if o.path == "" {
		return "", ""
	}
	path = o.path
	if o.responsible != "" {
		path = o.responsible
	}
	if i := strings.Index(path, ".app/"); i >= 0 {
		path = path[:i+4]
	}
	return strings.TrimSuffix(filepath.Base(path), ".app"), path
}
