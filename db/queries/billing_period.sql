-- name: ListBillingPeriodsByProperty :many
SELECT * FROM billing_periods
WHERE property_id = $1::uuid
ORDER BY year DESC, month DESC;

-- name: GetBillingPeriodByID :one
SELECT * FROM billing_periods
WHERE id = $1::uuid
LIMIT 1;

-- name: CreateBillingPeriod :one
INSERT INTO billing_periods (property_id, month, year, period_label, closing_date)
VALUES ($1::uuid, $2, $3, $4, $5)
RETURNING *;

-- name: CloseBillingPeriod :one
UPDATE billing_periods SET status = 'CLOSED', updated_at = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: CountDraftInvoicesInPeriod :one
SELECT COUNT(*) FROM invoices
WHERE billing_period_id = $1::uuid AND status = 'DRAFT';
