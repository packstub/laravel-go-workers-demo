package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/greetings"
	"app/handlers/guestbook"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/greeting", func(*web.Request) *web.Response { return web.Text("Hello World") })
	route.Get("/hello/{name}", greetings.Show)
	route.Get("/guestbook", guestbook.Index)
	route.Post("/guestbook", guestbook.Store)

	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
