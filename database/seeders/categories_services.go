package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func categoriesServices(ctx context.Context) error {
	categories := []models.CategoryService{
		{
			Name:        "Corte",
			Description: "Servicios de corte de cabello.",
			IsActive:    true,
		},
		{
			Name:        "Barba",
			Description: "Servicios de arreglo y perfilado de barba.",
			IsActive:    true,
		},
		{
			Name:        "Tratamientos",
			Description: "Tratamientos y cuidados capilares.",
			IsActive:    true,
		},
	}

	for _, category := range categories {
		_, _, err := model.FirstOrCreate[models.CategoryService](ctx,
			db.Values{"name": category.Name},
			db.Values{
				"description": category.Description,
				"is_active":   category.IsActive,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
