package migration_test

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"grindstone/tests/support"
)

// vapidKey is the private key of the installation, for tests only.
const vapidKey = "5c1a3f7e92b4d6081e2f3a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f"

// pushService stands in for the push service of a browser maker. It decrypts with crypto of its
// own what it receives, as the browser would.
type pushService struct {
	*httptest.Server
	browser *ecdh.PrivateKey
	secret  []byte

	mu       sync.Mutex
	status   int
	received []pushed
}

// pushed is one request to the push service.
type pushed struct{ Path, Topic, TTL, Content string }

// newBrowser returns the key with which a browser reads its messages.
func newBrowser(t *testing.T) *ecdh.PrivateKey {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func startPushService(t *testing.T) *pushService {
	t.Helper()
	p := &pushService{browser: newBrowser(t), secret: []byte("sixteen byte key"), status: http.StatusCreated}
	p.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		p.requireSigned(t, r.Header.Get("Authorization"))
		p.mu.Lock()
		defer p.mu.Unlock()
		p.received = append(p.received, pushed{r.URL.Path, r.Header.Get("Topic"), r.Header.Get("TTL"), p.decrypt(t, body)})
		w.Header().Set("Location", "/moved")
		w.WriteHeader(p.status)
	}))
	t.Cleanup(p.Close)
	return p
}

// trust returns the setting that makes a server accept the certificate of p.
func (p *pushService) trust(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "push.pem")
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: p.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	return "SSL_CERT_FILE=" + file
}

// requireSigned checks the signature of the installation for this push service (RFC 8292).
func (p *pushService) requireSigned(t *testing.T, authorization string) {
	token, key, _ := strings.Cut(strings.TrimPrefix(authorization, "vapid t="), ", k=")
	point, err := base64.RawURLEncoding.DecodeString(key)
	if err != nil {
		t.Errorf("the key of the installation is %q", key)
		return
	}
	public, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), point)
	if err != nil {
		t.Error(err)
		return
	}
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return public, nil }, jwt.WithAudience(p.URL), jwt.WithExpirationRequired()); err != nil {
		t.Errorf("the signature is refused: %v", err)
	}
	if claims["sub"] != "mailto:operator@acme.internal" {
		t.Errorf("the contact is %v, want that of the operator", claims["sub"])
	}
}

// decrypt reads a message as RFC 8291 describes.
func (p *pushService) decrypt(t *testing.T, body []byte) string {
	if len(body) < 86 {
		t.Errorf("a message of %d bytes", len(body))
		return ""
	}
	salt, sender, sealed := body[:16], body[21:86], body[86:]
	from, err := ecdh.P256().NewPublicKey(sender)
	if err != nil {
		t.Error(err)
		return ""
	}
	shared, err := p.browser.ECDH(from)
	if err != nil {
		t.Error(err)
		return ""
	}
	derive := func(secret, salt []byte, info string, size int) []byte {
		key, err := hkdf.Key(sha256.New, secret, salt, info, size)
		if err != nil {
			t.Error(err)
		}
		return key
	}
	material := derive(shared, p.secret, "WebPush: info\x00"+string(p.browser.PublicKey().Bytes())+string(sender), 32)
	block, err := aes.NewCipher(derive(material, salt, "Content-Encoding: aes128gcm\x00", 16))
	if err != nil {
		t.Error(err)
		return ""
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Error(err)
		return ""
	}
	plain, err := aead.Open(nil, derive(material, salt, "Content-Encoding: nonce\x00", 12), sealed, nil)
	if err != nil {
		t.Errorf("decrypt: %v", err)
		return ""
	}
	return strings.TrimSuffix(strings.TrimRight(string(plain), "\x00"), "\x02")
}

func (p *pushService) answer(status int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status = status
}

// take returns what came since the last call.
func (p *pushService) take() []pushed {
	p.mu.Lock()
	defer p.mu.Unlock()
	came := p.received
	p.received = nil
	return came
}

// subscription is what the browser sends for an endpoint at p.
func (p *pushService) subscription(path string) string {
	encode := base64.RawURLEncoding.EncodeToString
	return `{"endpoint":"` + p.URL + path + `","keys":{"p256dh":"` + encode(p.browser.PublicKey().Bytes()) + `","auth":"` + encode(p.secret) + `"}}`
}

func testBrowserPush(t *testing.T) {
	service := startPushService(t)
	settings := append([]string{"MAIL_MODE=local", "SMTP_ADDR=", "NOTIFICATION_INTERVAL=1s", "VAPID_PRIVATE_KEY=" + vapidKey, "VAPID_SUBJECT=mailto:operator@acme.internal",
		"WEB_APP_URL=https://work.acme.internal", service.trust(t)}, generousLimits...)
	t.Run("a private address", func(t *testing.T) {
		addr, _, _ := startServer(t, settings...)
		a := newRoleAdmin(t, addr)
		s := a.newWorkplace(t, "secluded", "SEC")
		ada, token := s.member(t, "secluded-ada", s.roles(t)["Member"])
		s.settings(t, token, `{"events":[`+chosen("mentions", "true", "off", "immediate")+`]}`)
		apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/ada"), token, 204, "")
		s.said(t, s.owner, s.newItem(t, s.list.ID, "Ship", "").ID, "", "[@Ada](mention:"+ada+")")
		s.settle(t)
		if e, _ := a.state.OutboxEvent(t, a.state.LatestEventOf(t, "notification.push")); e.State != "failed" || e.LastError != "undeliverable" {
			t.Errorf("the event is %s with %q, want it refused", e.State, e.LastError)
		}
		if came := service.take(); len(came) > 0 {
			t.Errorf("the push service got %q, want no connection", came)
		}
		s.requireArrived(t, token, "mention SEC-1")
	})
	// Before the next server starts, whose worker does not know the time zones of this one.
	t.Run("quiet hours during a clock change", func(t *testing.T) { testQuietClockChange(t, service, settings) })
	addr, _, _ := startServer(t, append(settings, "PUSH_ALLOWED_NETWORKS=127.0.0.0/8")...)
	a := newRoleAdmin(t, addr)
	t.Run("installation policy", func(t *testing.T) {
		s, item, ada, token := pushTo(t, a, service, "push-policy", "POL")
		const defaults = `{"emailNotifications":true,"pushNotifications":true,"trashDays":30,"versionDays":90}`
		defer apiHTTP(t, a.base, "PUT", "settings/general", defaults, a.token, 200, "")
		apiHTTP(t, a.base, "PUT", "settings/general", `{"emailNotifications":true,"pushNotifications":false,"trashDays":30,"versionDays":90}`, a.token, 200, "")
		apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/blocked"), token, 409, "PUSH_UNAVAILABLE")
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		s.settle(t)
		s.requireArrived(t, token, "mention POL-1")
		if len(service.take()) != 0 {
			t.Error("push service received a notification while disabled")
		}
	})
	t.Run("messages", func(t *testing.T) { testPushMessages(t, a, service) })
	t.Run("subscriptions", func(t *testing.T) { testPushSubscriptions(t, a, service) })
	t.Run("quiet hours", func(t *testing.T) { testQuietHours(t, a, service) })
	t.Run("a revocation before the message leaves", func(t *testing.T) { testRevokedPush(t, a, service) })
	t.Run("the rule of a hidden place", func(t *testing.T) { testPushedRule(t, a, service) })
}

// pushTo prepares somebody who gets mentions by push in a new workplace.
func pushTo(t *testing.T, a identityAdmin, service *pushService, slug, identifier string) (s workplace, item workItem, id, token string) {
	t.Helper()
	s = a.newWorkplace(t, slug, identifier)
	id, token = s.member(t, slug+"-ada")
	s.assign(t, s.project.ID, id, s.roles(t)["Member"])
	s.settings(t, token, `{"events":[`+chosen("mentions", "true", "off", "immediate")+`]}`)
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/"+slug), token, 204, "")
	return s, s.newItem(t, s.list.ID, "Secret plan", ""), id, token
}

func testPushMessages(t *testing.T, a identityAdmin, service *pushService) {
	s, item, ada, token := pushTo(t, a, service, "pushing", "PUSH")
	b, _ := apiHTTP(t, s.base, "GET", s.path("notification-settings"), "", token, 200, "")
	channels := decoded[struct {
		Channels struct {
			Email, Push   bool
			PushPublicKey string
		}
	}](t, b).Channels
	secret, err := hex.DecodeString(vapidKey)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdh.P256().NewPrivateKey(secret)
	if err != nil {
		t.Fatal(err)
	}
	if want := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()); !channels.Push || channels.Email || channels.PushPublicKey != want {
		t.Errorf("the channels are %+v, want push with the key %s", channels, want)
	}

	c := s.said(t, s.owner, item.ID, "", "private words [@Ada](mention:"+ada+")")
	s.said(t, s.owner, item.ID, "", "no mention")
	s.settle(t)
	stored := s.inbox(t, token, "?view=mentions").Items[0].Notifications[0]
	came := service.take()
	if len(came) != 1 {
		t.Fatalf("the browser got %q, want one message", came)
	}
	want := `{"title":"PUSH-1","body":"pushing mentioned you","language":"en","url":"https://work.acme.internal/pushing/work-items/PUSH-1?comment=` + c.ID + `","tag":"` + stored.ID + `"}`
	if came[0].Path != "/pushing" || came[0].Topic != strings.ReplaceAll(stored.ID, "-", "") || came[0].TTL != "86400" || !sameJSON(t, []byte(came[0].Content), want) {
		t.Errorf("the message is %+v, want %s", came[0], want)
	}

	// A failure of the push service repeats the message, which keeps its topic and tag.
	apiHTTP(t, s.base, "PATCH", "auth/me/preferences", `{"language":"id"}`, token, 200, "")
	service.answer(http.StatusServiceUnavailable)
	s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
	var first []pushed
	support.Poll(t, 30*time.Second, "the first attempt", func() bool { first = append(first, service.take()...); return len(first) > 0 })
	service.answer(http.StatusCreated)
	event := a.state.LatestEventOf(t, "notification.push")
	support.Poll(t, 30*time.Second, "the end of the first attempt", func() bool { e, _ := a.state.OutboxEvent(t, event); return e.State == "pending" })
	a.state.MakeOutboxDue(t, event)
	support.Poll(t, 30*time.Second, "the second attempt", func() bool { e, _ := a.state.OutboxEvent(t, event); return e.State == "delivered" })
	if again := service.take(); len(first) != 1 || len(again) != 1 || again[0] != first[0] || !strings.Contains(again[0].Content, `"body":"pushing menyebut Anda"`) {
		t.Errorf("the attempts sent %q and %q, want the same message in Indonesian", first, again)
	}

	// What was read in the meantime does not leave any more.
	a.state.DelayEvents(t, "notification.push")
	s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
	s.settle(t)
	event = a.state.LatestEventOf(t, "notification.push")
	apiHTTP(t, s.base, "POST", s.path("inbox/read-all"), `{"until":"2999-01-01T00:00:00Z"}`, token, 200, "")
	s.requirePushExpired(t, service, event)
}

// requirePushExpired lets the delayed event run and requires that nothing leaves.
func (s team) requirePushExpired(t *testing.T, service *pushService, event string) {
	t.Helper()
	s.state.MakeOutboxDue(t, event)
	s.settle(t)
	if e, _ := s.state.OutboxEvent(t, event); e.State != "expired" {
		t.Errorf("the event is %s with %q, want it expired", e.State, e.LastError)
	}
	if came := service.take(); len(came) > 0 {
		t.Errorf("the browser got %q, want nothing", came)
	}
}

func testPushSubscriptions(t *testing.T, a identityAdmin, service *pushService) {
	s, item, ada, token := pushTo(t, a, service, "browsing", "BRO")
	mention := func() {
		t.Helper()
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		s.settle(t)
	}
	requireBrowsers := func(when string, want int) {
		t.Helper()
		if got := a.state.PushSubscriptions(t, ada); got != want {
			t.Errorf("%s there are %d subscriptions, want %d", when, got, want)
		}
	}
	second := a.signIn(t, "browsing-ada").AccessToken
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/second"), second, 204, "")
	mention()
	if came := service.take(); len(came) != 2 || came[0].Path == came[1].Path {
		t.Errorf("the browsers got %q, want one message each", came)
	}
	// The browser of the second session gets another endpoint, and the sign-out ends it.
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/renewed"), second, 204, "")
	requireBrowsers("after a renewal", 2)
	apiHTTP(t, s.base, "POST", "auth/logout", "", second, 204, "")
	requireBrowsers("after a sign-out", 1)
	mention()
	if came := service.take(); len(came) != 1 || came[0].Path != "/browsing" {
		t.Errorf("the browsers got %q, want one message for the first", came)
	}
	// The browser is gone. A redirect leads nowhere.
	service.answer(http.StatusTemporaryRedirect)
	mention()
	if came := service.take(); len(came) != 1 {
		t.Errorf("the browsers got %q, want one request", came)
	}
	requireBrowsers("after a redirect", 1)
	service.answer(http.StatusGone)
	mention()
	service.answer(http.StatusCreated)
	if came := service.take(); len(came) != 1 {
		t.Errorf("the browsers got %q, want one request", came)
	}
	requireBrowsers("after the end of the endpoint", 0)

	// Somebody else signs in on the same browser.
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/shared"), token, 204, "")
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/shared"), s.owner, 204, "")
	requireBrowsers("after another sign-in", 0)
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/again"), token, 204, "")
	apiHTTP(t, s.base, "DELETE", "auth/push-subscription", "", token, 204, "")
	apiHTTP(t, s.base, "DELETE", "auth/push-subscription", "", token, 204, "")
	requireBrowsers("after the end by the user", 0)

	valid := service.subscription("/x")
	for body, field := range map[string]string{
		strings.Replace(valid, "https:", "http:", 1):            "endpoint",
		strings.Replace(valid, "https://", "https://me:pw@", 1): "endpoint",
		strings.Replace(valid, `"p256dh":"B`, `"p256dh":"C`, 1): "keys",
		`{"endpoint":"https://push.example/x"}`:                 "keys",
	} {
		b, _ := apiHTTP(t, s.base, "PUT", "auth/push-subscription", body, token, 400, "VALIDATION_FAILED")
		requireFields(t, b, field)
	}
}

func testQuietHours(t *testing.T, a identityAdmin, service *pushService) {
	s, item, ada, token := pushTo(t, a, service, "resting", "REST")
	// The time zone in which it is about midnight, so the quiet hours pass it.
	now := time.Now().UTC()
	zone := "Etc/GMT"
	if h := now.Hour(); h >= 12 {
		zone += "-" + strconv.Itoa(24-h) // It is ahead of UTC, whatever the sign suggests.
	} else if h > 0 {
		zone += "+" + strconv.Itoa(h)
	}
	s.settings(t, token, `{"quietHours":{"hours":{"from":"22:00","until":"03:00"}},"timeZone":"`+zone+`"}`)
	s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
	s.settle(t)
	s.requireArrived(t, token, "mention REST-1")
	event := a.state.LatestEventOf(t, "notification.push")
	e, _ := a.state.OutboxEvent(t, event)
	if until := now.Truncate(time.Hour).Add(3 * time.Hour); e.State != "pending" || e.Attempts != 0 || !e.AvailableAt.Equal(until) {
		t.Errorf("the message is %s after %d attempts and leaves at %v, want it held until %v", e.State, e.Attempts, e.AvailableAt.UTC(), until)
	}
	if came := service.take(); len(came) > 0 {
		t.Errorf("the browser got %q in the quiet hours", came)
	}
	// Outside them it leaves, once.
	s.settings(t, token, `{"quietHours":{"hours":{"from":"12:00","until":"13:00"}}}`)
	a.state.MakeOutboxDue(t, event)
	support.Poll(t, 30*time.Second, "the held message", func() bool { e, _ := a.state.OutboxEvent(t, event); return e.State == "delivered" })
	if came := service.take(); len(came) != 1 {
		t.Errorf("the browser got %q, want the held message", came)
	}
}

// clockChange writes a time zone whose clock goes from the offset before to the offset after at a
// moment, in the format of RFC 8536. The offsets are seconds east of UTC.
func clockChange(t *testing.T, dir, name string, at time.Time, before, after int32) {
	t.Helper()
	data := append([]byte("TZif"), make([]byte, 16)...)
	// The counts of indicators for UT and standard time, leap seconds, transitions, types and
	// characters.
	for _, n := range []uint32{0, 0, 0, 1, 2, 8} {
		data = binary.BigEndian.AppendUint32(data, n)
	}
	data = binary.BigEndian.AppendUint32(data, uint32(at.Unix()))
	data = append(data, 1) // The type after the transition.
	data = append(binary.BigEndian.AppendUint32(data, uint32(before)), 0, 0)
	data = append(binary.BigEndian.AppendUint32(data, uint32(after)), 0, 4)
	data = append(data, "BEF\x00AFT\x00"...)
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// testQuietClockChange ends the quiet hours at a time that comes twice, and at one that the clock
// skips. In both cases a held message waits for a moment that is still to come.
func testQuietClockChange(t *testing.T, service *pushService, settings []string) {
	const hour = 3600
	zones := t.TempDir()
	now := time.Now().UTC().Truncate(time.Minute)
	repeated, skipped := now.Add(-10*time.Minute), now.Add(10*time.Minute)
	clockChange(t, zones, "Repeated", repeated, -4*hour, -5*hour)
	clockChange(t, zones, "Skipped", skipped, -5*hour, -4*hour)
	addr, _, _ := startServer(t, append(slices.Clone(settings), "PUSH_ALLOWED_NETWORKS=127.0.0.0/8", "ZONEINFO="+zones)...)
	a := newRoleAdmin(t, addr)
	s, item, ada, token := pushTo(t, a, service, "changing", "CLOCK")
	for _, tt := range []struct {
		zone string
		// until is half an hour after the change, in the second of the repeated hours or in the
		// skipped one.
		until time.Time
	}{{"Repeated", repeated.Add(30 * time.Minute)}, {"Skipped", skipped.Add(30 * time.Minute)}} {
		clock := func(at time.Time) string { return at.Add(-5 * time.Hour).Format("15:04") }
		s.settings(t, token, `{"quietHours":{"hours":{"from":"`+clock(tt.until.Add(-2*time.Hour))+`","until":"`+clock(tt.until)+`"}},"timeZone":"`+tt.zone+`"}`)
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		s.settle(t)
		e, _ := a.state.OutboxEvent(t, a.state.LatestEventOf(t, "notification.push"))
		if e.State != "pending" || e.Attempts != 0 || !e.AvailableAt.Equal(tt.until) {
			t.Errorf("%s: the message is %s after %d attempts and leaves at %v, want it held until %v", tt.zone, e.State, e.Attempts, e.AvailableAt.UTC(), tt.until)
		}
	}
	if came := service.take(); len(came) > 0 {
		t.Errorf("the browser got %q in the quiet hours", came)
	}
}

// testPushedRule has a rule mention ada, who cannot open its place once the message leaves.
func testPushedRule(t *testing.T, a identityAdmin, service *pushService) {
	s, _, ada, token := pushTo(t, a, service, "ruling", "RULE")
	member := s.roles(t)["Member"]
	open := s.itemsIn(t, "PUBLIC", s.flow)
	s.assign(t, open.project.ID, ada, member)
	s.newRule(t, "Layoffs", ofPlace("project", s.project.ID), `"enabled":true`, acting(onCreation, "", remarkingOn("[@Ada](mention:"+ada+")")), handingOff())
	a.state.DelayEvents(t, "notification.push")
	i := s.newItem(t, s.list.ID, "Plan", "")
	s.settle(t)
	event := a.state.LatestEventOf(t, "notification.push")
	s.moveOne(t, open.list.ID, i)
	send := func(want string) {
		t.Helper()
		a.state.MakeOutboxDue(t, event)
		support.Poll(t, 30*time.Second, "the message", func() bool { e, _ := a.state.OutboxEvent(t, event); return e.State == "delivered" })
		if came := service.take(); len(came) != 1 || !strings.Contains(came[0].Content, `"body":"`+want+`"`) {
			t.Errorf("the browser got %q, want %q", came, want)
		}
	}
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{member}, 200, "")
	send("An automation mentioned you")

	s.assign(t, s.project.ID, ada, member)
	apiHTTP(t, s.base, "PATCH", "auth/me/preferences", `{"language":"id"}`, token, 200, "")
	s.newItem(t, s.list.ID, "Plan", "")
	s.settle(t)
	event = a.state.LatestEventOf(t, "notification.push")
	send("Layoffs menyebut Anda")
	i = s.newItem(t, s.list.ID, "Plan", "")
	s.settle(t)
	event = a.state.LatestEventOf(t, "notification.push")
	s.moveOne(t, open.list.ID, i)
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{member}, 200, "")
	send("Sebuah otomatisasi menyebut Anda")
}

func testRevokedPush(t *testing.T, a identityAdmin, service *pushService) {
	s, item, ada, token := pushTo(t, a, service, "revoking", "REV")
	a.state.DelayEvents(t, "notification.push")
	mention := func() string {
		t.Helper()
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		s.settle(t)
		return a.state.LatestEventOf(t, "notification.push")
	}
	member := s.roles(t)["Member"]
	event := mention()
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{member}, 200, "")
	s.requirePushExpired(t, service, event)
	s.assign(t, s.project.ID, ada, member)

	event = mention()
	a.state.SetIdentityEnabled(t, ada, "staff", false)
	s.requirePushExpired(t, service, event)
	a.state.SetIdentityEnabled(t, ada, "staff", true)

	event = mention()
	s.settings(t, token, `{"events":[`+chosen("mentions", "true", "off", "off")+`]}`)
	s.requirePushExpired(t, service, event)
	s.settings(t, token, `{"events":[`+chosen("mentions", "true", "off", "immediate")+`]}`)

	event = mention()
	apiHTTP(t, s.base, "POST", "auth/logout", "", token, 204, "")
	s.requirePushExpired(t, service, event)
}
