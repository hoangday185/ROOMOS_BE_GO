-- name: ListRoomsByProperty :many
SELECT r.*,
       c.id AS active_contract_id,
       c.rent_price AS active_contract_rent_price,
       c.status AS active_contract_status
FROM rooms r
LEFT JOIN contracts c ON c.room_id = r.id AND c.status = 'ACTIVE'
WHERE r.property_id = $1::uuid
ORDER BY r.floor NULLS LAST, r.display_order NULLS LAST, r.room_number;

-- name: GetRoomByID :one
SELECT * FROM rooms
WHERE id = $1::uuid
LIMIT 1;

-- name: CreateRoom :one
INSERT INTO rooms (property_id, room_number, floor, room_type, base_rent_price, area, max_occupants)
VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateRoom :one
UPDATE rooms SET
  room_number    = COALESCE(sqlc.narg('room_number'), room_number),
  floor          = COALESCE(sqlc.narg('floor'), floor),
  room_type      = COALESCE(sqlc.narg('room_type'), room_type),
  base_rent_price = COALESCE(sqlc.narg('base_rent_price'), base_rent_price),
  area           = COALESCE(sqlc.narg('area'), area),
  max_occupants  = COALESCE(sqlc.narg('max_occupants'), max_occupants),
  note           = COALESCE(sqlc.narg('note'), note),
  display_order  = COALESCE(sqlc.narg('display_order'), display_order),
  updated_at     = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: SetRoomMaintenance :one
UPDATE rooms SET
  is_under_maintenance = $2,
  updated_at           = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: UpdateRoomRentalStatus :exec
UPDATE rooms SET rental_status = $2, updated_at = NOW()
WHERE id = $1::uuid;
