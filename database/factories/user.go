package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	secondName := fake.FirstName()
	secondLastName := fake.LastName()

	return models.User{
		FirstName:      fake.FirstName(),
		SecondName:     &secondName,
		FirstLastName:  fake.LastName(),
		SecondLastName: &secondLastName,
		Contact:        fake.PhoneNumber(),
		IsActive:       true,
		Username:       fake.Unique().UserName(),
		Password:       fake.Password(),
	}
})
