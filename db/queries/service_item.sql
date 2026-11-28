-- name: ListServiceItemsByProperty :many
SELECT * FROM service_items
WHERE property_id = $1::uuid AND is_active = true
ORDER BY name;

-- name: GetServiceItemByID :one
SELECT * FROM service_items
WHERE id = $1::uuid
LIMIT 1;

-- name: CreateServiceItem :one
INSERT INTO service_items (property_id, name, default_price, charge_type)
VALUES ($1::uuid, $2, $3, $4)
RETURNING *;

-- name: UpdateServiceItem :one
UPDATE service_items SET
  name          = COALESCE(sqlc.narg('name'), name),
  default_price = COALESCE(sqlc.narg('default_price'), default_price),
  charge_type   = COALESCE(sqlc.narg('charge_type'), charge_type),
  updated_at    = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: DeactivateServiceItem :one
UPDATE service_items SET is_active = false, updated_at = NOW()
WHERE id = $1::uuid
RETURNING *;
