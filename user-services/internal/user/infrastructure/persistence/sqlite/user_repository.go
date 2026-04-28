package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"user-service/internal/user/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Migrate(ctx context.Context) error {
	const q = `
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  preferred_username TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL DEFAULT '',
  given_name TEXT NOT NULL DEFAULT '',
  family_name TEXT NOT NULL DEFAULT '',
  nickname TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  email_verified INTEGER NOT NULL DEFAULT 0,
  phone_number TEXT NOT NULL DEFAULT '',
  phone_number_verified INTEGER NOT NULL DEFAULT 0,
  avatar_url TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL
);
`
	_, err := r.db.ExecContext(ctx, q)
	return err
}

func (r *UserRepository) Upsert(ctx context.Context, u domain.User) error {
	if u.ID == "" {
		return errors.New("user id is empty")
	}
	ts := u.UpdatedAt
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	const q = `
INSERT INTO users (
  id, preferred_username, name, given_name, family_name, nickname,
  email, email_verified, phone_number, phone_number_verified, avatar_url, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  preferred_username=excluded.preferred_username,
  name=excluded.name,
  given_name=excluded.given_name,
  family_name=excluded.family_name,
  nickname=excluded.nickname,
  email=excluded.email,
  email_verified=excluded.email_verified,
  phone_number=excluded.phone_number,
  phone_number_verified=excluded.phone_number_verified,
  avatar_url=excluded.avatar_url,
  updated_at=excluded.updated_at;
`
	_, err := r.db.ExecContext(ctx, q,
		u.ID,
		u.PreferredUsername,
		u.Name,
		u.GivenName,
		u.FamilyName,
		u.Nickname,
		u.Email,
		boolToInt(u.EmailVerified),
		u.PhoneNumber,
		boolToInt(u.PhoneNumberVerified),
		u.AvatarURL,
		ts.Format(time.RFC3339Nano),
	)
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (domain.User, bool, error) {
	const q = `
SELECT
  id, preferred_username, name, given_name, family_name, nickname,
  email, email_verified, phone_number, phone_number_verified, avatar_url, updated_at
FROM users
WHERE id = ?
LIMIT 1;
`
	var u domain.User
	var emailVerified, phoneVerified int
	var updatedAt string
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&u.ID,
		&u.PreferredUsername,
		&u.Name,
		&u.GivenName,
		&u.FamilyName,
		&u.Nickname,
		&u.Email,
		&emailVerified,
		&u.PhoneNumber,
		&phoneVerified,
		&u.AvatarURL,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, false, nil
		}
		return domain.User{}, false, err
	}
	u.EmailVerified = emailVerified != 0
	u.PhoneNumberVerified = phoneVerified != 0
	if t, err := time.Parse(time.RFC3339Nano, updatedAt); err == nil {
		u.UpdatedAt = t
	}
	return u, true, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
