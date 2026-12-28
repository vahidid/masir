package engine

import (
	"context"
	"encoding/json"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/certificate"
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/adapter/service"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/dns/transport"
	"github.com/sagernet/sing-box/dns/transport/fakeip"
	"github.com/sagernet/sing-box/dns/transport/local"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/protocol/direct"
	"github.com/sagernet/sing-box/protocol/mixed"
	"github.com/sagernet/sing-box/protocol/openconnect"
	"github.com/sagernet/sing-box/protocol/openvpn"
	"github.com/sagernet/sing-box/protocol/tun"
	"github.com/sagernet/sing-box/protocol/wireguard"
	singjson "github.com/sagernet/sing/common/json"
)

const routerType = "masir"

// engineContext registers only the parts of sing-box that Masir uses. This
// keeps the service small.
func engineContext(ctx context.Context, routes *Engine) context.Context {
	inbounds := inbound.NewRegistry()
	tun.RegisterInbound(inbounds)
	mixed.RegisterInbound(inbounds)

	outbounds := outbound.NewRegistry()
	direct.RegisterOutbound(outbounds)
	outbound.Register[option.StubOptions](outbounds, routerType, func(context.Context, adapter.Router, log.ContextLogger, string, option.StubOptions) (adapter.Outbound, error) {
		return routes, nil
	})
	outbound.Register[netbirdOptions](outbounds, netbirdType, newNetBird)

	endpoints := endpoint.NewRegistry()
	openconnect.RegisterEndpoint(endpoints)
	openvpn.RegisterEndpoint(endpoints)
	wireguard.RegisterEndpoint(endpoints)

	resolvers := dns.NewTransportRegistry()
	transport.RegisterUDP(resolvers)
	transport.RegisterHTTPS(resolvers)
	local.RegisterTransport(resolvers)
	fakeip.RegisterTransport(resolvers)
	dns.RegisterTransport(resolvers, routerType, newNames(routes))
	openconnect.RegisterDNSTransport(resolvers)
	openvpn.RegisterDNSTransport(resolvers)

	return box.Context(ctx, inbounds, outbounds, endpoints, resolvers, service.NewRegistry(), certificate.NewRegistry())
}

func newBox(ctx context.Context, config map[string]any) (*box.Box, error) {
	config["log"] = map[string]any{"level": "warn", "timestamp": true}
	raw, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	options, err := singjson.UnmarshalExtendedContext[option.Options](ctx, raw)
	if err != nil {
		return nil, err
	}
	return box.New(box.Options{Context: ctx, Options: options})
}
