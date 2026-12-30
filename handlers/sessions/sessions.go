package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(*web.Request) *web.Response {
	return web.Redirect("/login")
}

func CSRF(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"token": r.Session().Token()})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Username, form.Password, form.Remember, rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user == nil || !user.IsActive || !user.IsAdmin {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("username", "No se pudo iniciar sesión con esos datos.")
	}

	return web.JSON(user)
}

func Show(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Sesión cerrada."})
}
