package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"gorm.io/gorm"
)

const pgUniqueViolation = "23505"

type UserStore struct {
	db *gorm.DB
}

func NewUserStore(db *gorm.DB) *UserStore {
	return &UserStore{db: db}
}

type userRow struct {
	ID           string
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
}

const userColumns = `id::text AS id, email::text AS email, password_hash, first_name, last_name`

func (s *UserStore) Create(ctx context.Context, firstName, lastName, email, passwordHash string) (service.User, error) {
	var row userRow
	err := s.db.WithContext(ctx).Raw(
		`INSERT INTO users (first_name, last_name, email, password_hash) VALUES (?, ?, ?, ?)
		 RETURNING `+userColumns,
		firstName, lastName, email, passwordHash,
	).Scan(&row).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return service.User{}, service.ErrEmailTaken
		}
		return service.User{}, err
	}
	return row.toService(), nil
}

func (s *UserStore) FindByEmail(ctx context.Context, email string) (service.User, error) {
	var rows []userRow
	err := s.db.WithContext(ctx).Raw(
		`SELECT `+userColumns+` FROM users WHERE email = ?`, email,
	).Scan(&rows).Error
	return firstUser(rows, err)
}

func (s *UserStore) FindByID(ctx context.Context, id string) (service.User, error) {
	var rows []userRow
	err := s.db.WithContext(ctx).Raw(
		`SELECT `+userColumns+` FROM users WHERE id = ?::uuid`, id,
	).Scan(&rows).Error
	return firstUser(rows, err)
}

// UpdateName changes only the name columns. Email and password are never touched here.
func (s *UserStore) UpdateName(ctx context.Context, id, firstName, lastName string) (service.User, error) {
	var rows []userRow
	err := s.db.WithContext(ctx).Raw(
		`UPDATE users SET first_name = ?, last_name = ? WHERE id = ?::uuid RETURNING `+userColumns,
		firstName, lastName, id,
	).Scan(&rows).Error
	return firstUser(rows, err)
}

func firstUser(rows []userRow, err error) (service.User, error) {
	if err != nil {
		return service.User{}, err
	}
	if len(rows) == 0 {
		return service.User{}, service.ErrNotFound
	}
	return rows[0].toService(), nil
}

func (r userRow) toService() service.User {
	return service.User{ID: r.ID, Email: r.Email, PasswordHash: r.PasswordHash, FirstName: r.FirstName, LastName: r.LastName}
}
