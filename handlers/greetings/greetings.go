package greetings

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return web.View("hello", map[string]string{"Name": r.PathValue("name")})
}

type StoreGreeting struct {
	Name string `json:"name"`
}

func (f *StoreGreeting) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(40)))
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[StoreGreeting]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Hello, " + input.Name + "!"})
}
