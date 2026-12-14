package auth

import (
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apiresponse"
	"app/models"
	"app/services"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func (f *credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Password, rule.Required),
	)
}

//openapi:response 401 @error "The email or password is incorrect."
func Login(r *web.Request) *web.Response {
	var form credentials
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if len(form.Password) > hash.MaxBytes {
		return web.Invalid("password", "The password must be at most 72 bytes.")
	}

	token, err := services.From(r).Accounts.Login(r, form.Email, form.Password)
	if err != nil {
		return apiresponse.Error(err)
	}

	return apiresponse.OK(tokenResponse{token.Value, "Bearer", token.ExpiresAt}).WithHeader("Cache-Control", "no-store")
}

func Logout(r *web.Request) *web.Response {
	if err := services.From(r).Accounts.Logout(r, r.BearerToken()); err != nil {
		return apiresponse.Error(err)
	}

	return web.NoContent()
}

func UserFromBearerToken(r *web.Request) (*models.User, error) {
	return services.From(r).Accounts.UserForToken(r, r.BearerToken())
}
