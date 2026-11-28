-- name: GetMeterReadingByRoomPeriodUtility :one
SELECT * FROM meter_readings
WHERE room_id = $1::uuid AND billing_period_id = $2::uuid AND utility_type = $3
LIMIT 1;

-- name: ListMeterReadingsByRoom :many
SELECT mr.*, bp.month, bp.year, bp.period_label
FROM meter_readings mr
JOIN billing_periods bp ON bp.id = mr.billing_period_id
WHERE mr.room_id = $1::uuid
ORDER BY bp.year DESC, bp.month DESC, mr.utility_type;

-- name: UpsertMeterReading :one
INSERT INTO meter_readings (
  room_id, contract_id, billing_period_id, utility_type,
  previous_index, current_index, consumption, reading_date,
  is_opening_reading, meter_was_replaced, index_before_replacement, note
) VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT ON CONSTRAINT uq_meter_reading_room_period_utility
DO UPDATE SET
  current_index            = EXCLUDED.current_index,
  consumption              = EXCLUDED.consumption,
  reading_date             = EXCLUDED.reading_date,
  meter_was_replaced       = EXCLUDED.meter_was_replaced,
  index_before_replacement = EXCLUDED.index_before_replacement,
  note                     = EXCLUDED.note,
  updated_at               = NOW()
RETURNING *;

-- name: UpdateMeterReading :one
UPDATE meter_readings SET
  current_index            = $2,
  consumption              = $3,
  reading_date             = $4,
  meter_was_replaced       = $5,
  index_before_replacement = $6,
  note                     = $7,
  updated_at               = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: GetNextMeterReading :one
-- Kiểm tra BR-MT-06: tìm chỉ số kỳ tiếp theo để từ chối sửa nếu đã có
SELECT mr.* FROM meter_readings mr
JOIN billing_periods bp ON bp.id = mr.billing_period_id
JOIN billing_periods cur ON cur.id = $2::uuid
WHERE mr.room_id = $1::uuid
  AND mr.utility_type = $3
  AND (bp.year > cur.year OR (bp.year = cur.year AND bp.month > cur.month))
ORDER BY bp.year ASC, bp.month ASC
LIMIT 1;
