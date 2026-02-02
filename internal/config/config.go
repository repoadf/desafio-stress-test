package config

import "net/url"

type Config struct {
	URL         *url.URL
	Requests    int
	Concurrency int
}
