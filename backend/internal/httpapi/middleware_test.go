package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// rawRequest sends body as-is to the router using the given method, path and headers.
func rawRequest(t *testing.T, r http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// The CSRF guard must let these through. Login with unknown credentials returns 401, which shows the request reached the handler.
func TestCrossSiteGuardAllowsSafeRequests(t *testing.T) {
	r := newTestRouter(t)
	jsonHeader := map[string]string{"Content-Type": "application/json"}
	loginBody := `{"email":"nobody@example.test","password":"correct-horse-battery"}`

	cases := []struct {
		name    string
		method  string
		path    string
		body    string
		headers map[string]string
		status  int
		code    string
	}{
		{"cross-site GET is not guarded", http.MethodGet, "/api/v1/auth/me", "", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusUnauthorized, "UNAUTHORIZED"},
		{"same-site POST with matching origin", http.MethodPost, "/api/v1/auth/login", loginBody, withHeaders(jsonHeader, "Origin", "http://example.com", "Sec-Fetch-Site", "same-origin"), http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{"POST without origin (curl)", http.MethodPost, "/api/v1/auth/login", loginBody, jsonHeader, http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{"empty POST body skips content-type check", http.MethodPost, "/api/v1/auth/login", "", nil, http.StatusBadRequest, "VALIDATION_ERROR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := rawRequest(t, r, tc.method, tc.path, tc.body, tc.headers)

			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Equal(t, tc.code, errorCode(t, rec))
		})
	}
}

func TestCrossSiteGuardRejectsUnsafeOrigins(t *testing.T) {
	r := newTestRouter(t)
	loginBody := `{"email":"nobody@example.test","password":"correct-horse-battery"}`

	cases := map[string]map[string]string{
		"opaque null origin": {"Origin": "null", "Content-Type": "application/json"},
		"unparseable origin": {"Origin": "://bad origin", "Content-Type": "application/json"},
		"different port":     {"Origin": "http://example.com:8443", "Content-Type": "application/json"},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			rec := rawRequest(t, r, http.MethodPost, "/api/v1/auth/login", loginBody, headers)

			assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
		})
	}
}

func TestDecodeJSONBodyRules(t *testing.T) {
	r := newTestRouter(t)
	valid := `{"email":"nobody@example.test","password":"correct-horse-battery"}`
	jsonHeader := map[string]string{"Content-Type": "application/json"}
	padded := valid + strings.Repeat(" ", 64<<10-len(valid))

	cases := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"single object", valid, http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{"trailing whitespace is allowed", valid + "\n  \t", http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{"body exactly 64 KiB", padded, http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{"body one byte over 64 KiB", padded + " ", http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE"},
		{"empty body", "", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"whitespace-only body", "   ", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"unknown field", `{"email":"a@example.test","password":"x","role":"admin"}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"trailing object", valid + `{}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"trailing garbage", valid + `x`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"truncated JSON", `{"email":"a@example.test"`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"top-level array", `[]`, http.StatusBadRequest, "VALIDATION_ERROR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := rawRequest(t, r, http.MethodPost, "/api/v1/auth/login", tc.body, jsonHeader)

			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Equal(t, tc.code, errorCode(t, rec))
		})
	}
}

// withHeaders returns a copy of base with the given key/value pairs added.
func withHeaders(base map[string]string, kv ...string) map[string]string {
	out := make(map[string]string, len(base)+len(kv)/2)
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}
