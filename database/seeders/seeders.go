package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "sample_traffic", Run: sampleTraffic},
}
