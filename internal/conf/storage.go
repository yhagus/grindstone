package conf

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// bucketName is what every S3-compatible server accepts as a bucket name.
var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)

// loadStorage reads and checks the object storage settings into cfg. It leaves
// them empty without the two keys, because no server role uses storage yet.
func loadStorage(cfg *Config, lookup func(string) string) error {
	if lookup("STORAGE_ACCESS_KEY") == "" && lookup("STORAGE_SECRET_KEY") == "" {
		return nil
	}
	cfg.StorageEndpoint = strings.TrimSuffix(lookup("STORAGE_ENDPOINT"), "/")
	cfg.StoragePublicEndpoint = strings.TrimSuffix(lookup("STORAGE_PUBLIC_ENDPOINT"), "/")
	cfg.StorageRegion = strings.TrimSpace(lookup("STORAGE_REGION"))
	cfg.StorageBucket = lookup("STORAGE_BUCKET")
	cfg.StorageAccessKey, cfg.StorageSecretKey = lookup("STORAGE_ACCESS_KEY"), lookup("STORAGE_SECRET_KEY")
	return checkStorage(cfg)
}

// ValidateStorage reports whether object storage is configured. Loading has
// already checked the settings that are present.
func (cfg *Config) ValidateStorage() error {
	if cfg.StorageAccessKey == "" {
		return errors.New("STORAGE_ACCESS_KEY and STORAGE_SECRET_KEY must hold the keys of the object storage: run make setup")
	}
	return nil
}

// checkStorage checks the object storage settings in cfg. Browsers open the
// signed links, so only an installation in local mail mode, which may serve a
// single machine, can use a local address for them in production.
func checkStorage(cfg *Config) error {
	for _, setting := range []struct{ key, value string }{
		{"STORAGE_ENDPOINT", cfg.StorageEndpoint},
		{"STORAGE_PUBLIC_ENDPOINT", cfg.StoragePublicEndpoint},
	} {
		endpoint, err := url.Parse(setting.value)
		if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Path != "" || endpoint.RawQuery != "" || endpoint.Fragment != "" {
			return fmt.Errorf("%s must be an http or https URL without a path, such as http://127.0.0.1:9000", setting.key)
		}
		if setting.key == "STORAGE_PUBLIC_ENDPOINT" && cfg.AppEnv == "production" && cfg.SendsMail() && reservedHost(endpoint.Hostname()) {
			return errors.New("STORAGE_PUBLIC_ENDPOINT must be reachable by browsers in production, not a local or example host")
		}
	}
	if cfg.StorageRegion == "" {
		return errors.New("STORAGE_REGION must name a region; us-east-1 suits servers without regions")
	}
	if !bucketName.MatchString(cfg.StorageBucket) {
		return errors.New("STORAGE_BUCKET must be 3 to 63 lowercase letters, digits and hyphens")
	}
	if len(cfg.StorageAccessKey) < 3 || weakStorageKey(cfg.StorageAccessKey) {
		return errors.New("STORAGE_ACCESS_KEY requires a non-default key of at least 3 characters without spaces")
	}
	if len(cfg.StorageSecretKey) < 8 || weakStorageKey(cfg.StorageSecretKey) || cfg.StorageSecretKey == cfg.StorageAccessKey {
		return errors.New("STORAGE_SECRET_KEY requires a non-default key of at least 8 characters without spaces, different from STORAGE_ACCESS_KEY")
	}
	return nil
}

// weakStorageKey reports whether value is a placeholder, the published default
// of RustFS or MinIO, or no single word.
func weakStorageKey(value string) bool {
	return placeholder(value) || value == "rustfsadmin" || value == "minioadmin" || strings.ContainsAny(value, " \t\r\n")
}
