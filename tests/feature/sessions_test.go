package feature_test

import (
	"testing"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestActiveAdminsCanLogInAndLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "admin"
		user.IsActive = true
		user.IsAdmin = true
	}))

	client.PostJSON("/auth/login", map[string]string{
		"username": user.Username,
		"password": "password",
	}).AssertOK().AssertJSONPath("username", user.Username).AssertAuthenticatedAs(&user)

	client.GetJSON("/auth/me").AssertOK().AssertJSONPath("id", user.ID)
	client.PostJSON("/auth/logout", map[string]string{}).AssertOK().AssertGuest()
}

func TestInactiveAndNonAdminUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	nonAdmin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "staff"
		user.IsActive = true
	}))
	inactiveAdmin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "inactive-admin"
		user.IsActive = false
		user.IsAdmin = true
	}))

	for _, user := range []models.User{nonAdmin, inactiveAdmin} {
		client.PostJSON("/auth/login", map[string]string{
			"username": user.Username,
			"password": "password",
		}).AssertUnprocessable().AssertGuest()
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "admin"
		user.IsActive = true
		user.IsAdmin = true
	}))

	client.PostJSON("/auth/login", map[string]string{
		"username": user.Username,
		"password": "incorrect",
	}).AssertUnprocessable().AssertGuest()
}
