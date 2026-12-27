package mail_test

import (
	"encoding/hex"
	"strings"
	"testing"

	"grindstone/internal/biz"
)

// testLanguage reads the mail that public requests cause in each language, and
// how the Accept-Language header of the request selects it.
func testLanguage(t *testing.T, s *suite) {
	api := start(t, s.binary, "api")
	worker := start(t, s.binary, "worker")
	api.waitHealthy(t)

	// The name contains words that the templates translate.
	const name, escapedName = "Hello <Password>", "Hello &lt;Password&gt;"

	// LINK stands for the mailed link, which differs in every message.
	type content struct {
		subject, text string
		html          []string
	}
	for _, tt := range []struct {
		language               string
		verify, reset, changed content
		footer                 string
	}{
		{
			language: "en",
			verify: content{
				subject: "Verify your email address",
				text: "Hello Hello <Password>,\n\nConfirm your email address by opening this link:\n\nLINK\n\n" +
					"The link works once. If you did not create an account, ignore this email.",
				html: []string{
					"<title>Verify your email address</title>",
					"<p>Hello " + escapedName + ",</p>",
					"<p>Confirm your email address by opening this link:</p>",
					">Verify email address</a>",
					"<p>The link works once. If you did not create an account, ignore this email.</p>",
				},
			},
			reset: content{
				subject: "Reset your password",
				text: "Hello Hello <Password>,\n\nChoose a new password by opening this link:\n\nLINK\n\n" +
					"The link works once and signs you out everywhere. If you did not ask to reset your password, ignore this email.",
				html: []string{
					"<title>Reset your password</title>",
					"<p>Hello " + escapedName + ",</p>",
					"<p>Choose a new password by opening this link:</p>",
					">Reset password</a>",
					"<p>The link works once and signs you out everywhere. If you did not ask to reset your password, ignore this email.</p>",
				},
			},
			changed: content{
				subject: "Your password was changed",
				text: "Hello Hello <Password>,\n\nYour password was just changed and your other sessions were signed out.\n\n" +
					"If you did not change it, reset your password now and review your account.",
				html: []string{
					"<title>Your password was changed</title>",
					"<p>Hello " + escapedName + ",</p>",
					"<p>Your password was just changed and your other sessions were signed out.</p>",
					"<p>If you did not change it, reset your password now and review your account.</p>",
				},
			},
			footer: "You received this email because of activity on your account.",
		},
		{
			language: "id",
			verify: content{
				subject: "Verifikasi alamat email Anda",
				text: "Halo Hello <Password>,\n\nKonfirmasikan alamat email Anda dengan membuka tautan ini:\n\nLINK\n\n" +
					"Tautan ini hanya berlaku sekali. Jika Anda tidak membuat akun, abaikan email ini.",
				html: []string{
					"<title>Verifikasi alamat email Anda</title>",
					"<p>Halo " + escapedName + ",</p>",
					"<p>Konfirmasikan alamat email Anda dengan membuka tautan ini:</p>",
					">Verifikasi alamat email</a>",
					"<p>Tautan ini hanya berlaku sekali. Jika Anda tidak membuat akun, abaikan email ini.</p>",
				},
			},
			reset: content{
				subject: "Atur ulang kata sandi Anda",
				text: "Halo Hello <Password>,\n\nPilih kata sandi baru dengan membuka tautan ini:\n\nLINK\n\n" +
					"Tautan ini hanya berlaku sekali dan akan mengeluarkan Anda dari semua perangkat. Jika Anda tidak meminta pengaturan ulang kata sandi, abaikan email ini.",
				html: []string{
					"<title>Atur ulang kata sandi Anda</title>",
					"<p>Halo " + escapedName + ",</p>",
					"<p>Pilih kata sandi baru dengan membuka tautan ini:</p>",
					">Atur ulang kata sandi</a>",
					"<p>Tautan ini hanya berlaku sekali dan akan mengeluarkan Anda dari semua perangkat. Jika Anda tidak meminta pengaturan ulang kata sandi, abaikan email ini.</p>",
				},
			},
			changed: content{
				subject: "Kata sandi Anda telah diubah",
				text: "Halo Hello <Password>,\n\nKata sandi Anda baru saja diubah dan sesi Anda yang lain telah diakhiri.\n\n" +
					"Jika bukan Anda yang mengubahnya, segera atur ulang kata sandi Anda dan periksa akun Anda.",
				html: []string{
					"<title>Kata sandi Anda telah diubah</title>",
					"<p>Halo " + escapedName + ",</p>",
					"<p>Kata sandi Anda baru saja diubah dan sesi Anda yang lain telah diakhiri.</p>",
					"<p>Jika bukan Anda yang mengubahnya, segera atur ulang kata sandi Anda dan periksa akun Anda.</p>",
				},
			},
			footer: "Anda menerima email ini karena ada aktivitas pada akun Anda.",
		},
	} {
		t.Run("every mail in "+tt.language, func(t *testing.T) {
			addr := newAddress()
			// post sends one request in the language and returns the mail it causes.
			post := func(path, body, bearer string, status int) message {
				t.Helper()
				do(t, "POST", api.auth()+path, body, bearer, status, "", nil, "Accept-Language", tt.language)
				return s.waitMail(t, s.state.LatestOutboxEvent(t), 1)[0]
			}
			check := func(m message, want content, link string) {
				t.Helper()
				if m.Subject != want.subject {
					t.Errorf("Subject = %q, want %q", m.Subject, want.subject)
				}
				text := strings.TrimSpace(strings.ReplaceAll(m.Text, "\r\n", "\n"))
				if wantText := strings.ReplaceAll(want.text, "LINK", link); text != wantText {
					t.Errorf("text = %q, want %q", text, wantText)
				}
				for _, part := range append(want.html, `<html lang="`+tt.language+`">`, tt.footer) {
					if !strings.Contains(m.HTML, part) {
						t.Errorf("HTML lacks %q:\n%s", part, m.HTML)
					}
				}
			}

			registered := post("/register", `{"email":"`+addr+`","password":"`+accountPassword+`","name":"`+name+`"}`, "", 201)
			check(registered, tt.verify, webAppURL+"/verify-email?token="+s.verificationToken(t, addr, 1))
			resent := post("/email/resend", `{"email":"`+addr+`"}`, "", 202)
			verification := s.verificationToken(t, addr, 2)
			check(resent, tt.verify, webAppURL+"/verify-email?token="+verification)
			forgotten := post("/password/forgot", `{"email":"`+addr+`"}`, "", 202)
			check(forgotten, tt.reset, webAppURL+"/reset-password?token="+s.resetToken(t, addr, 1))

			call(t, "POST", api.auth()+"/email/verify", `{"token":"`+verification+`"}`, 204, "", nil)
			var session login
			call(t, "POST", api.auth()+"/login", `{"email":"`+addr+`","password":"`+accountPassword+`"}`, 200, "", &session)
			changed := post("/password/change", `{"currentPassword":"`+accountPassword+`","newPassword":"another-horse"}`, session.AccessToken, 204)
			check(changed, tt.changed, "")
		})
	}

	const english, indonesian = "Verify your email address", "Verifikasi alamat email Anda"
	for _, tt := range []struct {
		name    string
		headers []string
		subject string
	}{
		{"no header", nil, english},
		{"empty header", []string{"Accept-Language", ""}, english},
		{"region", []string{"Accept-Language", "id-ID"}, indonesian},
		{"case and spaces", []string{"Accept-Language", " ID-id ; Q=0.9 , en;q=0.8"}, indonesian},
		{"list of a browser", []string{"Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7"}, indonesian},
		{"higher weight later", []string{"Accept-Language", "en;q=0.4, id;q=0.8"}, indonesian},
		{"equal weights keep their order", []string{"Accept-Language", "en, id"}, english},
		{"refused language", []string{"Accept-Language", "id;q=0"}, english},
		{"unsupported language", []string{"Accept-Language", "fr-FR"}, english},
		{"unsupported language before a supported one", []string{"Accept-Language", "fr, xx;q=0.9, id;q=0.5"}, indonesian},
		{"language that starts like a supported one", []string{"Accept-Language", "idx"}, english},
		{"malformed entry", []string{"Accept-Language", ";;, en;q=high, id;q=0.1"}, indonesian},
		{"request from the web application on another origin", []string{"Accept-Language", "id", "Origin", webAppURL, "Sec-Fetch-Site", "cross-site"}, indonesian},
	} {
		t.Run(tt.name, func(t *testing.T) {
			do(t, "POST", api.auth()+"/register", `{"email":"`+newAddress()+`","password":"`+accountPassword+`","name":"Ada"}`, "", 201, "", nil, tt.headers...)
			if got := s.waitMail(t, s.state.LatestOutboxEvent(t), 1)[0].Subject; got != tt.subject {
				t.Errorf("Subject = %q, want %q", got, tt.subject)
			}
		})
	}

	t.Run("language of the account", func(t *testing.T) {
		addr := newAddress()
		do(t, "POST", api.auth()+"/register", `{"email":"`+addr+`","password":"`+accountPassword+`","name":"Ada"}`, "", 201, "", nil)
		call(t, "POST", api.auth()+"/email/verify", `{"token":"`+s.verificationToken(t, addr, 1)+`"}`, 204, "", nil)
		var session login
		call(t, "POST", api.auth()+"/login", `{"email":"`+addr+`","password":"`+accountPassword+`"}`, 200, "", &session)
		for _, tt := range []struct{ name, preferences, header, subject string }{
			{"nothing saved", "", "id", "Atur ulang kata sandi Anda"},
			{"only another field saved", `{"theme":"dark"}`, "id", "Atur ulang kata sandi Anda"},
			{"Indonesian wins over an English request", `{"language":"id"}`, "en", "Atur ulang kata sandi Anda"},
			{"English wins over an Indonesian request", `{"language":"en"}`, "id", "Reset your password"},
			{"unset again", `{"language":""}`, "id", "Atur ulang kata sandi Anda"},
		} {
			if tt.preferences != "" {
				do(t, "PATCH", api.auth()+"/me/preferences", tt.preferences, session.AccessToken, 200, "", nil)
			}
			do(t, "POST", api.auth()+"/password/forgot", `{"email":"`+addr+`"}`, "", 202, "", nil, "Accept-Language", tt.header)
			if got := s.waitMail(t, s.state.LatestOutboxEvent(t), 1)[0].Subject; got != tt.subject {
				t.Errorf("%s: Subject = %q, want %q", tt.name, got, tt.subject)
			}
		}
	})

	// No request records these payloads: a version before mail had languages
	// did, or a later one with more languages.
	for _, tt := range []struct{ name, language string }{
		{"payload without a language", ""},
		{"payload with an unknown language", `,"language":"fr"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			key, err := hex.DecodeString(outboxKey)
			if err != nil {
				t.Fatal(err)
			}
			outbox, err := biz.NewOutbox(key)
			if err != nil {
				t.Fatal(err)
			}
			id, err := outbox.Record(t.Context(), s.state, biz.OutboxMessage{Kind: "password_changed",
				Payload: []byte(`{"to":"` + newAddress() + `","name":"Ada"` + tt.language + `}`)})
			if err != nil {
				t.Fatal(err)
			}
			m := s.waitMail(t, id, 1)[0]
			if m.Subject != "Your password was changed" || !strings.Contains(m.Text, "Hello Ada,") || !strings.Contains(m.HTML, `<html lang="en">`) {
				t.Errorf("mail = %q\n%s\n%s, want it in English", m.Subject, m.Text, m.HTML)
			}
		})
	}

	api.shutdown(t)
	worker.shutdown(t)
}
