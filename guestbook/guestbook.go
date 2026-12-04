// Package guestbook keeps the guestbook's entries in D1 through Laravel's
// models and query builder. The cron trigger in wrangler.toml calls Reset
// every hour, so the public demo never keeps what visitors typed for long.
package guestbook

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Limit is the most entries the page lists, newest first.
const Limit = 50

// seed is what a reset leaves behind.
var seed = [][2]string{
	{"Taylor", "Routes, views and validation, compiled to WebAssembly."},
	{"Ada", "Sessions and CSRF work on a Worker too."},
	{"Rob", "This list is wiped and reseeded every hour by a cron trigger."},
}

func Latest(ctx context.Context) ([]models.Entry, error) {
	return model.Query[models.Entry]().OrderByDesc("id").Limit(Limit).Get(ctx)
}

func Create(ctx context.Context, name, message string) error {
	return model.Create(ctx, &models.Entry{Name: name, Message: message})
}

// Reset deletes every entry and puts the sample ones back.
func Reset(ctx context.Context) error {
	if _, err := db.Table("entries").Delete(ctx); err != nil {
		return err
	}
	for _, entry := range seed {
		if err := Create(ctx, entry[0], entry[1]); err != nil {
			return err
		}
	}

	return nil
}
