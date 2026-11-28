-- name: CreateInvoice :one
INSERT INTO invoices (
  contract_id, room_id, billing_period_id, invoice_code,
  issue_date, due_date, period_from, period_to,
  subtotal, total_amount, paid_amount, remaining_amount, status
) VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: CreateInvoiceLineItem :one
INSERT INTO invoice_line_items (invoice_id, line_type, description, quantity, unit, unit_price, amount, sort_order)
VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetInvoiceByID :one
SELECT * FROM invoices WHERE id = $1::uuid LIMIT 1;

-- name: ListLineItemsByInvoice :many
SELECT * FROM invoice_line_items
WHERE invoice_id = $1::uuid
ORDER BY sort_order;

-- name: GetActiveInvoiceForContractPeriod :one
SELECT * FROM invoices
WHERE contract_id = $1::uuid AND billing_period_id = $2::uuid AND status <> 'VOID'
LIMIT 1;

-- name: IssueInvoice :one
UPDATE invoices SET
  status     = 'ISSUED',
  issue_date = $2,
  due_date   = $3,
  updated_at = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: VoidInvoice :one
UPDATE invoices SET
  status      = 'VOID',
  void_reason = $2,
  updated_at  = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: ListInvoicesByContract :many
SELECT * FROM invoices
WHERE contract_id = $1::uuid
ORDER BY created_at DESC;

-- name: IssuePublicLink :one
UPDATE invoices SET public_token = $2, updated_at = NOW()
WHERE id = $1::uuid
RETURNING *;

-- name: GetInvoiceByPublicToken :one
SELECT * FROM invoices WHERE public_token = $1 LIMIT 1;
