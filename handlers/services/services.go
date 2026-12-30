package services

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreService struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        int64   `json:"price"`
	Duration     int64   `json:"duration"`
	Image        *string `json:"image"`
	CategoriesID int64   `json:"categories_id"`
	IsActive     *bool   `json:"is_active"`
}

type UpdateService struct {
	Name         validation.Sometimes[string]  `json:"name"`
	Description  validation.Sometimes[string]  `json:"description"`
	Price        validation.Sometimes[int64]   `json:"price"`
	Duration     validation.Sometimes[int64]   `json:"duration"`
	Image        validation.Sometimes[*string] `json:"image"`
	CategoriesID validation.Sometimes[int64]   `json:"categories_id"`
	IsActive     validation.Sometimes[bool]    `json:"is_active"`
}

func (f *StoreService) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required),
		rule.Field(&f.Price, rule.Min(0)),
		rule.Field(&f.Duration, rule.Required, rule.Min(1)),
		rule.Field(&f.Image, rule.Max(255)),
		rule.Field(&f.CategoriesID, rule.Required, model.Exists[models.CategoryService]()),
	)
}

func (f *UpdateService) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required),
		rule.Field(&f.Price, rule.Min(0)),
		rule.Field(&f.Duration, rule.Required, rule.Min(1)),
		rule.Field(&f.Image, rule.Max(255)),
		rule.Field(&f.CategoriesID, rule.Required, model.Exists[models.CategoryService]()),
	)
}

func Index(r *web.Request) *web.Response {
	services, err := model.Query[models.Service]().
		WhereEq("is_active", true).
		With("category_service").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(services)
}

func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	services, err := model.Query[models.Service]().
		With("category_service").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(services)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreService]()
	if err != nil {
		return web.Fail(err)
	}

	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}

	service := models.Service{
		Name:         form.Name,
		Description:  form.Description,
		Price:        form.Price,
		Duration:     form.Duration,
		Image:        form.Image,
		CategoriesID: form.CategoriesID,
		IsActive:     isActive,
	}
	if err := model.Create(r, &service); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	service, err := model.FromRoute[models.Service](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateService]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &service, db.Values{
		"name":          form.Name,
		"description":   form.Description,
		"price":         form.Price,
		"duration":      form.Duration,
		"image":         form.Image,
		"categories_id": form.CategoriesID,
		"is_active":     form.IsActive,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}
