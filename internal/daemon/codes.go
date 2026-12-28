package daemon

import (
	"context"
	"log"
	"time"

	"masir/internal/model"
)

// signIns remembers which VPNs the user asked for. A VPN that wants a typed
// code connects only then: nobody waits for a code that he did not ask for.
type signIns struct {
	asked map[string]bool // the user turned it on, and it did not connect yet
	typed map[string]bool // it wanted a code since then
}

// wants notes that the user turned an exit on. The caller holds the lock.
func (s *Server) wants(id string) {
	s.signIns.asked[id] = true
	delete(s.signIns.typed, id)
}

// restCodes turns off the VPNs that want a code, for the next start.
func restCodes(state *model.State) (changed bool) {
	for i := range state.Exits {
		if exit := &state.Exits[i]; exit.AsksCode && exit.On {
			exit.On, changed = false, true
		}
	}
	return changed
}

// checkCodes learns which VPNs want a code, and turns off one that asks for it
// although the user did not turn it on now: after a start of the Mac, or when
// the server ended the session.
func (s *Server) checkCodes() {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, changed := s.state.Clone(), false
	for i := range next.Exits {
		exit := &next.Exits[i]
		if !exit.On || !exit.SignsIn() {
			continue
		}
		before := *exit
		switch live := s.engine.Status(exit.ID); {
		case live.Challenge != nil && len(live.Challenge.Fields) > 0:
			s.signIns.typed[exit.ID] = true
			exit.AsksCode, exit.On = true, s.signIns.asked[exit.ID]
		case live.Status == model.StatusConnected:
			if s.signIns.asked[exit.ID] { // the first connection shows whether it still wants a code
				exit.AsksCode = s.signIns.typed[exit.ID]
			}
			delete(s.signIns.asked, exit.ID)
		}
		changed = changed || exit.On != before.On || exit.AsksCode != before.AsksCode
	}
	if !changed {
		return
	}
	if err := s.use(next); err != nil {
		log.Print("codes: ", err)
	}
}

func (s *Server) watchCodes(ctx context.Context) {
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.checkCodes()
		}
	}
}
