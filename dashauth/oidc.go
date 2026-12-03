package dashauth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/web"
	"golang.org/x/oauth2"
)

// The session keys of a login in progress, and of a signed-in visitor.
const (
	stateKey    = "oidc.state"
	nonceKey    = "oidc.nonce"
	verifierKey = "oidc.verifier"
	returnKey   = "oidc.return"
	subjectKey  = "oidc.subject"
	expiresKey  = "oidc.expires"
)

// A login lasts as long as the provider's ID token, and at most this long.
const maxLogin = 24 * time.Hour

// Provider signs visitors in with an OpenID Connect provider. Register
// APP_URL/auth/callback as the redirect URL with it.
type Provider struct {
	Issuer, ClientID, ClientSecret string

	// The provider's endpoints and keys are discovered on the first login, so
	// the application starts while the provider is unreachable.
	mu       sync.Mutex
	endpoint oauth2.Endpoint
	verifier *oidc.IDTokenVerifier
}

// SetEndpoint skips discovery, for tests.
func (p *Provider) SetEndpoint(endpoint oauth2.Endpoint, verifier *oidc.IDTokenVerifier) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.endpoint, p.verifier = endpoint, verifier
}

func (p *Provider) discover(ctx context.Context) (oauth2.Endpoint, *oidc.IDTokenVerifier, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.verifier == nil {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		provider, err := oidc.NewProvider(ctx, p.Issuer)
		if err != nil {
			return oauth2.Endpoint{}, nil, fmt.Errorf("discover OIDC provider: %w", err)
		}
		p.endpoint = provider.Endpoint()
		p.verifier = provider.Verifier(&oidc.Config{ClientID: p.ClientID})
	}
	return p.endpoint, p.verifier, nil
}

// config is the OAuth2 config with the redirect URL on APP_URL.
func (p *Provider) config(r *web.Request, endpoint oauth2.Endpoint) *oauth2.Config {
	return &oauth2.Config{
		ClientID: p.ClientID, ClientSecret: p.ClientSecret, Endpoint: endpoint,
		Scopes:      []string{oidc.ScopeOpenID},
		RedirectURL: strings.TrimSuffix(config.From(r).App.URL, "/") + "/auth/callback",
	}
}

// check passes a signed-in visitor on, and sends anyone else to the
// provider's login, which returns to Callback.
func (p *Provider) check(r *web.Request, next web.Next) *web.Response {
	session := r.Session()
	expires, _ := session.Value[int64](expiresKey)
	if subject, _ := session.Value[string](subjectKey); subject != "" && expires > date.Now(r).Unix() {
		return next(r)
	}

	endpoint, _, err := p.discover(r)
	if err != nil {
		return web.Fail(err)
	}
	state, nonce, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
	returnTo := r.URL.RequestURI()
	if !strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//") {
		returnTo = "/"
	}
	session.Put(stateKey, state)
	session.Put(nonceKey, nonce)
	session.Put(verifierKey, verifier)
	session.Put(returnKey, returnTo)
	return web.Redirect(p.config(r, endpoint).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)))
}

// Callback finishes a login that check started.
func (p *Provider) Callback(r *web.Request) *web.Response {
	if msg := r.URL.Query().Get("error"); msg != "" {
		return web.Abortf(http.StatusUnauthorized, "OIDC login failed: %s", msg)
	}
	session := r.Session()
	state, _ := session.Pull[string](stateKey)
	nonce, _ := session.Pull[string](nonceKey)
	verifier, _ := session.Pull[string](verifierKey)
	returnTo, _ := session.Pull[string](returnKey)
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(r.URL.Query().Get("state"))) != 1 {
		return web.Abortf(http.StatusBadRequest, "Invalid or expired OIDC state")
	}

	endpoint, idVerifier, err := p.discover(r)
	if err != nil {
		return web.Fail(err)
	}
	token, err := p.config(r, endpoint).Exchange(r, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return web.Fail(fmt.Errorf("exchange OIDC code: %w", err))
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return web.Abortf(http.StatusUnauthorized, "OIDC provider did not return an ID token")
	}
	idToken, err := idVerifier.Verify(r, rawIDToken)
	if err != nil || idToken.Nonce != nonce {
		return web.Abortf(http.StatusUnauthorized, "Invalid OIDC ID token")
	}

	expires := idToken.Expiry
	if latest := date.Now(r).Add(maxLogin); expires.After(latest) {
		expires = latest
	}
	session.Regenerate()
	session.Put(subjectKey, idToken.Subject)
	session.Put(expiresKey, expires.Unix())
	if returnTo == "" {
		returnTo = "/"
	}
	return web.Redirect(returnTo)
}

// Logout ends the visitor's login.
func Logout(r *web.Request) *web.Response {
	r.Session().Invalidate()
	return web.Redirect("/")
}
