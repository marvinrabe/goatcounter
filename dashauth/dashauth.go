// Package dashauth protects the dashboard: it's public, behind HTTP Basic
// authentication, or behind an OpenID Connect provider. The collector is
// never protected.
package dashauth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/web"
	"golang.org/x/crypto/bcrypt"
)

type Mode string

const (
	Public Mode = "public"
	Basic  Mode = "basic"
	OIDC   Mode = "oidc"
)

// ParseMode reads GOATCOUNTER_AUTH.
func ParseMode(value string) (Mode, error) {
	switch m := Mode(strings.ToLower(strings.TrimSpace(value))); m {
	case Public, Basic, OIDC:
		return m, nil
	}
	return "", errors.New("isn't public, basic, or oidc")
}

// Auth is how the dashboard is protected. BasicUsers is set for Basic, and
// Provider for OIDC.
type Auth struct {
	Mode       Mode
	BasicUsers map[string][]byte
	Provider   *Provider
}

// Check passes an authenticated request to next, and answers any other
// request itself: with a 401 for Basic, or a redirect to the provider's login
// for OIDC.
func (a Auth) Check(r *web.Request, next web.Next) *web.Response {
	switch a.Mode {
	case Basic:
		return a.basic(r, next)
	case OIDC:
		return a.Provider.check(r, next)
	}
	return next(r)
}

func (a Auth) basic(r *web.Request, next web.Next) *web.Response {
	username, password, ok := r.BasicAuth()
	expected, exists := a.BasicUsers[username]
	if ok && exists && bcrypt.CompareHashAndPassword(expected, []byte(password)) == nil {
		return next(r)
	}
	return web.Abortf(http.StatusUnauthorized, "Authentication required").
		WithHeader("WWW-Authenticate", `Basic realm="GoatCounter"`)
}

// ParseBasicUsers reads GOATCOUNTER_BASIC_AUTH: comma-separated
// username:password entries. Passwords are kept as bcrypt hashes.
func ParseBasicUsers(value string) (map[string][]byte, error) {
	users := make(map[string][]byte)
	for entry := range strings.SplitSeq(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		username, password, ok := strings.Cut(entry, ":")
		username = strings.TrimSpace(username)
		if !ok || username == "" || password == "" {
			return nil, fmt.Errorf("has the invalid entry %q; expected username:password", entry)
		}
		if _, exists := users[username]; exists {
			return nil, fmt.Errorf("has the user %q twice", username)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("has a password for %q that can't be hashed: %w", username, err)
		}
		users[username] = hash
	}
	if len(users) == 0 {
		return nil, errors.New("has no username:password entries")
	}
	return users, nil
}
