// Package httpapi exposes the service layer over HTTP using Gin. Handlers hold no business rules and no SQL.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}

func writeError(c *gin.Context, status int, code, message string, details map[string]string) {
	if details == nil {
		details = map[string]string{}
	}
	c.JSON(status, errorEnvelope{Error: errorBody{Code: code, Message: message, Details: details}})
}

// writeServiceError maps domain errors to HTTP. Unknown errors are logged and never leaked to the client.
func writeServiceError(c *gin.Context, logger *slog.Logger, err error) {
	var verr *service.ValidationError
	switch {
	case errors.As(err, &verr):
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "One or more fields are invalid", verr.Fields)
	case errors.Is(err, service.ErrInvalidInput):
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case errors.Is(err, service.ErrNotFound):
		writeError(c, http.StatusNotFound, "NOT_FOUND", "Resource not found", nil)
	case errors.Is(err, service.ErrUnauthorized):
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in to continue", nil)
	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password", nil)
	case errors.Is(err, service.ErrEmailTaken):
		writeError(c, http.StatusConflict, "EMAIL_TAKEN", "An account with this email already exists", nil)
	case errors.Is(err, service.ErrInsufficientStock):
		writeError(c, http.StatusConflict, "INSUFFICIENT_STOCK", "Not enough keys available for one or more offers", nil)
	case errors.Is(err, service.ErrPaymentDeclined):
		writeError(c, http.StatusPaymentRequired, "PAYMENT_DECLINED", "Payment was declined", nil)
	case errors.Is(err, service.ErrIdempotencyConflict):
		writeError(c, http.StatusConflict, "IDEMPOTENCY_CONFLICT", "This Idempotency-Key was already used for a different request", nil)
	default:
		logger.ErrorContext(c.Request.Context(), "request failed", "path", c.FullPath(), "error", err)
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Something went wrong", nil)
	}
}

// writeBindError reports malformed query strings, such as page=abc.
func writeBindError(c *gin.Context) {
	writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Query parameters are malformed", nil)
}
