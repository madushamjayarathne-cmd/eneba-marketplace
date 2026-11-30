package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	// SessionTTL is how long a login stays valid. Tokens cannot be revoked, so logout only clears the cookie.
	SessionTTL = 24 * time.Hour

	// BcryptCost is the work factor for password hashes.
	BcryptCost = 12

	minPasswordChars = 8
	maxPasswordBytes = 72 // bcrypt ignores bytes past 72, so longer input is rejected rather than truncated
	maxEmailLen      = 254
	maxNameChars     = 50
)

// timingEqualizerPassword is hashed once so that logins for unknown emails spend the same bcrypt time as real ones.
const timingEqualizerPassword = "timing-equalizer-never-a-real-password"

var timingEqualizerHash = sync.OnceValues(func() ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(timingEqualizerPassword), BcryptCost)
})

// User is an account. PasswordHash stays inside the service and store layers.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
}

// RegisterInput is the validated-on-arrival account form. ConfirmPassword is checked here and never stored.
type RegisterInput struct {
	FirstName       string
	LastName        string
	Email           string
	Password        string
	ConfirmPassword string
}

type UserRepository interface {
	// Create returns ErrEmailTaken when the email is already registered.
	Create(ctx context.Context, firstName, lastName, email, passwordHash string) (User, error)
	// FindByEmail and FindByID return ErrNotFound when no user matches.
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id string) (User, error)
	// UpdateName changes first and last name only.
	UpdateName(ctx context.Context, id, firstName, lastName string) (User, error)
}

// TokenIssuer signs and verifies session tokens. The JWT implementation lives in the platform package.
type TokenIssuer interface {
	Issue(userID string) (string, error)
	Verify(token string) (userID string, err error)
}

type AuthService struct {
	users  UserRepository
	tokens TokenIssuer
}

func NewAuthService(users UserRepository, tokens TokenIssuer) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (User, error) {
	verr := newValidationError()
	firstName, ok := normalizeName(in.FirstName)
	if !ok {
		verr.Fields["first_name"] = nameRuleMessage
	}
	lastName, ok := normalizeName(in.LastName)
	if !ok {
		verr.Fields["last_name"] = nameRuleMessage
	}
	email, ok := normalizeEmail(in.Email)
	if !ok {
		verr.Fields["email"] = "must be a valid email address"
	}
	if utf8.RuneCountInString(in.Password) < minPasswordChars || len(in.Password) > maxPasswordBytes {
		verr.Fields["password"] = "must be at least 8 characters and at most 72 bytes"
	} else if in.Password != in.ConfirmPassword {
		verr.Fields["confirm_password"] = "must match the password"
	}
	if len(verr.Fields) > 0 {
		return User{}, verr
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), BcryptCost)
	if err != nil {
		return User{}, err
	}
	return s.users.Create(ctx, firstName, lastName, email, string(hash))
}

// UpdateProfile changes the signed-in user's names. The caller passes the ID from the verified session only.
func (s *AuthService) UpdateProfile(ctx context.Context, userID, rawFirstName, rawLastName string) (User, error) {
	verr := newValidationError()
	firstName, ok := normalizeName(rawFirstName)
	if !ok {
		verr.Fields["first_name"] = nameRuleMessage
	}
	lastName, ok := normalizeName(rawLastName)
	if !ok {
		verr.Fields["last_name"] = nameRuleMessage
	}
	if len(verr.Fields) > 0 {
		return User{}, verr
	}

	user, err := s.users.UpdateName(ctx, userID, firstName, lastName)
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrUnauthorized
	}
	return user, err
}

// Login returns a signed session token. Unknown emails and wrong passwords return the same ErrInvalidCredentials.
func (s *AuthService) Login(ctx context.Context, rawEmail, password string) (string, User, error) {
	verr := newValidationError()
	if strings.TrimSpace(rawEmail) == "" {
		verr.Fields["email"] = "is required"
	}
	if password == "" {
		verr.Fields["password"] = "is required"
	}
	if len(verr.Fields) > 0 {
		return "", User{}, verr
	}

	user, err := s.users.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(rawEmail)))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return "", User{}, err
	}
	found := err == nil

	hash := []byte(user.PasswordHash)
	if !found {
		if hash, err = timingEqualizerHash(); err != nil {
			return "", User{}, err
		}
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil || !found {
		return "", User{}, ErrInvalidCredentials
	}

	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return "", User{}, err
	}
	return token, user, nil
}

// Authenticate maps a session token to a user ID. Any failure is ErrUnauthorized.
func (s *AuthService) Authenticate(token string) (string, error) {
	userID, err := s.tokens.Verify(token)
	if err != nil {
		return "", ErrUnauthorized
	}
	return userID, nil
}

// CurrentUser loads the account behind a verified token. A deleted account is treated as unauthorized.
func (s *AuthService) CurrentUser(ctx context.Context, userID string) (User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrUnauthorized
	}
	return user, err
}

const nameRuleMessage = "must be 1 to 50 characters using letters, spaces, hyphens, apostrophes or periods"

// normalizeName trims the name and enforces a conservative character set. Digits and markup characters are rejected.
func normalizeName(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n == 0 || n > maxNameChars {
		return name, false
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case r == ' ', r == '-', r == '\'', r == '.':
		default:
			return name, false
		}
	}
	return name, hasLetter
}

func normalizeEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if len(email) > maxEmailLen {
		return email, false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return email, false
	}
	return email, true
}
