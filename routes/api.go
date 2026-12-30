package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/calendarblocks"
	"app/handlers/categories"
	servicehandlers "app/handlers/services"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/auth/token", apitokens.Store).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-token"))

	route.Get("/categories-services", categories.Index)
	route.Get("/services", servicehandlers.Index)

	route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/admin/services", servicehandlers.AdminIndex)
		route.Post("/categories-services", categories.Store)
		route.Patch("/categories-services/{category_service}", categories.Update)
		route.Post("/services", servicehandlers.Store)
		route.Patch("/services/{service}", servicehandlers.Update)
		route.Get("/calendar-blocks", calendarblocks.Index)
		route.Get("/calendar-blocks/{calendar_block}", calendarblocks.Show)
		route.Post("/calendar-blocks", calendarblocks.Store)
		route.Patch("/calendar-blocks/{calendar_block}", calendarblocks.Update)
		route.Delete("/calendar-blocks/{calendar_block}", calendarblocks.Destroy)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
