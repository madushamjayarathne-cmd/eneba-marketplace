package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
)

const (
	sessionCookieName = "eneba_session"
	userIDContextKey  = "userID"
)

type AuthHandler struct {
	svc           *service.AuthService
	logger        *slog.Logger
	secureCookies bool
}

// NewAuthHandler takes secureCookies from configuration. It is true in production, where the site is served over HTTPS.
func NewAuthHandler(svc *service.AuthService, logger *slog.Logger, secureCookies bool) *AuthHandler {
	return &AuthHandler{svc: svc, logger: logger, secureCookies: secureCookies}
}

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerRequest struct {
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type profileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// userDTO is the public view of an account. It never includes the password hash.
type userDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func toUserDTO(u service.User) userDTO {
	return userDTO{ID: u.ID, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName}
}

// Register mounts the public auth routes.
func (h *AuthHandler) Register(rg *gin.RouterGroup) {
	rg.POST("/auth/register", h.register)
	rg.POST("/auth/login", h.login)
	rg.POST("/auth/logout", h.logout)
}

// RegisterAuthed mounts routes that need a session. Mount them on a group that uses RequireAuth.
func (h *AuthHandler) RegisterAuthed(rg *gin.RouterGroup) {
	rg.GET("/auth/me", h.me)
	rg.PATCH("/auth/me", h.updateProfile)
}

func (h *AuthHandler) register(c *gin.Context) {
	var req registerRequest
	if !decodeJSON(c, &req) {
		return
	}
	user, err := h.svc.Register(c.Request.Context(), service.RegisterInput{
		FirstName:       req.FirstName,
		LastName:        req.LastName,
		Email:           req.Email,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	})
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": toUserDTO(user)})
}

func (h *AuthHandler) login(c *gin.Context) {
	var req credentialsRequest
	if !decodeJSON(c, &req) {
		return
	}
	token, user, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	h.setSessionCookie(c, token)
	c.JSON(http.StatusOK, gin.H{"user": toUserDTO(user)})
}

// logout always succeeds. Tokens are stateless, so this only clears the browser cookie.
func (h *AuthHandler) logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", h.secureCookies, true)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) me(c *gin.Context) {
	user, err := h.svc.CurrentUser(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": toUserDTO(user)})
}

// updateProfile changes names for the session's user. The user ID comes from the verified cookie, never from the body.
func (h *AuthHandler) updateProfile(c *gin.Context) {
	var req profileRequest
	if !decodeJSON(c, &req) {
		return
	}
	user, err := h.svc.UpdateProfile(c.Request.Context(), currentUserID(c), req.FirstName, req.LastName)
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": toUserDTO(user)})
}

// RequireAuth reads the session from the HttpOnly cookie only. It never accepts tokens from headers or query strings.
func (h *AuthHandler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(sessionCookieName)
		if err != nil {
			h.abortUnauthorized(c)
			return
		}
		userID, err := h.svc.Authenticate(token)
		if err != nil {
			h.abortUnauthorized(c)
			return
		}
		c.Set(userIDContextKey, userID)
		c.Next()
	}
}

func (h *AuthHandler) abortUnauthorized(c *gin.Context) {
	writeServiceError(c, h.logger, service.ErrUnauthorized)
	c.Abort()
}

func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, int(service.SessionTTL.Seconds()), "/", "", h.secureCookies, true)
}

// currentUserID is only valid after RequireAuth has run.
func currentUserID(c *gin.Context) string {
	return c.GetString(userIDContextKey)
}
