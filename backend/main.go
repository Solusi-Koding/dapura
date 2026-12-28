package main

import (
	"os"

	laravel "go.laravel.com"

	"dapura/bootstrap"
)

func main() {
	_ = os.MkdirAll("storage", 0o755)
	laravel.Run(bootstrap.Options())
}
