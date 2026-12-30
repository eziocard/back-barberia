package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/auth/csrf", sessions.CSRF)
	route.Get("/auth/login", sessions.Create).Name("login")
	route.Post("/auth/login", sessions.Store)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/auth/me", sessions.Show)
		route.Post("/auth/logout", sessions.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
