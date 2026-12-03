// Package oidc signs visitors in to the dashboard with an OpenID Connect
// provider. The collector is never protected.
package oidc

import (
	"strings"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/web"
)

// Provider is the name of the OpenID Connect provider among Laravel's social
// login providers.
const Provider social.Provider = "oidc"

// CallbackPath is where the provider sends the visitor back after a login.
const CallbackPath = "/auth/callback"

// The provider's settings. Its endpoints are listed in the document at
// /.well-known/openid-configuration below its issuer.
const (
	envAuthorizeURL = "GOATCOUNTER_OIDC_AUTHORIZE_URL"
	envTokenURL     = "GOATCOUNTER_OIDC_TOKEN_URL"
	envUserInfoURL  = "GOATCOUNTER_OIDC_USERINFO_URL"
	envClientID     = "GOATCOUNTER_OIDC_CLIENT_ID"
	envClientSecret = "GOATCOUNTER_OIDC_CLIENT_SECRET"
)

// The session keys of the page a login returns to, and of a signed-in
// visitor.
const (
	returnKey  = "oidc.return"
	subjectKey = "oidc.subject"
	expiresKey = "oidc.expires"
)

// A login lasts as long as the provider's access token, and at most this
// long.
const maxLogin = 24 * time.Hour

// Settings reads the provider's settings, which are all required. Social
// login does the rest: the state and PKCE of a login, the code exchange, and
// reading who the visitor is from the user info endpoint. Only the subject is
// asked for.
//
// Register APP_URL/auth/callback as the redirect URL with the provider. It's
// on APP_URL and not on the request's host and scheme, which the CDN in front
// may not pass on.
func Settings(env *config.Env, cfg *config.Config) social.OAuth2 {
	for _, name := range []string{envAuthorizeURL, envTokenURL, envUserInfoURL, envClientID, envClientSecret} {
		env.Require(name)
	}
	return social.OAuth2{
		AuthorizeURL: env.String(envAuthorizeURL, ""),
		TokenURL:     env.String(envTokenURL, ""),
		Scopes:       []string{"openid"},
		ClientID:     env.String(envClientID, ""),
		ClientSecret: env.String(envClientSecret, ""),
		RedirectURI:  strings.TrimSuffix(cfg.App.URL, "/") + CallbackPath,
		User:         social.UserInfo(env.String(envUserInfoURL, "")),
	}
}

// Authenticate passes a signed-in visitor on, and sends anyone else to the
// provider's login, which returns to Callback.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	session := r.Session()
	expires, _ := session.Value[int64](expiresKey)
	if subject, _ := session.Value[string](subjectKey); subject != "" && expires > date.Now(r).Unix() {
		return next(r)
	}

	returnTo := r.URL.RequestURI()
	if !strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//") {
		returnTo = "/"
	}
	session.Put(returnKey, returnTo)
	return social.Redirect(r, Provider)
}

// Callback finishes a login that the dashboard started, and returns to the
// page it was started from.
func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, Provider)
	if err != nil {
		return web.Fail(err)
	}

	expires := date.Now(r).Add(maxLogin)
	if at := profile.Token.ExpiresAt; !at.IsZero() && at.Before(expires) {
		expires = at
	}
	session := r.Session()
	returnTo, _ := session.Pull[string](returnKey)
	session.Regenerate()
	session.Put(subjectKey, profile.ID)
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
