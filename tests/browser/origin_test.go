//go:build unix

package browser_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	tcexec "github.com/testcontainers/testcontainers-go/exec"

	"grindstone/tests/support"
)

const (
	// querySecret stands for a token in a query string, which no log may show.
	querySecret = "secret-in-the-query"
	// claimedIP is an address that a client pretends to have.
	claimedIP = "203.0.113.9"
	// shellMark is in the page that nginx serves for every page address.
	shellMark = `id="__nuxt"`
	// backgroundLimit bounds the wait for mail and for lines in a log.
	backgroundLimit = 30 * time.Second
)

// testOneOrigin covers the image as the entry point to the API.
func (a *app) testOneOrigin(t *testing.T) {
	apiPort := reservePort(t)
	web, s := a.startOneOrigin(t, apiPort)

	t.Run("answers 502 while the API is unreachable", func(t *testing.T) {
		apiPort.release(t)
		res, body := request(t, "GET", s.webURL+"/api/v1/auth/me?token="+querySecret, "")
		if res.StatusCode != http.StatusBadGateway || strings.Contains(body, shellMark) {
			t.Errorf("GET /api/v1/auth/me = %d, want 502 without the application\n%s", res.StatusCode, body)
		}
		support.Poll(t, backgroundLimit, `the web log to name the failed request`, func() bool {
			return strings.Contains(web.log(t), `502 "GET /api/v1/auth/me"`)
		})
	})

	apiLog := a.serveAPI(t, "one-origin-http", apiPort, append(oneOriginSettings(s), "TRUST_PROXY=true")...)

	t.Run("passes an unknown path on to the API", func(t *testing.T) {
		res, body := request(t, "GET", s.webURL+"/api/v1/no-such-operation?token="+querySecret, "")
		expectFailure(t, res, body, 404, "NOT_FOUND")
		support.Poll(t, backgroundLimit, "the API log to name the original path", func() bool {
			return strings.Contains(apiLog.String(), " path=/api/v1/no-such-operation status=404 ")
		})
	})

	t.Run("ignores the address that a client claims", func(t *testing.T) {
		login := signIn(t, s, "X-Forwarded-For", claimedIP, "X-Real-IP", claimedIP, "Forwarded", "for="+claimedIP)
		// Loopback is the tunnel to the API, so the address came from nginx.
		recorded := sessionIP(t, s, login)
		if ip, err := netip.ParseAddr(recorded); err != nil || ip.IsLoopback() || recorded == claimedIP {
			t.Errorf("session ip = %q, want the address that nginx saw", recorded)
		}
	})

	t.Run("refuses unrelated origins", func(t *testing.T) {
		refusesOrigin(t, s, "https://evil.example.test", "cross-site")
		refusesOrigin(t, s, "http://localhost:1", "same-site")
	})

	t.Run("passes live updates on", func(t *testing.T) {
		dial := func(origin string) (*websocket.Conn, *http.Response, error) {
			return websocket.DefaultDialer.DialContext(t.Context(), "ws"+strings.TrimPrefix(s.webURL, "http")+"/api/v1/live", http.Header{"Origin": {origin}})
		}
		socket, _, err := dial(s.webURL)
		if err != nil {
			t.Fatal(err)
		}
		defer socket.Close()
		if err := socket.WriteJSON(map[string]string{"type": "authenticate", "accessToken": signIn(t, s).accessToken}); err != nil {
			t.Fatal(err)
		}
		_ = socket.SetReadDeadline(time.Now().Add(backgroundLimit))
		_, message, err := socket.ReadMessage()
		if err != nil || string(message) != `{"type":"ready"}` {
			t.Errorf("answered %q and %v, want ready", message, err)
		}
		if _, res, err := dial("https://evil.example.test"); err == nil || res == nil || res.StatusCode != http.StatusForbidden {
			t.Errorf("another origin got %+v and %v, want 403", res, err)
		}
	})

	t.Run("has no echo endpoint", func(t *testing.T) {
		res, body := request(t, "GET", s.webURL+"/api/v1/echo", "", "Connection", "Upgrade", "Upgrade", "websocket",
			"Sec-WebSocket-Version", "13", "Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
		expectFailure(t, res, body, 404, "NOT_FOUND")

		// The page is searched for too, to show that the search finds files.
		_, out, err := web.container.Exec(t.Context(), []string{"sh", "-c",
			`find / \( -name 200.html -o -iname '*echoUpstream*' -o -name '*.spec.ts' \) 2>/dev/null
			grep -rl /api/v1/echo /usr/share/nginx/html /etc/nginx`}, tcexec.Multiplexed())
		if err != nil {
			t.Fatal(err)
		}
		found, err := io.ReadAll(out)
		if err != nil {
			t.Fatal(err)
		}
		if string(found) != "/usr/share/nginx/html/200.html\n" {
			t.Errorf("the image contains a fixture:\n%s", found)
		}
	})

	t.Run("keeps query values out of the logs", func(t *testing.T) {
		res, body := request(t, "GET", s.webURL+"/reset-password?token="+querySecret, "")
		if res.StatusCode != http.StatusOK || !strings.Contains(body, shellMark) {
			t.Errorf("a deep link = %d, want 200 with the application", res.StatusCode)
		}
		omits(t, "web log", web.log(t), querySecret)
		omits(t, "API log", apiLog.String(), querySecret)
	})
}

// testTrustedProxy puts this test in the place of a proxy in front of the image
// and lets the API accept two sign-ins per address.
func (a *app) testTrustedProxy(t *testing.T) {
	apiPort := reservePort(t)
	_, untrusting := a.startOneOrigin(t, apiPort)
	// A Redis of its own, because the other tests also count sign-ins.
	a.serveAPI(t, "trusted-proxy", apiPort, append(oneOriginSettings(untrusting),
		"TRUST_PROXY=true", "AUTH_THROTTLE_LOGIN=2/1m", "REDIS_ADDR="+a.startRedis(t))...)
	attempt := func(t *testing.T, s site, forwardedFor string, want int) {
		t.Helper()
		res, body := request(t, "POST", s.apiURL+"/api/v1/auth/login",
			`{"email":"`+adminEmail+`","password":"`+adminPassword+`"}`, "X-Forwarded-For", forwardedFor)
		if res.StatusCode != want {
			t.Fatalf("sign in from %q = %d %s, want %d", forwardedFor, res.StatusCode, body, want)
		}
	}

	peer := sessionIP(t, untrusting, signIn(t, untrusting, "X-Forwarded-For", claimedIP))
	t.Run("a peer that is not trusted cannot choose its address", func(t *testing.T) {
		attempt(t, untrusting, "198.51.100.1", 200)
		attempt(t, untrusting, "198.51.100.2", 429)
	})

	web := a.startWebImage(t, apiPort, "", peer)
	origin := "http://localhost:" + web.port
	trusting := site{webURL: origin, apiURL: origin}
	t.Run("clients behind a trusted proxy have a throttle each", func(t *testing.T) {
		attempt(t, trusting, "203.0.113.1", 200)
		attempt(t, trusting, "203.0.113.1", 200)
		attempt(t, trusting, "203.0.113.1", 429)
		attempt(t, trusting, "203.0.113.2", 200)
	})
	t.Run("a client behind a trusted proxy cannot choose its address", func(t *testing.T) {
		// The proxy appends the address it sees to what the client sent.
		attempt(t, trusting, "198.51.100.3, 203.0.113.1", 429)
	})
}

// testSplitHosts covers the application and the API on hosts of the same site.
func (a *app) testSplitHosts(t *testing.T) {
	apiPort := reservePort(t)
	web, s := a.startSplitHosts(t, apiPort)
	apiLog := a.serveAPI(t, "split-hosts-http", apiPort, splitHostSettings(s)...)

	t.Run("refuses unrelated origins", func(t *testing.T) {
		refusesOrigin(t, s, "https://evil.example.test", "cross-site")
		refusesOrigin(t, s, "http://other.grindstone.localhost:"+web.port, "same-site")
	})

	t.Run("mails links to the application", func(t *testing.T) {
		res, body := request(t, "POST", s.apiURL+"/api/v1/auth/password/forgot", `{"email":"`+adminEmail+`"}`)
		if res.StatusCode != http.StatusAccepted {
			t.Fatalf("forgot password = %d %s, want 202", res.StatusCode, body)
		}
		var link string
		support.Poll(t, backgroundLimit, "the mail with the link", func() bool {
			link = regexp.MustCompile(`http\S+`).FindString(a.newestMail(t, adminEmail))
			return link != ""
		})
		token, found := strings.CutPrefix(link, "http://app.grindstone.localhost:"+web.port+"/reset-password?token=")
		if !found || token == "" {
			t.Fatalf("mailed link = %q, want one to the application", link)
		}

		res, _ = request(t, "GET", link, "")
		if res.StatusCode != http.StatusOK {
			t.Errorf("the mailed link = %d, want 200", res.StatusCode)
		}
		res, body = request(t, "GET", s.apiURL+"/api/v1/no-such-operation?token="+token, "")
		expectFailure(t, res, body, 404, "NOT_FOUND")
		support.Poll(t, backgroundLimit, "the API log to name the request", func() bool {
			return strings.Contains(apiLog.String(), " path=/api/v1/no-such-operation status=404 ")
		})
		omits(t, "web log", web.log(t), token)
		omits(t, "API log", apiLog.String(), token)
	})
}

// newestMail returns the text of the newest mail to address, or nothing.
func (a *app) newestMail(t *testing.T, address string) string {
	t.Helper()
	_, body := request(t, "GET", a.mailpitURL+"/api/v1/search?query="+url.QueryEscape(`to:"`+address+`"`), "")
	var found struct{ Messages []struct{ ID string } }
	if err := json.Unmarshal([]byte(body), &found); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	if len(found.Messages) == 0 {
		return ""
	}
	_, body = request(t, "GET", a.mailpitURL+"/api/v1/message/"+found.Messages[0].ID, "")
	var message struct{ Text string }
	if err := json.Unmarshal([]byte(body), &message); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return message.Text
}

// refusesOrigin expects that pages of origin can neither use the session of a
// signed-in visitor nor read an answer, and that their attempt leaves the
// session intact. relation is what the browser says about origin.
func refusesOrigin(t *testing.T, s site, origin, relation string) {
	t.Helper()
	login := signIn(t, s)
	refresh, fromOrigin := s.apiURL+"/api/v1/auth/refresh", []string{"Origin", origin, "Sec-Fetch-Site", relation}

	res, body := request(t, "POST", refresh, "{}", append(fromOrigin, "Cookie", login.cookie)...)
	expectFailure(t, res, body, 403, "AUTH_FORBIDDEN")
	if len(res.Cookies()) != 0 {
		t.Errorf("%s got a new cookie", origin)
	}
	readable := func(res *http.Response) {
		t.Helper()
		for _, name := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Credentials"} {
			if value := res.Header.Get(name); value != "" {
				t.Errorf("%s got %s: %s", origin, name, value)
			}
		}
	}
	readable(res)
	res, _ = request(t, "GET", s.apiURL+"/api/v1/auth/me", "", append(fromOrigin, "Authorization", "Bearer "+login.accessToken)...)
	readable(res)
	res, _ = request(t, "OPTIONS", refresh, "", append(fromOrigin, "Access-Control-Request-Method", "POST")...)
	readable(res)

	res, body = request(t, "POST", refresh, "{}", "Origin", s.webURL, "Cookie", login.cookie)
	if res.StatusCode != http.StatusOK {
		t.Errorf("refresh by the application after %s = %d %s, want 200", origin, res.StatusCode, body)
	}
}

// login is a session of the administrator.
type login struct {
	accessToken string
	cookie      string // the refresh cookie, as a Cookie header
}

func signIn(t *testing.T, s site, headers ...string) login {
	t.Helper()
	res, body := request(t, "POST", s.apiURL+"/api/v1/auth/login",
		`{"email":"`+adminEmail+`","password":"`+adminPassword+`"}`, headers...)
	var reply struct{ AccessToken string }
	if err := json.Unmarshal([]byte(body), &reply); err != nil || res.StatusCode != http.StatusOK || len(res.Cookies()) != 1 {
		t.Fatalf("sign in = %d %s, want 200 and one cookie", res.StatusCode, body)
	}
	cookie := res.Cookies()[0]
	return login{accessToken: reply.AccessToken, cookie: cookie.Name + "=" + cookie.Value}
}

// sessionIP returns the client address that the API recorded for login.
func sessionIP(t *testing.T, s site, login login) string {
	t.Helper()
	_, body := request(t, "GET", s.apiURL+"/api/v1/auth/sessions", "", "Authorization", "Bearer "+login.accessToken)
	var sessions []struct {
		IP      string
		Current bool
	}
	if err := json.Unmarshal([]byte(body), &sessions); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	for _, session := range sessions {
		if session.Current {
			return session.IP
		}
	}
	t.Fatalf("no current session in %s", body)
	return ""
}

// client finds every name below localhost on this machine, as browsers do.
// Not every resolver knows them.
var client = &http.Client{Transport: &http.Transport{
	DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if strings.HasSuffix(host, ".localhost") {
			host = "localhost"
		}
		var dialer net.Dialer
		return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
	},
}}

// request sends a request with a JSON body and headers given as name and value
// in turn, and returns the reply with its body.
func request(t *testing.T, method, url, body string, headers ...string) (*http.Response, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), startLimit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	reply, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(reply)
}

// expectFailure expects the JSON error of the API.
func expectFailure(t *testing.T, res *http.Response, body string, status int, code string) {
	t.Helper()
	var failure struct {
		StatusCode int
		ErrorCode  string
	}
	if err := json.Unmarshal([]byte(body), &failure); err != nil {
		t.Fatalf("%s %s = %d, want a JSON error: %v\n%s", res.Request.Method, res.Request.URL.Path, res.StatusCode, err, body)
	}
	if res.StatusCode != status || failure.StatusCode != status || failure.ErrorCode != code {
		t.Fatalf("%s %s = %d %s, want %d %s", res.Request.Method, res.Request.URL.Path, res.StatusCode, body, status, code)
	}
}

// omits expects that a log lacks secret.
func omits(t *testing.T, name, log, secret string) {
	t.Helper()
	for line := range strings.Lines(log) {
		if strings.Contains(line, secret) {
			t.Errorf("the %s shows a query value: %s", name, line)
		}
	}
}
