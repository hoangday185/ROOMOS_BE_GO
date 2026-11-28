package payment

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Payment ánh xạ bảng payments trong DB.
type Payment struct {
	ID        pgtype.UUID
	InvoiceID pgtype.UUID
	Amount    int
	Method    string
	Note      *string
	PaidAt    pgtype.Timestamptz
}

// InvoiceSummary là snapshot invoice cần để tính lại trạng thái sau payment.
type InvoiceSummary struct {
	ID              pgtype.UUID
	Status          string
	TotalAmount     int
	PaidAmount      int
	RemainingAmount int
	PublicToken     *string
}

// PublicLineItem là dòng hóa đơn tối giản cho endpoint công khai.
type PublicLineItem struct {
	LineType    string
	Description string
	Amount      int
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// CreatePaymentAndRecalc ghi payment trong transaction, sau đó:
// 1. SUM paid_amount từ bảng payments
// 2. Tính lại status: PAID / PARTIAL / ISSUED
// 3. UPDATE invoices
// Dùng pgx transaction để đảm bảo atomicity.
func (r *Repository) CreatePaymentAndRecalc(ctx context.Context, invoiceID string, req CreatePaymentReq) (*Payment, *InvoiceSummary, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Thêm payment
	var p Payment
	paidAtExpr := "NOW()"
	var paidAtArg interface{}
	if req.PaidAt != nil {
		paidAtExpr = "$5"
		paidAtArg = *req.PaidAt
	}

	var row pgx.Row
	if paidAtArg != nil {
		row = tx.QueryRow(ctx,
			fmt.Sprintf(`INSERT INTO payments (invoice_id, amount, method, note, paid_at)
			 VALUES ($1::uuid, $2, $3, $4, %s)
			 RETURNING id, invoice_id, amount, method, note, paid_at`, paidAtExpr),
			invoiceID, req.Amount, req.Method, req.Note, paidAtArg,
		)
	} else {
		row = tx.QueryRow(ctx,
			fmt.Sprintf(`INSERT INTO payments (invoice_id, amount, method, note, paid_at)
			 VALUES ($1::uuid, $2, $3, $4, %s)
			 RETURNING id, invoice_id, amount, method, note, paid_at`, paidAtExpr),
			invoiceID, req.Amount, req.Method, req.Note,
		)
	}

	if err := row.Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.Method, &p.Note, &p.PaidAt); err != nil {
		return nil, nil, err
	}

	// SUM tất cả payments → paid_amount
	// Dùng bigint trong SQL để tránh overflow khi tổng nhiều hóa đơn
	var paidAmount int64
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount::bigint), 0) FROM payments WHERE invoice_id = $1::uuid`,
		invoiceID,
	).Scan(&paidAmount); err != nil {
		return nil, nil, err
	}

	// Lấy total_amount để tính status
	var totalAmount int
	if err := tx.QueryRow(ctx,
		`SELECT total_amount FROM invoices WHERE id = $1::uuid`, invoiceID,
	).Scan(&totalAmount); err != nil {
		return nil, nil, err
	}

	// Tính status từ paid_amount — KHÔNG set thủ công
	paidAmountInt := int(paidAmount)
	remaining := totalAmount - paidAmountInt
	status := calcStatus(paidAmountInt, totalAmount)

	// UPDATE invoices
	var inv InvoiceSummary
	if err := tx.QueryRow(ctx,
		`UPDATE invoices SET paid_amount = $2, remaining_amount = $3, status = $4
		 WHERE id = $1::uuid
		 RETURNING id, status, total_amount, paid_amount, remaining_amount, public_token`,
		invoiceID, paidAmountInt, remaining, status,
	).Scan(&inv.ID, &inv.Status, &inv.TotalAmount, &inv.PaidAmount, &inv.RemainingAmount, &inv.PublicToken); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return &p, &inv, nil
}

// GetInvoiceByToken lấy hóa đơn theo public_token (endpoint công khai).
func (r *Repository) GetInvoiceByToken(ctx context.Context, token string) (*InvoiceSummary, error) {
	var inv InvoiceSummary
	err := r.db.QueryRow(ctx,
		`SELECT id, status, total_amount, paid_amount, remaining_amount, public_token
		 FROM invoices WHERE public_token = $1 LIMIT 1`, token,
	).Scan(&inv.ID, &inv.Status, &inv.TotalAmount, &inv.PaidAmount, &inv.RemainingAmount, &inv.PublicToken)
	return &inv, err
}

// ListLinesByInvoice lấy các dòng hóa đơn tối giản cho endpoint công khai.
func (r *Repository) ListLinesByInvoice(ctx context.Context, invoiceID string) ([]PublicLineItem, error) {
	rows, err := r.db.Query(ctx,
		`SELECT line_type, description, amount FROM invoice_line_items
		 WHERE invoice_id = $1::uuid ORDER BY sort_order`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []PublicLineItem
	for rows.Next() {
		var l PublicLineItem
		if err := rows.Scan(&l.LineType, &l.Description, &l.Amount); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

// ListByInvoice lấy tất cả payment của một hóa đơn theo thứ tự paid_at giảm dần.
func (r *Repository) ListByInvoice(ctx context.Context, invoiceID string) ([]Payment, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, invoice_id, amount, method, note, paid_at
		 FROM payments WHERE invoice_id = $1::uuid ORDER BY paid_at DESC`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.Method, &p.Note, &p.PaidAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// DeletePaymentAndRecalc xóa payment và recalc invoice status trong cùng transaction.
// Sau khi xóa: tính lại paid_amount = SUM(amount), cập nhật status + remaining.
func (r *Repository) DeletePaymentAndRecalc(ctx context.Context, paymentID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Lấy invoice_id trước khi xóa
	var invoiceID pgtype.UUID
	if err := tx.QueryRow(ctx,
		`SELECT invoice_id FROM payments WHERE id = $1::uuid`, paymentID,
	).Scan(&invoiceID); err != nil {
		return err
	}

	// Xóa payment
	tag, err := tx.Exec(ctx, `DELETE FROM payments WHERE id = $1::uuid`, paymentID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	// SUM paid_amount sau khi xóa
	var paidAmount int64
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount::bigint), 0) FROM payments WHERE invoice_id = $1`,
		invoiceID,
	).Scan(&paidAmount); err != nil {
		return err
	}

	// Lấy total_amount
	var totalAmount int
	if err := tx.QueryRow(ctx,
		`SELECT total_amount FROM invoices WHERE id = $1`, invoiceID,
	).Scan(&totalAmount); err != nil {
		return err
	}

	paidAmountInt := int(paidAmount)
	remaining := totalAmount - paidAmountInt
	status := calcStatus(paidAmountInt, totalAmount)

	// UPDATE invoices
	_, err = tx.Exec(ctx,
		`UPDATE invoices SET paid_amount = $2, remaining_amount = $3, status = $4 WHERE id = $1`,
		invoiceID, paidAmountInt, remaining, status,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// calcStatus tính trạng thái hóa đơn từ paid_amount.
// PAID: đã thanh toán đủ hoặc dư; PARTIAL: đã trả một phần; ISSUED: chưa trả.
func calcStatus(paidAmount, totalAmount int) string {
	if paidAmount >= totalAmount {
		return "PAID"
	}
	if paidAmount > 0 {
		return "PARTIAL"
	}
	return "ISSUED"
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
