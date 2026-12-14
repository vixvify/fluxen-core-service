package apiresponse

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/services"
)

var statusByKind = map[services.ErrorKind]int{
	services.ErrorValidation:   http.StatusUnprocessableEntity,
	services.ErrorUnauthorized: http.StatusUnauthorized,
	services.ErrorNotFound:     http.StatusNotFound,
	services.ErrorConflict:     http.StatusConflict,
}

func Error(err error) *web.Response {
	failure, ok := errors.AsType[*services.BusinessError](err)
	if !ok {
		return web.Fail(err)
	}
	if field := failure.Field(); field != "" {
		return web.Invalid(field, failure.Error())
	}
	status, ok := statusByKind[failure.Kind()]
	if !ok {
		return web.Fail(err)
	}
	return web.Abortf(status, "%s", failure.Error())
}

type ErrorBody struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  validation.Errors `json:"errors,omitempty"`
}

func FormatError(r *web.Request, res *web.Response, err error) *web.Response {
	if r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/api/") {
		return res
	}

	body := ErrorBody{Message: http.StatusText(res.Status)}
	if res.Status < http.StatusInternalServerError {
		body.Message = web.PublicMessage(r, err)
	}
	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		body.Errors = invalid.Fields
	}

	json := web.JSON(body)
	res.Body = json.Body
	res.Header.Del("Content-Length")
	return res.WithHeader("Content-Type", json.Header.Get("Content-Type"))
}
