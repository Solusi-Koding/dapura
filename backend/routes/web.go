package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"dapura/handlers/spa"
)

func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/", spa.Serve)
	route.Fallback(spa.Serve)
}
