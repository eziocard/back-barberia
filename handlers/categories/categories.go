package categories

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

type StoreCategory struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

type UpdateCategory struct {
	Name        validation.Sometimes[string] `json:"name"`
	Description validation.Sometimes[string] `json:"description"`
	IsActive    validation.Sometimes[bool]   `json:"is_active"`
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required),
	)
}

func (f *UpdateCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.CategoryService]().
		WhereEq("is_active", true).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(categories)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.CategoryService{
		Name:        form.Name,
		Description: form.Description,
		IsActive:    form.IsActive,
	}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.JSON(category).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	category, err := model.FromRoute[models.CategoryService](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateCategory]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &category, db.Values{
		"name":        form.Name,
		"description": form.Description,
		"is_active":   form.IsActive,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(category)
}
