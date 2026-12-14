package users

import (
	"errors"
	"net/http"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type registration struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), rule.Regex(`^[^\x00]+$`)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Password, rule.Required, rule.Min(12)),
	)
}

func Register(r *web.Request) *web.Response {
	var form registration
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if len(form.Password) > hash.MaxBytes {
		return web.Invalid("password", "The password must be at most 72 bytes.")
	}

	user, err := services.From(r).Accounts.Register(r, form.Name, form.Email, form.Password)
	if errors.Is(err, services.ErrEmailTaken) {
		return web.Invalid("email", "The email has already been taken.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user).WithStatus(http.StatusCreated)
}

func GetProfile(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r)).WithHeader("Cache-Control", "no-store")
}
