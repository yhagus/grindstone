package conf

import (
	"crypto/ecdh"
	"encoding/hex"
	"errors"
	"net/mail"
	"net/netip"
	"net/url"
	"strings"
)

// loadPush reads the settings of browser push into cfg. Call it after loadMail.
func loadPush(cfg *Config, lookup func(string) string) error {
	cfg.VapidPrivateKey = strings.TrimSpace(lookup("VAPID_PRIVATE_KEY"))
	if cfg.VapidPrivateKey != "" {
		key, err := hex.DecodeString(cfg.VapidPrivateKey)
		if err == nil {
			_, err = ecdh.P256().NewPrivateKey(key)
		}
		if err != nil || placeholder(cfg.VapidPrivateKey) {
			return errors.New("VAPID_PRIVATE_KEY requires 32 random bytes encoded as hex")
		}
	}
	cfg.VapidSubject = strings.TrimSpace(lookup("VAPID_SUBJECT"))
	if cfg.VapidSubject == "" {
		from, err := mail.ParseAddress(cfg.MailFrom)
		if err != nil {
			return errors.New("MAIL_FROM must be an email address such as Starter <no-reply@example.com>")
		}
		cfg.VapidSubject = "mailto:" + from.Address
	}
	contact, err := url.Parse(cfg.VapidSubject)
	if err != nil || (contact.Scheme != "https" || contact.Host == "") && (contact.Scheme != "mailto" || !strings.Contains(contact.Opaque, "@")) {
		return errors.New("VAPID_SUBJECT must be a mailto: or https: URL")
	}
	for value := range strings.SplitSeq(lookup("PUSH_ALLOWED_NETWORKS"), ",") {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			return errors.New("PUSH_ALLOWED_NETWORKS must be a comma-separated list of CIDR prefixes")
		}
		cfg.PushAllowedNetworks = append(cfg.PushAllowedNetworks, prefix.Masked().String())
	}
	return nil
}
