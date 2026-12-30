package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Service = factory.New(func(fake *factory.Faker) models.Service {
	return models.Service{
		Name:        fake.Unique().Name(),
		Description: fake.Sentence(),
		Price:       int64(fake.Number(5000, 30000)),
		Duration:    int64(fake.Number(15, 120)),
		IsActive:    true,
	}
}).For(CategoryService).For(User, "barber")
