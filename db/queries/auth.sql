-- name: FindAccountByPhone :one
SELECT * FROM accounts
WHERE phone = $1 AND is_active = true
LIMIT 1;

-- name: CreateAccount :one
INSERT INTO accounts (phone, password_hash, full_name, role)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (token_hash, device_id, account_id, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: FindRefreshToken :one
SELECT * FROM refresh_tokens
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
LIMIT 1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW(), updated_at = NOW()
WHERE token_hash = $1;

-- name: RevokeAllRefreshTokensByAccount :exec
UPDATE refresh_tokens
SET revoked_at = NOW(), updated_at = NOW()
WHERE account_id = $1 AND revoked_at IS NULL;

-- name: GetAccountByID :one
SELECT * FROM accounts
WHERE id = $1
LIMIT 1;
