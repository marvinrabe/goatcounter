// Package oidc finishes and ends a login with the OpenID Connect provider,
// when the dashboard uses one.
package oidc

import (
	"net/http"

	"go.laravel.com/web"

	"app/dashauth"
	"app/services"
)

// Callback is where the provider sends the visitor back after a login.
func Callback(r *web.Request) *web.Response {
	provider := services.From(r).Auth.Provider
	if provider == nil {
		return web.Abort(http.StatusNotFound)
	}
	return provider.Callback(r)
}

// Logout signs the visitor out of the dashboard.
func Logout(r *web.Request) *web.Response {
	if services.From(r).Auth.Provider == nil {
		return web.Abort(http.StatusNotFound)
	}
	return dashauth.Logout(r)
}
