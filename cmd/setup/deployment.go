package main

import (
	"errors"
	"maps"
)

// containerSettings returns the settings that the API and queue containers of a
// deployment get when .env holds values. It repeats the environments of
// compose.deploy.yaml and compose.deploy.local.yaml, which override .env,
// because setup also runs where Docker Compose is out of reach.
func containerSettings(values map[string]string) (map[string]string, error) {
	// An empty setting counts as missing, as in Compose.
	or := func(key, fallback string) string {
		if value := values[key]; value != "" {
			return value
		}
		return fallback
	}
	settings := maps.Clone(values)
	maps.Copy(settings, map[string]string{
		"HTTP_ADDR":    ":8000",
		"TRUST_PROXY":  "true",
		"DB_BUNDLED":   "false",
		"WEB_APP_URL":  or("WEB_APP_URL", "http://localhost:"+or("WEB_PORT", "8000")),
		"CORS_ORIGINS": values["CORS_ORIGINS"],
	})
	switch or("DEPLOY_DEPENDENCIES", "local") {
	case "external":
	case "local":
		maps.Copy(settings, map[string]string{
			"DB_ADDR":                 "postgres:5432",
			"DB_BUNDLED":              "true",
			"DB_SSLMODE":              "disable",
			"REDIS_ADDR":              "redis:6379",
			"STORAGE_ENDPOINT":        "http://rustfs:9000",
			"STORAGE_PUBLIC_ENDPOINT": or("STORAGE_PUBLIC_ENDPOINT", "http://localhost:"+or("STORAGE_PORT", "9000")),
		})
	default:
		return nil, errors.New("DEPLOY_DEPENDENCIES must be local or external")
	}
	return settings, nil
}
