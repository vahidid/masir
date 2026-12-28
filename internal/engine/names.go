package engine

import (
	"context"

	"masir/internal/model"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/service"

	mDNS "github.com/miekg/dns"
)

// names answers the name lookups of the Mac.
//
// A name that a rule sends somewhere gets a temporary address, so its
// connection carries the name and the exit resolves it with its own DNS. Every
// other name keeps its real address: VPN programs that go around the tunnel
// (NetBird, FortiClient) cannot reach a temporary one.
//
// ponytail: a local DNS program that asks its own upstream on port 53 would be
// captured and ask itself. Skip such programs by path if somebody runs one.
type names struct {
	dns.TransportAdapter
	engine       *Engine
	transports   adapter.DNSTransportManager
	fake, system adapter.DNSTransport
}

func newNames(e *Engine) dns.TransportConstructorFunc[option.StubOptions] {
	return func(ctx context.Context, _ log.ContextLogger, tag string, _ option.StubOptions) (adapter.DNSTransport, error) {
		return &names{
			TransportAdapter: dns.NewTransportAdapter(routerType, tag, []string{"fake", "system"}),
			engine:           e, transports: service.FromContext[adapter.DNSTransportManager](ctx),
		}, nil
	}
}

func (n *names) Start(stage adapter.StartStage, _ *adapter.Scope) error {
	if stage == adapter.StartStateStart {
		n.fake, _ = n.transports.Transport("fake")
		n.system, _ = n.transports.Transport("system")
	}
	return nil
}

func (n *names) Reset() {}

func (n *names) ExchangeAsync(ctx context.Context, message *mDNS.Msg, callback func(*mDNS.Msg, error)) {
	question := message.Question[0]
	if question.Qtype != mDNS.TypeA {
		n.system.ExchangeAsync(ctx, message, callback)
		return
	}
	if n.engine.routesName(dns.FqdnToDomain(question.Name)) {
		callback(n.temporary(ctx, message))
		return
	}
	n.system.ExchangeAsync(ctx, message, func(response *mDNS.Msg, err error) {
		// Perhaps only the VPN of an app knows this name.
		if (err != nil || !hasAddress(response)) && n.engine.rules.Load().appExit {
			callback(n.temporary(ctx, message))
			return
		}
		callback(response, err)
	})
}

func (n *names) Exchange(ctx context.Context, message *mDNS.Msg) (*mDNS.Msg, error) {
	type result struct {
		response *mDNS.Msg
		err      error
	}
	done := make(chan result, 1)
	n.ExchangeAsync(ctx, message, func(response *mDNS.Msg, err error) { done <- result{response, err} })
	r := <-done
	return r.response, r.err
}

// temporary keeps the answer short-lived: it means nothing after Masir is off.
func (n *names) temporary(ctx context.Context, message *mDNS.Msg) (*mDNS.Msg, error) {
	response, err := n.fake.Exchange(ctx, message)
	if err == nil {
		for _, record := range response.Answer {
			record.Header().Ttl = 1
		}
	}
	return response, err
}

func hasAddress(message *mDNS.Msg) bool {
	for _, record := range message.Answer {
		if record.Header().Rrtype == mDNS.TypeA {
			return true
		}
	}
	return false
}

// routesName reports whether a rule or a VPN has a say about this name.
func (e *Engine) routesName(domain string) bool {
	return e.rules.Load().namesSite(domain) || e.internal(domain, noAddress) != ""
}

// ownNames reports whether an exit resolves names itself. The plain internet
// uses the same DNS as the Mac.
func ownNames(exit string) bool { return exit != model.ExitDirect && exit != model.ExitBlock }
