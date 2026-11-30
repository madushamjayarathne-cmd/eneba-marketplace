package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// authedGet sends a GET with the session cookie attached.
func authedGet(t *testing.T, r http.Handler, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// loginAs logs in a fixture user and returns the session cookie.
func loginAs(t *testing.T, r http.Handler, u testutil.TestUser) *http.Cookie {
	t.Helper()
	rec := postJSON(t, r, "/api/v1/auth/login", map[string]string{"email": u.Email, "password": u.Password})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	cookie := sessionCookie(rec)
	require.NotNil(t, cookie)
	return cookie
}

// patchJSON sends a PATCH with an optional session cookie.
func patchJSON(t *testing.T, r http.Handler, path string, cookie *http.Cookie, body map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decode(t, rec)["error"].(map[string]any)["code"].(string)
}

func TestRegisterLoginMeLogoutFlow(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	email := f.UniqueEmail()

	reg := postJSON(t, r, "/api/v1/auth/register", validRegistration(email))
	require.Equal(t, http.StatusCreated, reg.Code, reg.Body.String())
	assert.NotContains(t, reg.Body.String(), "password")
	assert.NotContains(t, reg.Body.String(), "hash")
	assert.Equal(t, "Ada", decode(t, reg)["user"].(map[string]any)["first_name"])
	assert.Nil(t, sessionCookie(reg), "register should not log the user in")

	login := postJSON(t, r, "/api/v1/auth/login", map[string]string{"email": email, "password": "correct-horse-battery"})
	require.Equal(t, http.StatusOK, login.Code, login.Body.String())
	cookie := sessionCookie(login)
	require.NotNil(t, cookie)
	assert.True(t, cookie.HttpOnly, "session cookie must be HttpOnly")
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Equal(t, "/", cookie.Path)
	assert.Positive(t, cookie.MaxAge)

	me := authedGet(t, r, "/api/v1/auth/me", cookie)
	require.Equal(t, http.StatusOK, me.Code, me.Body.String())
	meUser := decode(t, me)["user"].(map[string]any)
	assert.Equal(t, email, meUser["email"])
	assert.Equal(t, "Ada", meUser["first_name"])
	assert.Equal(t, "Lovelace", meUser["last_name"])
	assert.NotContains(t, me.Body.String(), "password_hash")

	out := postJSON(t, r, "/api/v1/auth/logout", map[string]string{})
	assert.Equal(t, http.StatusNoContent, out.Code)
	cleared := sessionCookie(out)
	require.NotNil(t, cleared)
	assert.Less(t, cleared.MaxAge, 0, "logout must expire the cookie")
}

func TestRegisterRejectsInvalidAndDuplicateInput(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	existing := f.AddUser()

	invalid := postJSON(t, r, "/api/v1/auth/register", map[string]string{"email": "not-an-email", "password": "short"})
	assert.Equal(t, http.StatusBadRequest, invalid.Code)
	fields := decode(t, invalid)["error"].(map[string]any)["details"].(map[string]any)
	assert.Contains(t, fields, "email")
	assert.Contains(t, fields, "password")
	assert.Contains(t, fields, "first_name")
	assert.Contains(t, fields, "last_name")

	dup := postJSON(t, r, "/api/v1/auth/register", withNames(map[string]string{"email": existing.Email, "password": "correct-horse-battery", "confirm_password": "correct-horse-battery"}))
	assert.Equal(t, http.StatusConflict, dup.Code)
	assert.Equal(t, "EMAIL_TAKEN", errorCode(t, dup))
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	u := f.AddUser()

	wrongPassword := postJSON(t, r, "/api/v1/auth/login", map[string]string{"email": u.Email, "password": "wrong-password-xyz"})
	unknownEmail := postJSON(t, r, "/api/v1/auth/login", map[string]string{"email": f.UniqueEmail(), "password": "wrong-password-xyz"})

	for _, rec := range []*httptest.ResponseRecorder{wrongPassword, unknownEmail} {
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, "INVALID_CREDENTIALS", errorCode(t, rec))
		assert.Nil(t, sessionCookie(rec))
	}
}

func TestProtectedRoutesRejectMissingOrInvalidSessions(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	u := f.AddUser()

	expired, err := platform.NewJWTIssuer(testJWTSecret, -time.Minute).Issue(u.ID)
	require.NoError(t, err)
	foreign, err := platform.NewJWTIssuer("a-different-secret-that-is-32-chars", time.Hour).Issue(u.ID)
	require.NoError(t, err)

	cases := map[string]*http.Cookie{
		"no cookie":      nil,
		"garbage token":  {Name: "eneba_session", Value: "not-a-jwt"},
		"expired token":  {Name: "eneba_session", Value: expired},
		"foreign signer": {Name: "eneba_session", Value: foreign},
	}
	for name, cookie := range cases {
		t.Run(name, func(t *testing.T) {
			for _, path := range []string{"/api/v1/auth/me", "/api/v1/orders"} {
				rec := authedGet(t, r, path, cookie)
				assert.Equal(t, http.StatusUnauthorized, rec.Code, path)
				assert.Equal(t, "UNAUTHORIZED", errorCode(t, rec), path)
			}
		})
	}
}

func TestBearerHeaderIsNotAcceptedAsSession(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	cookie := loginAs(t, r, f.AddUser())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+cookie.Value)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestCrossSiteWritesAreRejected(t *testing.T) {
	r := newTestRouter(t)
	body := `{"email":"x@example.test","password":"correct-horse-battery"}`

	cases := []struct {
		name    string
		headers map[string]string
		body    string
		status  int
	}{
		{"sec-fetch-site cross-site", map[string]string{"Sec-Fetch-Site": "cross-site", "Content-Type": "application/json"}, body, http.StatusForbidden},
		{"origin host mismatch", map[string]string{"Origin": "https://evil.example", "Content-Type": "application/json"}, body, http.StatusForbidden},
		{"non-json body", map[string]string{"Content-Type": "text/plain"}, body, http.StatusUnsupportedMediaType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tc.body))
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			assert.Equal(t, tc.status, rec.Code)
		})
	}
}

// validRegistration returns a complete, valid registration body for the given email.
func validRegistration(email string) map[string]string {
	return withNames(map[string]string{
		"email":            email,
		"password":         "correct-horse-battery",
		"confirm_password": "correct-horse-battery",
	})
}

func withNames(body map[string]string) map[string]string {
	body["first_name"] = "Ada"
	body["last_name"] = "Lovelace"
	return body
}

func TestRegisterValidatesNamesAndPasswordConfirmation(t *testing.T) {
	r := newTestRouter(t)
	email := testutil.NewFixture(t).UniqueEmail()

	mismatch := postJSON(t, r, "/api/v1/auth/register", withNames(map[string]string{
		"email": email, "password": "correct-horse-battery", "confirm_password": "correct-horse-batterY",
	}))
	assert.Equal(t, http.StatusBadRequest, mismatch.Code)
	assert.Contains(t, decode(t, mismatch)["error"].(map[string]any)["details"], "confirm_password")

	badName := postJSON(t, r, "/api/v1/auth/register", map[string]string{
		"first_name": "<script>", "last_name": "   ", "email": email,
		"password": "correct-horse-battery", "confirm_password": "correct-horse-battery",
	})
	assert.Equal(t, http.StatusBadRequest, badName.Code)
	details := decode(t, badName)["error"].(map[string]any)["details"].(map[string]any)
	assert.Contains(t, details, "first_name")
	assert.Contains(t, details, "last_name")
}

func TestProfileUpdateRequiresSessionAndChangesOnlyNames(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	u := f.AddUser()
	cookie := loginAs(t, r, u)

	unauth := patchJSON(t, r, "/api/v1/auth/me", nil, map[string]string{"first_name": "Grace", "last_name": "Hopper"})
	assert.Equal(t, http.StatusUnauthorized, unauth.Code)

	spoofed := patchJSON(t, r, "/api/v1/auth/me", cookie, map[string]string{"first_name": "Grace", "last_name": "Hopper", "email": "other@example.test"})
	assert.Equal(t, http.StatusBadRequest, spoofed.Code, "unknown fields such as email must be rejected")

	ok := patchJSON(t, r, "/api/v1/auth/me", cookie, map[string]string{"first_name": " Grace ", "last_name": "Hopper"})
	require.Equal(t, http.StatusOK, ok.Code, ok.Body.String())
	updated := decode(t, ok)["user"].(map[string]any)
	assert.Equal(t, "Grace", updated["first_name"])
	assert.Equal(t, u.Email, updated["email"])

	me := authedGet(t, r, "/api/v1/auth/me", cookie)
	persisted := decode(t, me)["user"].(map[string]any)
	assert.Equal(t, "Grace", persisted["first_name"])
	assert.Equal(t, "Hopper", persisted["last_name"])
}

func TestLegacyAccountsWithoutNamesCanStillLogIn(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	u := f.AddUser()

	login := postJSON(t, r, "/api/v1/auth/login", map[string]string{"email": u.Email, "password": u.Password})
	require.Equal(t, http.StatusOK, login.Code, login.Body.String())
	assert.Equal(t, "", decode(t, login)["user"].(map[string]any)["first_name"])
}
