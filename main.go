//go:build js && wasm

// The Worker: workers-go hands each request to the Laravel application, an
// http.Handler, and calls the guestbook's reset on the cron trigger.
package main

import (
	"context"
	"net/http"
	"os"
	"sync"

	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare"
	"github.com/syumai/workers-go/cloudflare/cron"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/guestbook"
)

// variables are the Worker vars and secrets the application reads as its
// environment (a Worker has no .env file).
var variables = []string{"APP_NAME", "APP_ENV", "APP_KEY", "APP_DEBUG", "APP_URL", "LOG_LEVEL", "DATABASE_URL"}

var (
	once   sync.Once
	app    *laravel.App
	appErr error
)

// application builds the application on the first request or cron run: the
// Worker's vars are readable only once one has started.
func application() (*laravel.App, error) {
	once.Do(func() {
		for _, name := range variables {
			if value := cloudflare.Getenv(name); value != "" {
				os.Setenv(name, value)
			}
		}
		app, appErr = laravel.New(bootstrap.Options())
	})

	return app, appErr
}

func main() {
	workers.ServeNonBlock(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app, err := application()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		app.ServeHTTP(w, r)
	}))
	cron.ScheduleTaskNonBlock(func(ctx context.Context) error {
		app, err := application()
		if err != nil {
			return err
		}

		return guestbook.Reset(app.Context(ctx))
	})
	workers.Ready()
	select {}
}
