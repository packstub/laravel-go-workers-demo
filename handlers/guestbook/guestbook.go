package guestbook

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/guestbook"
	"app/models"
)

type page struct {
	Entries []models.Entry
	Limit   int
}

func Index(r *web.Request) *web.Response {
	entries, err := guestbook.Latest(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("guestbook", page{Entries: entries, Limit: guestbook.Limit})
}

type StoreEntry struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (f *StoreEntry) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Between(2, 40)),
		rule.Field(&f.Message, rule.Required, rule.Between(3, 280)),
	)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[StoreEntry]()
	if err != nil {
		return web.Fail(err)
	}
	if err := guestbook.Create(r, strings.TrimSpace(input.Name), strings.TrimSpace(input.Message)); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/guestbook").With("status", "Thanks, your entry is in the table.")
}
