package routes

import (
	"net/http"
	"os"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/confirmation"
	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/verification"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store)
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Get("/user/confirm-password", confirmation.Show).Name("password.confirm")
		route.Post("/user/confirm-password", confirmation.Store)

		route.Get("/settings", settings.Index)
		route.Get("/settings/profile", settings.EditProfile).Name("profile.edit")
		route.Patch("/settings/profile", settings.UpdateProfile)
		route.Delete("/settings/profile", settings.DestroyProfile)

		route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
			route.Get("/settings/appearance", settings.EditAppearance).Name("appearance.edit")

			route.Middleware(confirmation.Required{}).Group(func(route *routing.Router) {
				route.Get("/settings/security", settings.EditSecurity).Name("security.edit")
			})
			route.Put("/settings/password", settings.UpdatePassword).
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
		})
	})

	// The one fixture route of the test app, outside production builds of a real app: a page that
	// fails, for the 500 page and the debug page checks. WEBSHIP_TEST_FIXTURES=false leaves it out.
	if os.Getenv("WEBSHIP_TEST_FIXTURES") != "false" {
		route.Get("/test-fixtures/server-error", func(*web.Request) *web.Response {
			panic("Webship test fixture: this page fails on purpose")
		})
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
