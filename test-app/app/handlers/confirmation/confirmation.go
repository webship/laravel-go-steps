// Package confirmation asks a signed-in user for their password again before a sensitive page,
// and remembers the answer in the session for three hours.
package confirmation

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const (
	confirmedKey = "auth.password_confirmed_at"
	intendedKey  = "url.intended"
	timeout      = 3 * time.Hour
)

type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if at, ok := r.Session().Value[int64](confirmedKey); ok && time.Since(time.Unix(at, 0)) < timeout {
		return next(r)
	}
	r.Session().Put(intendedKey, r.FullURL())

	return web.RedirectRoute("password.confirm")
}

type Confirm struct {
	Password string `json:"password"`
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword.Message("The provided password was incorrect.")))
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("auth/ConfirmPassword")
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[Confirm](); err != nil {
		return web.Fail(err)
	}
	r.Session().Put(confirmedKey, time.Now().Unix())

	return auth.RedirectIntended("/dashboard")
}
