package engine

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"masir/internal/model"

	"github.com/sagernet/sing/common/bufio"
	N "github.com/sagernet/sing/common/network"
)

const (
	keepClosed = 8 * time.Second // closed connections stay visible this long
	keepUsage  = 31              // days of history
)

// meter counts one thing: an exit, a rule, an app or everything.
type meter struct {
	up, down         atomic.Int64
	lastUp, lastDown int64
	speedUp, speed   int64
	dayUp, dayDown   int64 // counters at the start of the day
	savedUp, saved   int64 // usage of today from before this start
}

func (m *meter) add(up, down int64) {
	m.up.Add(up)
	m.down.Add(down)
}

func (m *meter) tick() {
	up, down := m.up.Load(), m.down.Load()
	m.speedUp, m.speed = up-m.lastUp, down-m.lastDown
	m.lastUp, m.lastDown = up, down
}

func (m *meter) today() (up, down int64) {
	return m.savedUp + m.lastUp - m.dayUp, m.saved + m.lastDown - m.dayDown
}

func (m *meter) traffic() model.Traffic {
	up, down := m.today()
	return model.Traffic{Up: m.speedUp, Down: m.speed, TodayUp: up, TodayDown: down}
}

type flow struct {
	info             model.Conn
	domain           string
	addr             netip.Addr
	who              owner
	up, down         atomic.Int64
	lastUp, lastDown int64
	closed           time.Time
	closer           io.Closer
	meters           []*meter
}

func (f *flow) count(up, down int64) {
	f.up.Add(up)
	f.down.Add(down)
	for _, m := range f.meters {
		m.add(up, down)
	}
}

type usage map[string][2]int64

type stats struct {
	mu     sync.Mutex
	nextID uint64
	flows  map[uint64]*flow
	meters map[string]*meter
	file   string
	day    string
	days   map[string]usage
}

func newStats(file string) *stats {
	s := &stats{flows: map[uint64]*flow{}, meters: map[string]*meter{}, file: file, day: today(), days: map[string]usage{}}
	if raw, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(raw, &s.days)
	}
	if s.days == nil {
		s.days = map[string]usage{}
	}
	return s
}

func today() string { return time.Now().Format(time.DateOnly) }

func (s *stats) meter(key string) *meter {
	m := s.meters[key]
	if m == nil {
		m = &meter{}
		saved := s.days[s.day][key]
		m.savedUp, m.saved = saved[0], saved[1]
		s.meters[key] = m
	}
	return m
}

func (s *stats) open(f *flow) *flow {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	f.info.ID = s.nextID
	f.info.Start = time.Now()
	f.meters = []*meter{s.meter("total"), s.meter("exit:" + f.info.Exit), s.meter("rule:" + f.info.Rule), s.meter("app:" + f.info.AppPath)}
	s.flows[f.info.ID] = f
	return f
}

func (s *stats) close(f *flow, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f.closed.IsZero() {
		f.closed = time.Now()
		if err != nil && !errors.Is(err, errHTTP3) { // the browser takes HTTP/2: nothing went wrong
			f.info.Error = err.Error()
		}
	}
}

// tick runs every second.
func (s *stats) tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.meters {
		m.tick()
	}
	for id, f := range s.flows {
		up, down := f.up.Load(), f.down.Load()
		f.info.Up, f.info.Down = up-f.lastUp, down-f.lastDown
		f.lastUp, f.lastDown = up, down
		f.info.TotalUp, f.info.TotalDown = up, down
		if !f.closed.IsZero() && time.Since(f.closed) > keepClosed {
			delete(s.flows, id)
		}
	}
	if day := today(); day != s.day {
		s.record()
		s.day = day
		for _, m := range s.meters {
			m.savedUp, m.saved, m.dayUp, m.dayDown = 0, 0, m.lastUp, m.lastDown
		}
	}
}

// record copies today's numbers into the history. The caller holds the lock.
func (s *stats) record() {
	current := s.days[s.day]
	if current == nil {
		current = usage{}
		s.days[s.day] = current
	}
	for key, m := range s.meters {
		if up, down := m.today(); up+down > 0 {
			current[key] = [2]int64{up, down}
		}
	}
	names := make([]string, 0, len(s.days))
	for name := range s.days {
		names = append(names, name)
	}
	slices.Sort(names)
	for len(names) > keepUsage {
		delete(s.days, names[0])
		names = names[1:]
	}
}

func (s *stats) save() error {
	s.mu.Lock()
	s.record()
	raw, err := json.Marshal(s.days)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return WriteFile(s.file, raw)
}

// WriteFile replaces a private file in one step.
func WriteFile(path string, data []byte) error {
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func (s *stats) fill(live *model.Live) {
	s.mu.Lock()
	defer s.mu.Unlock()
	live.Total = s.meter("total").traffic()
	live.Rules, live.Apps = map[string]model.Traffic{}, map[string]model.Traffic{}
	for key, m := range s.meters {
		kind, id, _ := strings.Cut(key, ":")
		switch kind {
		case "exit":
			exit := live.Exits[id]
			exit.Traffic = m.traffic()
			live.Exits[id] = exit
		case "rule":
			live.Rules[id] = m.traffic()
		case "app":
			live.Apps[id] = m.traffic()
		}
	}
	live.Conns = make([]model.Conn, 0, len(s.flows))
	for _, f := range s.flows {
		live.Conns = append(live.Conns, f.info)
	}
	slices.SortFunc(live.Conns, func(a, b model.Conn) int { return int(b.ID) - int(a.ID) })
	const limit = 500
	if len(live.Conns) > limit {
		live.Conns = live.Conns[:limit]
	}
}

// closeChanged ends connections that would now take another exit, so that a
// new rule works at once.
func (s *stats) closeChanged(decide func(*flow) string) {
	s.mu.Lock()
	var stale []io.Closer
	for _, f := range s.flows {
		if f.closed.IsZero() && f.closer != nil && decide(f) != f.info.Exit {
			stale = append(stale, f.closer)
		}
	}
	s.mu.Unlock()
	for _, closer := range stale {
		_ = closer.Close()
	}
}

type countedConn struct {
	net.Conn
	once sync.Once
	done func()
}

// Upstream lets the engine reach half-close support of the inner connection.
func (c *countedConn) Upstream() any { return c.Conn }

func (c *countedConn) Close() error {
	c.once.Do(c.done)
	return c.Conn.Close()
}

func (s *stats) wrapConn(conn net.Conn, f *flow) net.Conn {
	counted := bufio.NewCounterConn(conn,
		[]N.CountFunc{func(n int64) { f.count(0, n) }},
		[]N.CountFunc{func(n int64) { f.count(n, 0) }})
	wrapped := &countedConn{Conn: counted, done: func() { s.close(f, nil) }}
	s.setCloser(f, wrapped)
	return wrapped
}

type countedPacketConn struct {
	net.PacketConn
	flow *flow
	once sync.Once
	done func()
}

func (c *countedPacketConn) ReadFrom(p []byte) (int, net.Addr, error) {
	n, addr, err := c.PacketConn.ReadFrom(p)
	c.flow.count(0, int64(n))
	return n, addr, err
}

func (c *countedPacketConn) WriteTo(p []byte, addr net.Addr) (int, error) {
	n, err := c.PacketConn.WriteTo(p, addr)
	c.flow.count(int64(n), 0)
	return n, err
}

func (c *countedPacketConn) Close() error {
	c.once.Do(c.done)
	return c.PacketConn.Close()
}

func (s *stats) wrapPacketConn(conn net.PacketConn, f *flow) net.PacketConn {
	wrapped := &countedPacketConn{PacketConn: conn, flow: f, done: func() { s.close(f, nil) }}
	s.setCloser(f, wrapped)
	return wrapped
}

func (s *stats) setCloser(f *flow, closer io.Closer) {
	s.mu.Lock()
	f.closer = closer
	s.mu.Unlock()
}
