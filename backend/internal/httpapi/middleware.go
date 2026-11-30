package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

const maxJSONBodyBytes = 64 << 10

// rejectCrossSiteWrites is the CSRF defence for cookie auth. It rejects unsafe requests that browsers mark as cross-site or whose Origin host differs from the request host. It also requires JSON bodies, which cross-site HTML forms cannot send. Requests without an Origin, such as curl, are allowed.
func rejectCrossSiteWrites() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isUnsafeMethod(c.Request.Method) {
			c.Next()
			return
		}
		if c.Request.Header.Get("Sec-Fetch-Site") == "cross-site" {
			writeError(c, http.StatusForbidden, "FORBIDDEN", "Cross-site requests are not allowed", nil)
			c.Abort()
			return
		}
		if origin := c.Request.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Host != c.Request.Host {
				writeError(c, http.StatusForbidden, "FORBIDDEN", "Cross-origin requests are not allowed", nil)
				c.Abort()
				return
			}
		}
		if c.Request.ContentLength != 0 && c.ContentType() != "application/json" {
			writeError(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// decodeJSON rejects unknown fields, trailing data and oversized bodies. It writes the error response and returns false on failure.
func decodeJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request body is too large", nil)
			return false
		}
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Request body is malformed or contains unknown fields", nil)
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request body is too large", nil)
			return false
		}
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Request body must contain a single JSON object", nil)
		return false
	}
	return true
}
