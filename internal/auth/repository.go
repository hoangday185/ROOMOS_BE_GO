package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Account struct {
	ID           pgtype.UUID
	Phone        string
	PasswordHash string
	FullName     *string
	Role         string
	IsActive     bool
	CreatedAt    pgtype.Timestamptz
	UpdatedAt    pgtype.Timestamptz
}

type RefreshToken struct {
	ID        pgtype.UUID
	TokenHash string
	DeviceID  string
	AccountID pgtype.UUID
	ExpiresAt pgtype.Timestamptz
	RevokedAt pgtype.Timestamptz
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAccountByPhone(ctx context.Context, phone string) (*Account, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, phone, password_hash, full_name, role, is_active, created_at, updated_at
		 FROM accounts WHERE phone = $1 AND is_active = true LIMIT 1`, phone)

	var a Account
	if err := row.Scan(&a.ID, &a.Phone, &a.PasswordHash, &a.FullName,
		&a.Role, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) CreateAccount(ctx context.Context, phone, passwordHash, fullName, role string) (*Account, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO accounts (phone, password_hash, full_name, role)
		 VALUES ($1, $2, $3, $4) RETURNING id, phone, password_hash, full_name, role, is_active, created_at, updated_at`,
		phone, passwordHash, fullName, role)

	var a Account
	if err := row.Scan(&a.ID, &a.Phone, &a.PasswordHash, &a.FullName,
		&a.Role, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) CreateRefreshToken(ctx context.Context, tokenHash, deviceID, accountID string, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO refresh_tokens (token_hash, device_id, account_id, expires_at)
		 VALUES ($1, $2, $3::uuid, $4)`,
		tokenHash, deviceID, accountID, expiresAt)
	return err
}

func (r *Repository) FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, token_hash, device_id, account_id, expires_at, revoked_at
		 FROM refresh_tokens
		 WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
		 LIMIT 1`, tokenHash)

	var rt RefreshToken
	if err := row.Scan(&rt.ID, &rt.TokenHash, &rt.DeviceID,
		&rt.AccountID, &rt.ExpiresAt, &rt.RevokedAt); err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW(), updated_at = NOW()
		 WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *Repository) RevokeAllByAccount(ctx context.Context, accountID string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW(), updated_at = NOW()
		 WHERE account_id = $1::uuid AND revoked_at IS NULL`, accountID)
	return err
}

func (r *Repository) GetAccountByID(ctx context.Context, id string) (*Account, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, phone, password_hash, full_name, role, is_active, created_at, updated_at
		 FROM accounts WHERE id = $1::uuid LIMIT 1`, id)

	var a Account
	if err := row.Scan(&a.ID, &a.Phone, &a.PasswordHash, &a.FullName,
		&a.Role, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}
