-- name: CreateContract :one
INSERT INTO contracts (
  property_id, room_id, contract_code, start_date,
  rent_price, deposit_amount, water_billing_mode,
  billing_occupant_count_override, electric_unit_price_override, water_unit_price_override
) VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetContractByID :one
SELECT * FROM contracts WHERE id = $1::uuid LIMIT 1;

-- name: GetActiveContractByRoom :one
SELECT * FROM contracts
WHERE room_id = $1::uuid AND status = 'ACTIVE'
LIMIT 1;

-- name: UpdateContract :one
UPDATE contracts SET
  rent_price                       = COALESCE(sqlc.narg('rent_price'), rent_price),
  water_billing_mode               = COALESCE(sqlc.narg('water_billing_mode'), water_billing_mode),
  billing_occupant_count_override  = COALESCE(sqlc.narg('billing_occupant_count_override'), billing_occupant_count_override),
  electric_unit_price_override     = COALESCE(sqlc.narg('electric_unit_price_override'), electric_unit_price_override),
  water_unit_price_override        = COALESCE(sqlc.narg('water_unit_price_override'), water_unit_price_override),
  updated_at                       = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: TerminateContract :one
UPDATE contracts SET
  status          = 'ENDED',
  actual_end_date = $2,
  updated_at      = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: ListOccupantsByContract :many
SELECT * FROM contract_occupants
WHERE contract_id = $1::uuid
ORDER BY move_in_date;

-- name: CreateOccupant :one
INSERT INTO contract_occupants (
  contract_id, person_id, role, relationship_to_representative,
  move_in_date, is_counted_for_billing
) VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateOccupant :one
UPDATE contract_occupants SET
  move_out_date          = COALESCE(sqlc.narg('move_out_date'), move_out_date),
  temp_residence_status  = COALESCE(sqlc.narg('temp_residence_status'), temp_residence_status),
  temp_residence_from    = COALESCE(sqlc.narg('temp_residence_from'), temp_residence_from),
  temp_residence_to      = COALESCE(sqlc.narg('temp_residence_to'), temp_residence_to),
  is_counted_for_billing = COALESCE(sqlc.narg('is_counted_for_billing'), is_counted_for_billing),
  updated_at             = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: ListServicesByContract :many
SELECT cs.*, si.name AS service_item_name, si.charge_type
FROM contract_services cs
JOIN service_items si ON si.id = cs.service_item_id
WHERE cs.contract_id = $1::uuid AND cs.effective_to IS NULL
ORDER BY si.name;

-- name: CreateContractService :one
INSERT INTO contract_services (contract_id, service_item_id, unit_price, quantity, effective_from)
VALUES ($1::uuid, $2::uuid, $3, $4, $5)
RETURNING *;

-- name: UpdateContractService :one
UPDATE contract_services SET
  effective_to = NOW()::date,
  updated_at   = NOW()
WHERE id = $1::uuid
RETURNING *;
