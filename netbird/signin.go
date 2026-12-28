package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	nbnet "github.com/netbirdio/netbird/client/net"
	management "github.com/netbirdio/netbird/shared/management/client"
	"github.com/netbirdio/netbird/shared/management/client/common"
	"github.com/netbirdio/netbird/shared/management/proto"
	"golang.org/x/oauth2"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var errSignIn = errors.New("login was not completed")

const signedIn = `<!doctype html><meta charset="utf-8"><title>Masir</title><body style="font:16px system-ui;display:grid;place-items:center;height:90vh"><p dir="auto">%s</p>`

// signIn opens the sign-in page of the company (OAuth with PKCE) and returns
// the token for the NetBird server. show gets the address of the page.
func (p *program) signIn(ctx context.Context, show func(address string)) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	provider, err := p.provider(ctx)
	if err != nil {
		return "", err
	}
	listener, redirect, err := listen(provider.GetRedirectURLs())
	if err != nil {
		return "", err
	}
	defer listener.Close()

	config := &oauth2.Config{
		ClientID:     provider.GetClientID(),
		ClientSecret: provider.GetClientSecret(), //nolint:staticcheck // old servers need it
		Endpoint:     oauth2.Endpoint{AuthURL: provider.GetAuthorizationEndpoint(), TokenURL: provider.GetTokenEndpoint()},
		RedirectURL:  redirect, Scopes: strings.Fields(provider.GetScope()),
	}
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	options := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("audience", provider.GetAudience())}
	switch {
	case provider.GetSelectAccount():
		options = append(options, oauth2.SetAuthURLParam("prompt", "select_account"))
	case provider.GetDisablePromptLogin():
	case common.LoginFlag(provider.GetLoginFlag()) == common.LoginFlagPromptLogin:
		options = append(options, oauth2.SetAuthURLParam("prompt", "login"))
	case common.LoginFlag(provider.GetLoginFlag()) == common.LoginFlagMaxAge0:
		options = append(options, oauth2.SetAuthURLParam("max_age", "0"))
	}

	type result struct {
		token string
		err   error
	}
	results := make(chan result, 1)
	web := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DialContext: nbnet.NewDialer().DialContext, ForceAttemptHTTP2: true}}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("state") != state { // not the answer to this sign-in
			http.NotFound(w, r)
			return
		}
		var answer result
		if code := query.Get("code"); code != "" {
			answer.token, answer.err = exchange(context.WithValue(r.Context(), oauth2.HTTPClient, web), config, code, verifier, provider.GetUseIDToken())
		} else {
			answer.err = errors.New(query.Get("error") + " " + query.Get("error_description"))
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if answer.err == nil {
			fmt.Fprintf(w, signedIn, "ورود انجام شد. این صفحه را ببند. / Signed in. You can close this page.")
		} else {
			fmt.Fprintf(w, signedIn, "ورود انجام نشد. در مسیر دوباره تلاش کن. / The sign-in failed. Try again in Masir.")
		}
		select {
		case results <- answer:
		default:
		}
	})}
	go func() { _ = server.Serve(listener) }()
	defer func() { // lets the page above arrive
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()

	select {
	case <-p.cancel: // of an older sign-in
	default:
	}
	show(config.AuthCodeURL(state, options...))
	select {
	case <-ctx.Done():
		return "", errSignIn
	case <-p.cancel:
		return "", errSignIn
	case answer := <-results:
		if answer.err != nil {
			return "", fmt.Errorf("%w: %w", errSignIn, answer.err)
		}
		return answer.token, nil
	}
}

func exchange(ctx context.Context, config *oauth2.Config, code, verifier string, useIDToken bool) (string, error) {
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", err
	}
	if !useIDToken {
		return token.AccessToken, nil
	}
	if id, ok := token.Extra("id_token").(string); ok && id != "" {
		return id, nil
	}
	return "", errors.New("the sign-in page sent no id token")
}

// provider asks the NetBird server for its sign-in page.
func (p *program) provider(ctx context.Context) (*proto.ProviderConfig, error) {
	client, err := p.newClient("")
	if err != nil {
		return nil, err
	}
	config, err := client.GetConfig()
	if err != nil {
		return nil, err
	}
	key, err := wgtypes.ParseKey(config.PrivateKey)
	if err != nil {
		return nil, err
	}
	server, err := management.NewClient(ctx, config.ManagementURL.Host, key, config.ManagementURL.Scheme == "https", config.ManagementAuthKeyOption())
	if err != nil {
		return nil, err
	}
	defer server.Close()
	flow, err := server.GetPKCEAuthorizationFlow(false)
	if err != nil {
		return nil, err
	}
	provider := flow.GetProviderConfig()
	page, err := url.Parse(provider.GetAuthorizationEndpoint())
	if err != nil || page.Host == "" || provider.GetTokenEndpoint() == "" || provider.GetClientID() == "" {
		return nil, fmt.Errorf("%w: this NetBird server has no sign-in page; use a setup key", errSignIn)
	}
	return provider, nil
}

// listen takes the first local address that is free. The company registered
// these addresses, so others do not work.
func listen(addresses []string) (net.Listener, string, error) {
	for _, address := range addresses {
		u, err := url.Parse(address)
		if err != nil || u.Port() == "" {
			continue
		}
		if listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", u.Port())); err == nil {
			return listener, address, nil
		}
	}
	return nil, "", fmt.Errorf("%w: another program uses the local ports of the sign-in", errSignIn)
}
