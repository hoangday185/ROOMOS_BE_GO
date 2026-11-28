-- name: CreatePayment :one
INSERT INTO payments (invoice_id, amount, payment_method, paid_at, note)
VALUES ($1::uuid, $2, $3, $4, $5)
RETURNING *;

-- name: SumPaymentsByInvoice :one
SELECT COALESCE(SUM(amount), 0)::bigint AS total_paid
FROM payments
WHERE invoice_id = $1::uuid;

-- name: UpdateInvoicePaymentStatus :one
UPDATE invoices SET
  paid_amount      = $2,
  remaining_amount = $3,
  status           = $4,
  updated_at       = NOW()
WHERE id = $1::uuid
RETURNING *;
