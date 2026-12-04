package welcome

import (
	"runtime"

	laravel "go.laravel.com"
	"go.laravel.com/web"
)

type page struct {
	Version string
	Go      string
	Target  string
}

func Show(*web.Request) *web.Response {
	return web.View("welcome", page{Version: laravel.Version, Go: runtime.Version(), Target: runtime.GOOS + "/" + runtime.GOARCH})
}
