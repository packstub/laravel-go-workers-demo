package routes

import (
	"runtime"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/greetings"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", func(*web.Request) *web.Response {
		return web.JSON(map[string]string{
			"laravel": laravel.Version,
			"runtime": "cloudflare-workers",
			"target":  runtime.GOOS + "/" + runtime.GOARCH,
			"go":      runtime.Version(),
		})
	})
	route.Post("/greetings", greetings.Store)
}
