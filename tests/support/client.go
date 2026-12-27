package support

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// Client sends JSON to the API at Base, such as "http://127.0.0.1:8000", as
// the user Token belongs to.
type Client struct{ Base, Token string }

// SignIn returns a client for the session it opens with email and password.
func SignIn(t *testing.T, base, email, password string) Client {
	t.Helper()
	var login struct{ AccessToken string }
	Client{Base: base}.Call(t, "POST", "auth/login", map[string]string{"email": email, "password": password}, 200, &login)
	return Client{Base: base, Token: login.AccessToken}
}

// Call sends body, unless it is nil, to path below /api/v1/, requires the
// status want and decodes the answer into reply, unless that is nil.
func (c Client) Call(t *testing.T, method, path string, body any, want int, reply any) {
	t.Helper()
	var sent bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&sent).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), method, c.Base+"/api/v1/"+path, &sent)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != want {
		t.Fatalf("%s %s = %d %s, want %d", method, path, res.StatusCode, got, want)
	}
	if reply != nil {
		if err := json.Unmarshal(got, reply); err != nil {
			t.Fatalf("%s %s: %v in %s", method, path, err, got)
		}
	}
}
