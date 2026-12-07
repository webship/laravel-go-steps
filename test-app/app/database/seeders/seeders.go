package seeders

import (
	"context"
	"os"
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

// The accounts a browser suite logs in as. A suite never creates or deletes accounts: this seeder
// writes them, and writes them back (name, password, verified or not) when it runs again.
// WEBSHIP_ACCOUNT_PASSWORD sets the password of both.
func database(ctx context.Context) error {
	password := os.Getenv("WEBSHIP_ACCOUNT_PASSWORD")
	if password == "" {
		password = "Member-Pass-2026!"
	}
	now := time.Now()
	accounts := []struct {
		name, email string
		verifiedAt  *time.Time
	}{
		{"Mia Member", "member@example.com", &now},
		{"Uma Unverified", "unverified@example.com", nil},
	}
	for _, account := range accounts {
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return err
		}
		user, err := model.Query[models.User]().Where("email", "=", account.email).First(ctx)
		if err == nil {
			err = model.Update(ctx, &user, db.Values{"name": account.name, "password": hashed, "email_verified_at": account.verifiedAt})
		} else {
			user = models.User{Name: account.name, Email: account.email, Password: hashed, EmailVerifiedAt: account.verifiedAt}
			err = model.Create(ctx, &user)
		}
		if err != nil {
			return err
		}
	}

	return nil
}
