package seeders

import (
	"context"
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

type account struct {
	name, email string
	verified    bool
}

// The accounts a browser suite logs in as. A suite never creates or deletes accounts: this seeder
// writes them, and writes them back (name, password, verified or not) when it runs again.
//
// WEBSHIP_ACCOUNT_PASSWORD sets their password. WEBSHIP_ACCOUNTS replaces the list, as lines (or
// entries separated by ";") of name|email|verified or name|email|unverified.
func database(ctx context.Context) error {
	password := os.Getenv("WEBSHIP_ACCOUNT_PASSWORD")
	if password == "" {
		password = "Member-Pass-2026!"
	}
	accounts := []account{
		{"Mia Member", "member@example.com", true},
		{"Uma Unverified", "unverified@example.com", false},
	}
	if list := os.Getenv("WEBSHIP_ACCOUNTS"); list != "" {
		accounts = nil
		for _, entry := range strings.FieldsFunc(list, func(r rune) bool { return r == ';' || r == '\n' }) {
			parts := strings.Split(strings.TrimSpace(entry), "|")
			if len(parts) == 3 {
				accounts = append(accounts, account{parts[0], strings.ToLower(parts[1]), parts[2] != "unverified"})
			}
		}
	}

	now := time.Now()
	for _, a := range accounts {
		var verifiedAt *time.Time
		if a.verified {
			verifiedAt = &now
		}
		user, err := model.Query[models.User]().Where("email", "=", a.email).First(ctx)
		if err == nil {
			values := db.Values{"name": a.name, "email_verified_at": verifiedAt}
			// A password the account already has keeps its hash, so seeding again ends no session.
			if !hash.Check(password, user.Password) {
				if values["password"], err = hash.Make(ctx, password); err != nil {
					return err
				}
			}
			err = model.Update(ctx, &user, values)
		} else {
			var hashed string
			if hashed, err = hash.Make(ctx, password); err != nil {
				return err
			}
			user = models.User{Name: a.name, Email: a.email, Password: hashed, EmailVerifiedAt: verifiedAt}
			err = model.Create(ctx, &user)
		}
		if err != nil {
			return err
		}
	}

	return nil
}
