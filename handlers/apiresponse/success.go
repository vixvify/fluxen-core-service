package apiresponse

import (
	"net/http"

	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

type Envelope[T any] struct {
	Success bool        `json:"success"`
	Data    T           `json:"data"`
	Meta    *Pagination `json:"meta,omitempty"`
}

type Pagination struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
}

func OK[T any](data T) *web.Response {
	return web.JSON(Envelope[T]{Success: true, Data: data})
}

func Created[T any](data T) *web.Response {
	return OK(data).WithStatus(http.StatusCreated)
}

func Paginated[T any](page *pagination.Paginator[T]) *web.Response {
	return web.JSON(Envelope[[]T]{
		Success: true,
		Data:    page.Items(),
		Meta: &Pagination{
			CurrentPage: page.CurrentPage(),
			LastPage:    page.LastPage(),
			PerPage:     page.PerPage(),
			Total:       page.Total(),
		},
	})
}
