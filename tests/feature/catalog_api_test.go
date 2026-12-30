package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCatalogGetsArePublicAndListTheCatalog(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.CategoryService.State(func(_ *factory.Faker, category *models.CategoryService) {
		category.Name = "Corte"
	}))
	inactiveCategory := client.Create(factories.CategoryService.State(func(_ *factory.Faker, category *models.CategoryService) {
		category.Name = "Inactiva"
		category.IsActive = false
	}))

	service := client.Create(factories.Service.For(category))
	if service.BarberID == nil {
		t.Fatal("expected the service factory to assign a barber")
	}
	client.AssertDatabaseHas("services", map[string]any{
		"id":        service.ID,
		"barber_id": *service.BarberID,
	})
	client.Create(factories.Service.For(category).State(func(_ *factory.Faker, service *models.Service) {
		service.IsActive = false
	}))

	client.GetJSON("/api/categories-services").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.name", category.Name)
	client.GetJSON("/api/services").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.category_service.name", category.Name)

	client.AssertModelExists(&inactiveCategory)
}

func TestAdminCanCreateCatalogRecordsWithBearerToken(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "catalog-admin"
		user.IsAdmin = true
	}))

	tokenResponse := client.PostJSON("/api/auth/token", map[string]string{
		"username": admin.Username,
		"password": "password",
	}).AssertOK()
	token := tokenResponse.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	api := client.WithToken(token)

	categoryResponse := api.PostJSON("/api/categories-services", map[string]any{
		"name":        "Barba",
		"description": "Arreglo de barba.",
		"is_active":   true,
	}).AssertCreated()
	category := categoryResponse.JSON[models.CategoryService]()

	api.PostJSON("/api/services", map[string]any{
		"name":          "Perfilado",
		"description":   "Perfilado de barba.",
		"price":         8000,
		"duration":      20,
		"categories_id": category.ID,
	}).AssertCreated().
		AssertJSONPath("categories_id", category.ID).
		AssertJSONPath("is_active", true)

	client.AssertDatabaseHas("services", map[string]any{
		"name":          "Perfilado",
		"categories_id": category.ID,
	})
}

func TestAdminCanPartiallyUpdateCatalogRecordsWithBearerToken(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "catalog-editor"
		user.IsAdmin = true
	}))
	category := client.Create(factories.CategoryService)
	service := client.Create(factories.Service.For(category))

	tokenResponse := client.PostJSON("/api/auth/token", map[string]string{
		"username": admin.Username,
		"password": "password",
	}).AssertOK()
	token := tokenResponse.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	api := client.WithToken(token)

	api.PatchJSON("/api/categories-services/"+strconv.FormatInt(category.ID, 10), map[string]any{
		"name": "Cortes",
	}).AssertOK().
		AssertJSONPath("name", "Cortes").
		AssertJSONPath("description", category.Description)

	api.PatchJSON("/api/services/"+strconv.FormatInt(service.ID, 10), map[string]any{
		"price": 12000,
	}).AssertOK().
		AssertJSONPath("price", 12000).
		AssertJSONPath("name", service.Name)

	client.AssertDatabaseHas("categories_services", map[string]any{
		"id":   category.ID,
		"name": "Cortes",
	})
	client.AssertDatabaseHas("services", map[string]any{
		"id":    service.ID,
		"price": 12000,
	})
}

func TestAdminCanListAndChangeActiveServices(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "catalog-visibility-admin"
		user.IsAdmin = true
	}))
	category := client.Create(factories.CategoryService)
	active := client.Create(factories.Service.For(category).State(func(_ *factory.Faker, service *models.Service) {
		service.Name = "Active service"
		service.IsActive = true
	}))
	inactive := client.Create(factories.Service.For(category).State(func(_ *factory.Faker, service *models.Service) {
		service.Name = "Inactive service"
		service.IsActive = false
	}))

	tokenResponse := client.PostJSON("/api/auth/token", map[string]string{
		"username": admin.Username,
		"password": "password",
	}).AssertOK()
	token := tokenResponse.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	api := client.WithToken(token)

	api.GetJSON("/api/admin/services").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.is_active", true).
		AssertJSONPath("1.is_active", false)

	client.GetJSON("/api/services").
		AssertOK().
		AssertJSONCount("", 1)

	api.PatchJSON("/api/services/"+strconv.FormatInt(inactive.ID, 10), map[string]any{
		"is_active": true,
	}).AssertOK().AssertJSONPath("is_active", true)

	api.PatchJSON("/api/services/"+strconv.FormatInt(active.ID, 10), map[string]any{
		"is_active": false,
	}).AssertOK().AssertJSONPath("is_active", false)

	api.GetJSON("/api/admin/services").
		AssertOK().
		AssertJSONCount("", 2)

	client.GetJSON("/api/services").
		AssertOK().
		AssertJSONCount("", 1)
}

func TestCatalogPostsRequireAnAdminBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/admin/services").AssertUnauthorized()
	client.PostJSON("/api/categories-services", map[string]any{
		"name":        "Barba",
		"description": "Arreglo de barba.",
		"is_active":   true,
	}).AssertUnauthorized()
	client.PatchJSON("/api/categories-services/1", map[string]any{
		"name": "Barba",
	}).AssertUnauthorized()
	client.PatchJSON("/api/services/1", map[string]any{
		"price": 10000,
	}).AssertUnauthorized()

	nonAdmin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "staff-user"
	}))
	client.PostJSON("/api/auth/token", map[string]string{
		"username": nonAdmin.Username,
		"password": "password",
	}).AssertForbidden()
}
