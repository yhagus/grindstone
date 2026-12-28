package conf

import (
	"errors"
	"fmt"
	"mime"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// megabyte is the unit of the limits.
	megabyte = 1 << 20
	// maxFileMegabytes is just below what S3 takes in one request.
	maxFileMegabytes = 5000
	// maxQuotaMegabytes keeps the bytes exact in the numbers of JavaScript.
	maxQuotaMegabytes = 1_000_000_000
)

// bucketName is what every S3-compatible server accepts as a bucket name.
var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)

// loadStorage reads and checks the object storage settings into cfg. It leaves
// them empty without the two keys, because the server also runs without storage.
func loadStorage(cfg *Config, lookup func(string) string) error {
	if lookup("STORAGE_ACCESS_KEY") == "" && lookup("STORAGE_SECRET_KEY") == "" {
		return nil
	}
	cfg.StorageEndpoint = strings.TrimSuffix(lookup("STORAGE_ENDPOINT"), "/")
	cfg.StoragePublicEndpoint = strings.TrimSuffix(lookup("STORAGE_PUBLIC_ENDPOINT"), "/")
	cfg.StorageRegion = strings.TrimSpace(lookup("STORAGE_REGION"))
	cfg.StorageBucket = lookup("STORAGE_BUCKET")
	cfg.StorageAccessKey, cfg.StorageSecretKey = lookup("STORAGE_ACCESS_KEY"), lookup("STORAGE_SECRET_KEY")
	if err := checkStorage(cfg); err != nil {
		return err
	}
	return loadStorageLimits(cfg, lookup)
}

// loadStorageLimits reads into cfg what members can attach and for how long an upload keeps
// its room.
func loadStorageLimits(cfg *Config, lookup func(string) string) error {
	for _, setting := range []struct {
		key     string
		target  *int64
		largest int64
	}{
		{"STORAGE_MAX_FILE_MB", &cfg.StorageMaxFileBytes, maxFileMegabytes},
		{"STORAGE_WORKSPACE_QUOTA_MB", &cfg.StorageWorkspaceQuotaBytes, maxQuotaMegabytes},
	} {
		n, err := strconv.ParseInt(lookup(setting.key), 10, 64)
		if err != nil || n < 1 || n > setting.largest {
			return fmt.Errorf("%s must be a whole number from 1 to %d", setting.key, setting.largest)
		}
		*setting.target = n * megabyte
	}
	types, err := parseMediaTypes(lookup("STORAGE_ALLOWED_TYPES"))
	if err != nil {
		return err
	}
	cfg.StorageAllowedTypes = types
	for key, target := range map[string]*int32{"STORAGE_UPLOAD_EXPIRY": &cfg.StorageUploadExpirySeconds, "STORAGE_CLEANUP_INTERVAL": &cfg.StorageCleanupIntervalSeconds} {
		d, err := time.ParseDuration(lookup(key))
		if err != nil || d < time.Second || d > 24*time.Hour || d%time.Second != 0 {
			return fmt.Errorf("%s must be a whole-second duration from 1s to 24h", key)
		}
		*target = int32(d / time.Second)
	}
	return nil
}

// parseMediaTypes reads a comma-separated list of exact media types and returns each once
// in lower case.
func parseMediaTypes(list string) ([]string, error) {
	var types []string
	for entry := range strings.SplitSeq(list, ",") {
		mediaType, parameters, err := mime.ParseMediaType(entry)
		if err != nil || len(parameters) > 0 || !strings.Contains(mediaType, "/") || strings.Contains(mediaType, "*") {
			return nil, errors.New("STORAGE_ALLOWED_TYPES must list exact media types separated by commas, such as image/png,application/pdf")
		}
		if !slices.Contains(types, mediaType) {
			types = append(types, mediaType)
		}
	}
	return types, nil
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
