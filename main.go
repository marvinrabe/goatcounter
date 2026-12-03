package main

import (
	// The dashboard's timezone, TZ, must load without the system's zoneinfo.
	_ "time/tzdata"

	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
