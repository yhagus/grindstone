// Package webhook posts signed event envelopes to public HTTPS endpoints.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"

	"grindstone/internal/biz"
	"grindstone/internal/egress"
)

var fixture string
var errBlocked = errors.New("webhook destination denied")

// Send never returns a URL, receiver text or transport error to callers.
func Send(ctx context.Context, address string, key, body []byte) biz.WebhookResult {
	refused := biz.WebhookResult{Outcome: "blocked"}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return refused
	}
	local := fixture != "" && fixture == req.URL.Scheme+"://"+req.URL.Host
	if !local && (req.URL.Scheme != "https" || req.URL.Port() != "" && req.URL.Port() != "443") {
		return refused
	}
	dialer := net.Dialer{ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
		if !local && !egress.Allowed(address, nil) {
			return errBlocked
		}
		return nil
	}}
	client := http.Client{
		Timeout:       5 * time.Second,
		Transport:     &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, MaxResponseHeaderBytes: 32768},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Grindstone-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, errBlocked) {
			return refused
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return biz.WebhookResult{Outcome: "timeout", Retry: true}
		}
		return biz.WebhookResult{Outcome: "unreachable", Retry: true}
	}
	defer resp.Body.Close()
	code := resp.StatusCode
	if code >= 200 && code < 300 {
		return biz.WebhookResult{Outcome: "delivered", StatusCode: code}
	}
	return biz.WebhookResult{Outcome: "rejected", StatusCode: code, Retry: code >= 500 || code == 408 || code == 429}
}
