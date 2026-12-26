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
	if err := checkStorage(cfg, lookup); err != nil {
		return err
	}
	cfg.StorageEndpoint = strings.TrimSuffix(lookup("STORAGE_ENDPOINT"), "/")
	cfg.StoragePublicEndpoint = strings.TrimSuffix(lookup("STORAGE_PUBLIC_ENDPOINT"), "/")
	cfg.StorageRegion = strings.TrimSpace(lookup("STORAGE_REGION"))
	cfg.StorageBucket = lookup("STORAGE_BUCKET")
	cfg.StorageAccessKey, cfg.StorageSecretKey = lookup("STORAGE_ACCESS_KEY"), lookup("STORAGE_SECRET_KEY")
	return nil
}

// ValidateStorage reports whether object storage is configured. Loading has
// already checked the settings that are present.
func (cfg *Config) ValidateStorage() error {
	if cfg.StorageAccessKey == "" {
		return errors.New("STORAGE_ACCESS_KEY and STORAGE_SECRET_KEY must hold the keys of the object storage: run make setup")
	}
	return nil
}

// checkStorage checks the object storage settings. Browsers open the signed
// links, so only an installation in local mail mode, which may serve a single
// machine, can use a local address for them in production.
func checkStorage(cfg *Config, lookup func(string) string) error {
	for _, key := range []string{"STORAGE_ENDPOINT", "STORAGE_PUBLIC_ENDPOINT"} {
		endpoint, err := url.Parse(lookup(key))
		if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Hostname() == "" || endpoint.User != nil || strings.TrimSuffix(endpoint.Path, "/") != "" || endpoint.RawQuery != "" || endpoint.Fragment != "" {
			return fmt.Errorf("%s must be an http or https URL without a path, such as http://127.0.0.1:9000", key)
		}
		if key == "STORAGE_PUBLIC_ENDPOINT" && cfg.AppEnv == "production" && cfg.MailMode == MailModeSMTP && reservedHost(endpoint.Hostname()) {
			return errors.New("STORAGE_PUBLIC_ENDPOINT must be reachable by browsers in production, not a local or example host")
		}
	}
	if strings.TrimSpace(lookup("STORAGE_REGION")) == "" {
		return errors.New("STORAGE_REGION must name a region; us-east-1 suits servers without regions")
	}
	if !bucketName.MatchString(lookup("STORAGE_BUCKET")) {
		return errors.New("STORAGE_BUCKET must be 3 to 63 lowercase letters, digits and hyphens")
	}
	access, secret := lookup("STORAGE_ACCESS_KEY"), lookup("STORAGE_SECRET_KEY")
	if len(access) < 3 || weakStorageKey(access) {
		return errors.New("STORAGE_ACCESS_KEY requires a non-default key of at least 3 characters without spaces")
	}
	if len(secret) < 8 || weakStorageKey(secret) || secret == access {
		return errors.New("STORAGE_SECRET_KEY requires a non-default key of at least 8 characters without spaces, different from STORAGE_ACCESS_KEY")
	}
	return nil
}

// weakStorageKey reports whether value is a placeholder, the published default
// of RustFS or MinIO, or no single word.
func weakStorageKey(value string) bool {
	return placeholder(value) || value == "rustfsadmin" || value == "minioadmin" || strings.ContainsAny(value, " \t\r\n")
}
