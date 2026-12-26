package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/downloads"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/videos"
)

const maxUploadBytes = 10 << 30

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.RedirectRoute("dashboard")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/videos", videos.Index).Name("dashboard")
		route.Post("/videos", videos.Store).Limits(web.Limits{Uploads: maxUploadBytes}).Timeout(0)
		route.Get("/videos/{video}/download", downloads.Show).Name("videos.download")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
