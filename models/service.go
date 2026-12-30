package models

import (
	"go.laravel.com/model"
)

type Service struct {
	model.Model

	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	Price           int64            `json:"price"`
	Duration        int64            `json:"duration"`
	Image           *string          `json:"image"`
	CategoriesID    int64            `json:"categories_id"`
	BarberID        *int64           `json:"barber_id"`
	IsActive        bool             `json:"is_active"`
	CategoryService *CategoryService `json:"category_service,omitzero" model:"belongs_to,foreign_key=categories_id"`
	Barber          *User            `json:"barber,omitzero" model:"belongs_to,foreign_key=barber_id"`
}
