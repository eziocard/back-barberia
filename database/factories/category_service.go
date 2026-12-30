package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var CategoryService = factory.New(func(fake *factory.Faker) models.CategoryService {
	return models.CategoryService{
		Name:        fake.Unique().Word(),
		Description: fake.Sentence(),
		IsActive:    true,
	}
})
