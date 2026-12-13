package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database creates the demo account: log in with demo@omniaui.test / password.
func database(ctx context.Context) error {
	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Customer 1"
		user.Email = "demo@omniaui.test"
		user.Password = hashed
	})

	return err
}
