package conf

import (
	"errors"
	"net/mail"
	"net/url"
	"strings"
)

// The values of MAIL_MODE.
const (
	// MailModeSMTP delivers mail through SMTP_ADDR.
	MailModeSMTP = "smtp"
	// MailModeLocal runs without a mail server: no mail leaves the
	// installation and no visitor can register an account. Only the setting
	// itself selects it, never a missing SMTP_ADDR.
	MailModeLocal = "local"
)

// SendsMail reports whether mail leaves the installation. It does not in local
// mail mode.
func (cfg *Config) SendsMail() bool { return cfg.MailMode == MailModeSMTP }

// loadMail reads the mail mode, the SMTP transport and the settings mail
// content depends on. SMTP_ADDR is checked with the other addresses.
func loadMail(cfg *Config, lookup func(string) string) error {
	cfg.MailMode = lookup("MAIL_MODE")
	if cfg.MailMode != MailModeSMTP && cfg.MailMode != MailModeLocal {
		return errors.New("MAIL_MODE must be smtp or local")
	}
	cfg.SmtpAddr = lookup("SMTP_ADDR")
	cfg.SmtpUsername = lookup("SMTP_USERNAME")
	cfg.SmtpPassword = lookup("SMTP_PASSWORD")
	if (cfg.SmtpUsername == "") != (cfg.SmtpPassword == "") {
		return errors.New("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}
	from, err := mail.ParseAddress(lookup("MAIL_FROM"))
	if err != nil {
		return errors.New("MAIL_FROM must be an email address such as Starter <no-reply@example.com>")
	}
	cfg.MailFrom = from.String()
	app, err := url.Parse(lookup("WEB_APP_URL"))
	if err != nil || (app.Scheme != "http" && app.Scheme != "https") || app.Host == "" || app.User != nil || app.RawQuery != "" || app.Fragment != "" {
		return errors.New("WEB_APP_URL must be an http or https URL without query or fragment")
	}
	cfg.WebAppUrl = strings.TrimSuffix(app.String(), "/")
	return nil
}
