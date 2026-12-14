package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

//go:generate go run . openapi:generate
//go:generate node scripts/openapi-responses.mjs

func main() {
	laravel.Run(bootstrap.Options())
}
