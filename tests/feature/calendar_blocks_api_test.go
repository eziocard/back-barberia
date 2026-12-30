package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanManageCalendarBlocksInBulk(t *testing.T) {
	client := tests.New(t)
	barber := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "calendar-admin"
		user.IsAdmin = true
	}))

	tokenResponse := client.PostJSON("/api/auth/token", map[string]string{
		"username": barber.Username,
		"password": "password",
	}).AssertOK()
	token := tokenResponse.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	api := client.WithToken(token)

	created := api.PostJSON("/api/calendar-blocks", map[string]any{
		"barber_id": barber.ID,
		"blocks": []map[string]any{
			{"date": "2026-07-14", "all_day": true},
			{"date": "2026-07-15", "start_hour": "09:00", "end_hour": "12:30"},
		},
	}).AssertCreated()
	created.AssertJSONCount("", 2)
	blocks := created.JSON[[]models.CalendarBlock]()
	if len(blocks) != 2 {
		t.Fatalf("created %d calendar blocks, want 2", len(blocks))
	}

	client.AssertDatabaseHas("calendar_blocks", map[string]any{
		"id":        blocks[0].ID,
		"barber_id": barber.ID,
		"date":      "2026-07-14",
		"all_day":   true,
	})
	api.GetJSON("/api/calendar-blocks").
		AssertOK().
		AssertJSONCount("", 2)
	api.GetJSON("/api/calendar-blocks/"+strconv.FormatInt(blocks[0].ID, 10)).
		AssertOK().
		AssertJSONPath("barber_id", barber.ID)

	api.PatchJSON("/api/calendar-blocks/"+strconv.FormatInt(blocks[0].ID, 10), map[string]any{
		"date": "2026-07-16",
	}).AssertOK().AssertJSONPath("date", "2026-07-16")

	api.DeleteJSON("/api/calendar-blocks/" + strconv.FormatInt(blocks[1].ID, 10)).
		AssertNoContent()
	client.AssertDatabaseMissing("calendar_blocks", map[string]any{
		"id": blocks[1].ID,
	})
	client.AssertDatabaseHas("calendar_blocks", map[string]any{
		"id":   blocks[0].ID,
		"date": "2026-07-16",
	})
}

func TestCalendarBlockRoutesRequireAnAdminBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/calendar-blocks").AssertUnauthorized()
	client.GetJSON("/api/calendar-blocks/1").AssertUnauthorized()
	client.PostJSON("/api/calendar-blocks", map[string]any{
		"barber_id": 1,
		"blocks":    []map[string]any{{"date": "2026-07-14"}},
	}).AssertUnauthorized()
	client.PatchJSON("/api/calendar-blocks/1", map[string]any{
		"all_day": true,
	}).AssertUnauthorized()
	client.DeleteJSON("/api/calendar-blocks/1").AssertUnauthorized()
}

func TestCalendarBlockBulkCreateValidatesDatesAndTimes(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Username = "calendar-validation-admin"
		user.IsAdmin = true
	}))
	tokenResponse := client.PostJSON("/api/auth/token", map[string]string{
		"username": admin.Username,
		"password": "password",
	}).AssertOK()
	token := tokenResponse.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken

	client.WithToken(token).PostJSON("/api/calendar-blocks", map[string]any{
		"barber_id": admin.ID,
		"blocks": []map[string]any{
			{"date": "not-a-date", "start_hour": "tomorrow"},
		},
	}).AssertStatus(422)
}
