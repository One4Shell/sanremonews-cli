package config

import (
	"os"
	"time"
)

// Config holds the resolved runtime settings. Resolution order is
// flag > environment variable > default; cmd/ applies flag values after
// calling Defaults().
type Config struct {
	APIURL  string
	Timeout time.Duration
}

// Env returns env[name] if set and non-empty, otherwise def.
func Env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// Defaults returns the baseline configuration read from environment variables
// prefixed with the CLI name (e.g. APP_CLI_API_URL) plus sane defaults.
func Defaults(envPrefix string) Config {
	return Config{
		APIURL:  Env(envPrefix+"_API_URL", "https://www.sanremonews.it"),
		Timeout: 30 * time.Second,
	}
}
