// Package bootstrap configures the application.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/d1"
	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Views:   resources.Views,
		Drivers: []db.Driver{d1.Driver},
	}
}
