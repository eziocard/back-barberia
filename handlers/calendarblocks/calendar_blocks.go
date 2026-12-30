package calendarblocks

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreCalendarBlocks struct {
	BarberID int64               `json:"barber_id"`
	Blocks   []CalendarBlockDate `json:"blocks"`
}

type CalendarBlockDate struct {
	Date      date.Date `json:"date"`
	StartHour *string   `json:"start_hour"`
	EndHour   *string   `json:"end_hour"`
	AllDay    bool      `json:"all_day"`
}

type UpdateCalendarBlock struct {
	BarberID  validation.Sometimes[int64]     `json:"barber_id"`
	Date      validation.Sometimes[date.Date] `json:"date"`
	StartHour validation.Sometimes[*string]   `json:"start_hour"`
	EndHour   validation.Sometimes[*string]   `json:"end_hour"`
	AllDay    validation.Sometimes[bool]      `json:"all_day"`
}

func (f *StoreCalendarBlocks) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BarberID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.Blocks, rule.Required, rule.Min(1), rule.Max(1000)),
	)
}

func (f *CalendarBlockDate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.StartHour, rule.DateFormat("15:04")),
		rule.Field(&f.EndHour, rule.DateFormat("15:04")),
	)
}

func (f *UpdateCalendarBlock) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BarberID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.StartHour, rule.DateFormat("15:04")),
		rule.Field(&f.EndHour, rule.DateFormat("15:04")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	blocks, err := model.Query[models.CalendarBlock]().
		OrderBy("date").
		OrderBy("barber_id").
		OrderBy("start_hour").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(blocks)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	block, err := model.FromRoute[models.CalendarBlock](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(block)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCalendarBlocks]()
	if err != nil {
		return web.Fail(err)
	}

	blocks := make([]models.CalendarBlock, 0, len(form.Blocks))
	for _, day := range form.Blocks {
		blocks = append(blocks, models.CalendarBlock{
			BarberID:  form.BarberID,
			Date:      day.Date,
			StartHour: day.StartHour,
			EndHour:   day.EndHour,
			AllDay:    day.AllDay,
		})
	}

	if err := model.CreateMany(r, blocks); err != nil {
		return web.Fail(err)
	}

	return web.JSON(blocks).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	block, err := model.FromRoute[models.CalendarBlock](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateCalendarBlock]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &block, db.Values{
		"barber_id":  form.BarberID,
		"date":       form.Date,
		"start_hour": form.StartHour,
		"end_hour":   form.EndHour,
		"all_day":    form.AllDay,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(block)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageServiceCatalog()); err != nil {
		return web.Fail(err)
	}

	block, err := model.FromRoute[models.CalendarBlock](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &block); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
