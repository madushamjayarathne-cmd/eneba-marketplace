package platform_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const jwtTestSecret = "jwt-test-secret-that-is-long-enough"

func TestJWTRoundTripReturnsSubject(t *testing.T) {
	issuer := platform.NewJWTIssuer(jwtTestSecret, time.Hour)
	token, err := issuer.Issue("user-123")
	require.NoError(t, err)

	subject, err := issuer.Verify(token)

	require.NoError(t, err)
	assert.Equal(t, "user-123", subject)
}

func TestJWTVerifyRejectsUnsafeTokens(t *testing.T) {
	issuer := platform.NewJWTIssuer(jwtTestSecret, time.Hour)
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))

	expired, err := platform.NewJWTIssuer(jwtTestSecret, -time.Minute).Issue("user-123")
	require.NoError(t, err)

	wrongSecret, err := platform.NewJWTIssuer("some-other-secret-of-sufficient-length", time.Hour).Issue("user-123")
	require.NoError(t, err)

	hs512, err := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.RegisteredClaims{Subject: "user-123", ExpiresAt: future}).
		SignedString([]byte(jwtTestSecret))
	require.NoError(t, err)

	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{Subject: "user-123", ExpiresAt: future}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	noExpiry, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "user-123"}).
		SignedString([]byte(jwtTestSecret))
	require.NoError(t, err)

	cases := map[string]string{
		"expired":       expired,
		"wrong secret":  wrongSecret,
		"HS512 variant": hs512,
		"alg none":      none,
		"no expiry":     noExpiry,
		"garbage":       "not.a.jwt",
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := issuer.Verify(token)

			assert.Error(t, err)
		})
	}
}
