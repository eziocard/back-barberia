package models

import "go.laravel.com/model"

type CategoryService struct {
	model.Model

	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

func (CategoryService) TableName() string {
	return "categories_services"
}
