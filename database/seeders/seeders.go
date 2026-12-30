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
	{Name: "categories-services", Run: categoriesServices, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	password, err := hash.Make(ctx, "admin..123-local")
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.FirstName = "Ricardo"
		user.SecondName = nil
		user.FirstLastName = "Lopez"
		user.SecondLastName = nil
		user.Contact = "+56936562023"
		user.IsActive = true
		user.IsAdmin = true
		user.Username = "rjlopez"
		user.Password = password
		user.RememberToken = nil
	})

	return err
}
