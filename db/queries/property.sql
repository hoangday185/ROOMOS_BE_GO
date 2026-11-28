-- name: ListPropertiesByOwner :many
SELECT * FROM properties
WHERE owner_account_id = $1::uuid
ORDER BY created_at DESC;

-- name: GetPropertyByID :one
SELECT * FROM properties
WHERE id = $1::uuid
LIMIT 1;

-- name: CreateProperty :one
INSERT INTO properties (
  owner_account_id, name, address,
  electric_unit_price, water_unit_price_meter, water_unit_price_person
) VALUES ($1::uuid, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateProperty :one
UPDATE properties SET
  name                    = COALESCE(sqlc.narg('name'), name),
  address                 = COALESCE(sqlc.narg('address'), address),
  electric_unit_price     = COALESCE(sqlc.narg('electric_unit_price'), electric_unit_price),
  water_unit_price_meter  = COALESCE(sqlc.narg('water_unit_price_meter'), water_unit_price_meter),
  water_unit_price_person = COALESCE(sqlc.narg('water_unit_price_person'), water_unit_price_person),
  bank_bin                = COALESCE(sqlc.narg('bank_bin'), bank_bin),
  bank_account_number     = COALESCE(sqlc.narg('bank_account_number'), bank_account_number),
  bank_account_name       = COALESCE(sqlc.narg('bank_account_name'), bank_account_name),
  updated_at              = NOW()
WHERE id = $1::uuid
RETURNING *;
