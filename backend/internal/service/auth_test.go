package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// fakeUsers is an in-memory UserRepository that enforces unique emails like the real store does.
type fakeUsers struct {
	byEmail map[string]User
	byID    map[string]User
	nextID  int
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byEmail: map[string]User{}, byID: map[string]User{}}
}

func (f *fakeUsers) Create(_ context.Context, firstName, lastName, email, passwordHash string) (User, error) {
	if _, ok := f.byEmail[email]; ok {
		return User{}, ErrEmailTaken
	}
	f.nextID++
	u := User{ID: string(rune('a' + f.nextID)), Email: email, PasswordHash: passwordHash, FirstName: firstName, LastName: lastName}
	f.byEmail[email] = u
	f.byID[u.ID] = u
	return u, nil
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) FindByID(_ context.Context, id string) (User, error) {
	u, ok := f.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) UpdateName(_ context.Context, id, firstName, lastName string) (User, error) {
	u, ok := f.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	u.FirstName, u.LastName = firstName, lastName
	f.byID[id] = u
	f.byEmail[u.Email] = u
	return u, nil
}

// fakeTokens issues the user ID as the token and rejects anything else.
type fakeTokens struct{}

func (fakeTokens) Issue(userID string) (string, error) { return "token-" + userID, nil }

func (fakeTokens) Verify(token string) (string, error) {
	id, ok := strings.CutPrefix(token, "token-")
	if !ok {
		return "", errors.New("bad token")
	}
	return id, nil
}

func validRegister() RegisterInput {
	return RegisterInput{
		FirstName:       "Ada",
		LastName:        "Byron",
		Email:           "ada@example.com",
		Password:        "correct-horse",
		ConfirmPassword: "correct-horse",
	}
}

func TestRegisterValidation(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*RegisterInput)
		wantFields []string
	}{
		{name: "valid input", mutate: func(*RegisterInput) {}},
		{name: "blank first name", mutate: func(in *RegisterInput) { in.FirstName = "   " }, wantFields: []string{"first_name"}},
		{name: "first name with digits", mutate: func(in *RegisterInput) { in.FirstName = "Ada2" }, wantFields: []string{"first_name"}},
		{name: "first name with markup", mutate: func(in *RegisterInput) { in.FirstName = "<b>Ada</b>" }, wantFields: []string{"first_name"}},
		{name: "name only punctuation", mutate: func(in *RegisterInput) { in.LastName = "-.'" }, wantFields: []string{"last_name"}},
		{name: "name at 50 characters is allowed", mutate: func(in *RegisterInput) { in.LastName = strings.Repeat("a", 50) }},
		{name: "name at 51 characters is rejected", mutate: func(in *RegisterInput) { in.LastName = strings.Repeat("a", 51) }, wantFields: []string{"last_name"}},
		{name: "hyphen and apostrophe are allowed", mutate: func(in *RegisterInput) { in.LastName = "O'Neil-Smith" }},
		{name: "invalid email", mutate: func(in *RegisterInput) { in.Email = "not-an-email" }, wantFields: []string{"email"}},
		{name: "email with display name is rejected", mutate: func(in *RegisterInput) { in.Email = "Ada <ada@example.com>" }, wantFields: []string{"email"}},
		{name: "password of 7 characters", mutate: func(in *RegisterInput) { in.Password, in.ConfirmPassword = "1234567", "1234567" }, wantFields: []string{"password"}},
		{name: "password of 8 characters", mutate: func(in *RegisterInput) { in.Password, in.ConfirmPassword = "12345678", "12345678" }},
		{name: "password over 72 bytes", mutate: func(in *RegisterInput) {
			in.Password, in.ConfirmPassword = strings.Repeat("x", 73), strings.Repeat("x", 73)
		}, wantFields: []string{"password"}},
		{name: "password mismatch", mutate: func(in *RegisterInput) { in.ConfirmPassword = "different-pass" }, wantFields: []string{"confirm_password"}},
		{name: "every field invalid", mutate: func(in *RegisterInput) {
			*in = RegisterInput{}
		}, wantFields: []string{"first_name", "last_name", "email", "password"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewAuthService(newFakeUsers(), fakeTokens{})
			in := validRegister()
			tc.mutate(&in)

			_, err := svc.Register(context.Background(), in)
			if len(tc.wantFields) == 0 {
				if err != nil {
					t.Fatalf("Register() error = %v, want nil", err)
				}
				return
			}
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("Register() error = %v, want *ValidationError", err)
			}
			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("ValidationError should unwrap to ErrInvalidInput")
			}
			for _, field := range tc.wantFields {
				if _, ok := verr.Fields[field]; !ok {
					t.Errorf("missing validation message for %q; got fields %v", field, verr.Fields)
				}
			}
			if len(verr.Fields) != len(tc.wantFields) {
				t.Errorf("got fields %v, want exactly %v", verr.Fields, tc.wantFields)
			}
		})
	}
}

func TestRegisterStoresOnlyBcryptHash(t *testing.T) {
	users := newFakeUsers()
	svc := NewAuthService(users, fakeTokens{})
	in := validRegister()

	user, err := svc.Register(context.Background(), in)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.PasswordHash == in.Password || strings.Contains(user.PasswordHash, in.Password) {
		t.Fatal("password was stored in plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		t.Errorf("stored hash does not verify the password: %v", err)
	}
	if user.Email != "ada@example.com" || user.FirstName != "Ada" || user.LastName != "Byron" {
		t.Errorf("stored user = %+v, want normalised names and email", user)
	}
}

func TestRegisterNormalisesEmailCase(t *testing.T) {
	users := newFakeUsers()
	svc := NewAuthService(users, fakeTokens{})
	in := validRegister()
	in.Email = "  Ada@Example.COM "

	user, err := svc.Register(context.Background(), in)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Email != "ada@example.com" {
		t.Errorf("email = %q, want lowercased and trimmed", user.Email)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	svc := NewAuthService(newFakeUsers(), fakeTokens{})
	if _, err := svc.Register(context.Background(), validRegister()); err != nil {
		t.Fatalf("first Register() error = %v", err)
	}
	_, err := svc.Register(context.Background(), validRegister())
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("second Register() error = %v, want ErrEmailTaken", err)
	}
}

func TestLoginOutcomes(t *testing.T) {
	ctx := context.Background()
	svc := NewAuthService(newFakeUsers(), fakeTokens{})
	if _, err := svc.Register(ctx, validRegister()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
		wantVerr bool
	}{
		{name: "correct credentials", email: "ada@example.com", password: "correct-horse"},
		{name: "email is case-insensitive", email: " ADA@example.com ", password: "correct-horse"},
		{name: "wrong password", email: "ada@example.com", password: "wrong-pass", wantErr: ErrInvalidCredentials},
		{name: "unknown email", email: "nobody@example.com", password: "correct-horse", wantErr: ErrInvalidCredentials},
		{name: "blank email", email: "   ", password: "correct-horse", wantVerr: true},
		{name: "empty password", email: "ada@example.com", password: "", wantVerr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token, user, err := svc.Login(ctx, tc.email, tc.password)
			switch {
			case tc.wantVerr:
				var verr *ValidationError
				if !errors.As(err, &verr) {
					t.Fatalf("Login() error = %v, want *ValidationError", err)
				}
			case tc.wantErr != nil:
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Login() error = %v, want %v", err, tc.wantErr)
				}
				if token != "" {
					t.Error("failed login must not return a token")
				}
			default:
				if err != nil {
					t.Fatalf("Login() error = %v", err)
				}
				if token != "token-"+user.ID {
					t.Errorf("token = %q, want token for user %q", token, user.ID)
				}
				if user.PasswordHash == "" {
					t.Error("service-level user should carry the hash internally")
				}
			}
		})
	}
}

func TestAuthenticateRejectsInvalidTokens(t *testing.T) {
	svc := NewAuthService(newFakeUsers(), fakeTokens{})
	for _, token := range []string{"", "garbage", "Bearer token-x"} {
		if _, err := svc.Authenticate(token); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("Authenticate(%q) error = %v, want ErrUnauthorized", token, err)
		}
	}
	id, err := svc.Authenticate("token-42")
	if err != nil || id != "42" {
		t.Errorf("Authenticate(valid) = (%q, %v), want (42, nil)", id, err)
	}
}

func TestCurrentUserMissingAccountIsUnauthorized(t *testing.T) {
	svc := NewAuthService(newFakeUsers(), fakeTokens{})
	if _, err := svc.CurrentUser(context.Background(), "deleted-user"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("CurrentUser() error = %v, want ErrUnauthorized", err)
	}
}

func TestUpdateProfile(t *testing.T) {
	ctx := context.Background()
	users := newFakeUsers()
	svc := NewAuthService(users, fakeTokens{})
	created, err := svc.Register(ctx, validRegister())
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	t.Run("updates trimmed names and keeps email", func(t *testing.T) {
		got, err := svc.UpdateProfile(ctx, created.ID, "  Grace ", "Hopper")
		if err != nil {
			t.Fatalf("UpdateProfile() error = %v", err)
		}
		if got.FirstName != "Grace" || got.LastName != "Hopper" || got.Email != "ada@example.com" {
			t.Errorf("updated user = %+v", got)
		}
	})

	t.Run("invalid names return field errors", func(t *testing.T) {
		_, err := svc.UpdateProfile(ctx, created.ID, "", "9")
		var verr *ValidationError
		if !errors.As(err, &verr) || len(verr.Fields) != 2 {
			t.Fatalf("UpdateProfile() error = %v, want two field errors", err)
		}
	})

	t.Run("unknown user id is unauthorized", func(t *testing.T) {
		_, err := svc.UpdateProfile(ctx, "missing", "Grace", "Hopper")
		if !errors.Is(err, ErrUnauthorized) {
			t.Errorf("UpdateProfile() error = %v, want ErrUnauthorized", err)
		}
	})
}
