package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	return web.RedirectRoute("profile.edit")
}

type Profile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *Profile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(r.User[models.User]())),
	), nil
}

func EditProfile(r *web.Request) *web.Response {
	return inertia.Render("settings/Profile", inertia.Props{
		"mustVerifyEmail": r.User[models.User]().EmailVerifiedAt == nil,
	})
}

func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	values := db.Values{"name": form.Name, "email": form.Email}
	changedEmail := form.Email != user.Email
	if changedEmail {
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	if changedEmail {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Profile updated."})

	return web.Back()
}

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func DestroyProfile(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func EditSecurity(r *web.Request) *web.Response {
	return inertia.Render("settings/Security")
}

type NewPassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Confirmed, rule.Password, hash.Password),
	)
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Password updated."})

	return web.Back()
}

func EditAppearance(r *web.Request) *web.Response {
	return inertia.Render("settings/Appearance")
}
