package conf

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// loadPages reads the settings for the content of pages into cfg.
func loadPages(cfg *Config, lookup func(string) string) error {
	size, err := strconv.ParseInt(lookup("PAGE_MAX_SIZE_KB"), 10, 32)
	if err != nil || size < 16 || size > 16384 {
		return errors.New("PAGE_MAX_SIZE_KB must be a whole number from 16 to 16384")
	}
	cfg.PageMaxBytes = int32(size) << 10
	if cfg.PageMessages, err = parseLimit(lookup("PAGE_MESSAGE_LIMIT")); err != nil {
		return errors.New("PAGE_MESSAGE_LIMIT must be <limit>/<duration>, for example 600/10s")
	}
	after, err := strconv.ParseInt(lookup("PAGE_COMPACT_AFTER"), 10, 32)
	if err != nil || after < 1 || after > 100000 {
		return errors.New("PAGE_COMPACT_AFTER must be a whole number from 1 to 100000")
	}
	cfg.PageCompactAfter = int32(after)
	interval, err := parseSeconds(lookup("PAGE_UPKEEP_INTERVAL"))
	if err != nil || interval > int32(time.Hour/time.Second) {
		return errors.New("PAGE_UPKEEP_INTERVAL must be a whole-second duration from 1s to 1h")
	}
	cfg.PageUpkeepIntervalSeconds = interval
	if err := loadPageVersions(cfg, lookup); err != nil {
		return err
	}
	return loadPageExports(cfg, lookup)
}

func loadPageVersions(cfg *Config, lookup func(string) string) error {
	after, err := parseSeconds(lookup("PAGE_VERSION_AFTER"))
	if err != nil || after > int32(24*time.Hour/time.Second) {
		return errors.New("PAGE_VERSION_AFTER must be a whole-second duration from 1s to 24h")
	}
	cfg.PageVersionAfterSeconds = after
	edits, err := strconv.ParseInt(lookup("PAGE_VERSION_AFTER_EDITS"), 10, 32)
	if err != nil || edits < 1 || edits > 1000000 {
		return errors.New("PAGE_VERSION_AFTER_EDITS must be a whole number from 1 to 1000000")
	}
	cfg.PageVersionAfterEdits = int32(edits)
	interval, err := parseSeconds(lookup("PAGE_VERSION_INTERVAL"))
	if err != nil || interval > int32(time.Hour/time.Second) {
		return errors.New("PAGE_VERSION_INTERVAL must be a whole-second duration from 1s to 1h")
	}
	cfg.PageVersionIntervalSeconds = interval
	return nil
}

// loadPageExports reads the limits of exported pages into cfg.
func loadPageExports(cfg *Config, lookup func(string) string) error {
	limit := func(key string, most int64) (int64, error) {
		n, err := strconv.ParseInt(lookup(key), 10, 64)
		if err != nil || n < 1 || n > most {
			return 0, fmt.Errorf("%s must be a whole number from 1 to %d", key, most)
		}
		return n, nil
	}
	concurrency, err := limit("PAGE_EXPORT_CONCURRENCY", 100)
	if err != nil {
		return err
	}
	size, err := limit("PAGE_EXPORT_MAX_MB", 500)
	if err != nil {
		return err
	}
	images, err := limit("PAGE_EXPORT_IMAGES_MB", 500)
	if err != nil {
		return err
	}
	pixels, err := limit("PAGE_EXPORT_IMAGE_MEGAPIXELS", 200)
	if err != nil {
		return err
	}
	cfg.PageExportConcurrency, cfg.PageExportMaxBytes = int32(concurrency), size*megabyte
	cfg.PageExportMaxImageBytes, cfg.PageExportMaxImagePixels = images*megabyte, pixels*1_000_000
	return nil
}
