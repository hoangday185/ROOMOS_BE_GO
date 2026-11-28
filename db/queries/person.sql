-- name: ListPersonsByProperty :many
SELECT * FROM persons
WHERE property_id = $1::uuid
ORDER BY full_name;

-- name: GetPersonByID :one
SELECT * FROM persons
WHERE id = $1::uuid
LIMIT 1;

-- name: CreatePerson :one
INSERT INTO persons (
  property_id, full_name, date_of_birth, gender, id_card_number,
  phone, id_card_issue_date, id_card_issue_place, permanent_address,
  hometown, nationality, ethnicity, occupation, workplace,
  id_card_front_image, id_card_back_image, note
) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING *;

-- name: UpdatePerson :one
UPDATE persons SET
  full_name         = COALESCE(sqlc.narg('full_name'), full_name),
  date_of_birth     = COALESCE(sqlc.narg('date_of_birth'), date_of_birth),
  gender            = COALESCE(sqlc.narg('gender'), gender),
  id_card_number    = COALESCE(sqlc.narg('id_card_number'), id_card_number),
  phone             = COALESCE(sqlc.narg('phone'), phone),
  permanent_address = COALESCE(sqlc.narg('permanent_address'), permanent_address),
  note              = COALESCE(sqlc.narg('note'), note),
  updated_at        = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: FindPersonByIDCard :one
SELECT * FROM persons
WHERE property_id = $1::uuid AND id_card_number = $2
LIMIT 1;
