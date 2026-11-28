package invoice

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/roomos/api/billing"
)

// Invoice ánh xạ bảng invoices trong DB.
type Invoice struct {
	ID              pgtype.UUID
	ContractID      pgtype.UUID
	RoomID          pgtype.UUID
	BillingPeriodID pgtype.UUID
	InvoiceCode     string
	IssueDate       *string // date → "YYYY-MM-DD"
	DueDate         *string // date → "YYYY-MM-DD"
	PeriodFrom      string  // date → "YYYY-MM-DD"
	PeriodTo        string  // date → "YYYY-MM-DD"
	Subtotal        int
	TotalAmount     int
	PaidAmount      int
	RemainingAmount int
	Status          string
	IsFinalInvoice  bool
	VoidReason      *string
	PublicToken     *string
}

// InvoiceLineItem ánh xạ bảng invoice_line_items.
// Đơn giá được snapshot tại thời điểm phát hành — không đọc lại sau.
type InvoiceLineItem struct {
	ID          pgtype.UUID
	InvoiceID   pgtype.UUID
	LineType    string
	Description string
	Quantity    int
	Unit        string
	UnitPrice   int
	Amount      int
	SortOrder   int
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func genInvoiceCode() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now()
	suffix := make([]byte, 4)
	for i := range suffix {
		suffix[i] = chars[r.Intn(len(chars))]
	}
	return fmt.Sprintf("INV-%d%02d-%s", now.Year(), now.Month(), string(suffix))
}

const invoiceFields = `
	id, contract_id, room_id, billing_period_id, invoice_code,
	issue_date, due_date, period_from, period_to, subtotal,
	total_amount, paid_amount, remaining_amount, status,
	is_final_invoice, void_reason, public_token`

func scanInvoice(row interface{ Scan(...interface{}) error }) (*Invoice, error) {
	var inv Invoice
	err := row.Scan(
		&inv.ID, &inv.ContractID, &inv.RoomID, &inv.BillingPeriodID, &inv.InvoiceCode,
		&inv.IssueDate, &inv.DueDate, &inv.PeriodFrom, &inv.PeriodTo, &inv.Subtotal,
		&inv.TotalAmount, &inv.PaidAmount, &inv.RemainingAmount, &inv.Status,
		&inv.IsFinalInvoice, &inv.VoidReason, &inv.PublicToken,
	)
	return &inv, err
}

const lineFields = `id, invoice_id, line_type, description, quantity, unit, unit_price, amount, sort_order`

func scanLine(row interface{ Scan(...interface{}) error }) (*InvoiceLineItem, error) {
	var l InvoiceLineItem
	err := row.Scan(&l.ID, &l.InvoiceID, &l.LineType, &l.Description,
		&l.Quantity, &l.Unit, &l.UnitPrice, &l.Amount, &l.SortOrder)
	return &l, err
}

// Create tạo hóa đơn DRAFT và snapshot các dòng line items.
// Tổng tiền tính từ billing engine — không có công thức cứng nào khác.
func (r *Repository) Create(ctx context.Context, contractID, roomID, billingPeriodID, periodFrom, periodTo string, result billing.InvoiceResult) (*Invoice, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	row := tx.QueryRow(ctx,
		`INSERT INTO invoices
		 (contract_id, room_id, billing_period_id, invoice_code, period_from, period_to,
		  subtotal, total_amount, remaining_amount)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $7, $7)
		 RETURNING `+invoiceFields,
		contractID, roomID, billingPeriodID, genInvoiceCode(), periodFrom, periodTo, result.TotalAmount,
	)
	inv, err := scanInvoice(row)
	if err != nil {
		return nil, err
	}

	invoiceID := uuidStr(inv.ID.Bytes)
	for _, l := range result.Lines {
		_, err := tx.Exec(ctx,
			`INSERT INTO invoice_line_items
			 (invoice_id, line_type, description, quantity, unit, unit_price, amount, sort_order)
			 VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)`,
			invoiceID, l.LineType, l.Description, l.Quantity, l.Unit, l.UnitPrice, l.Amount, l.SortOrder,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return inv, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Invoice, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+invoiceFields+` FROM invoices WHERE id = $1::uuid LIMIT 1`, id)
	return scanInvoice(row)
}

func (r *Repository) GetByPublicToken(ctx context.Context, token string) (*Invoice, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+invoiceFields+` FROM invoices WHERE public_token = $1 LIMIT 1`, token)
	return scanInvoice(row)
}

func (r *Repository) ListLines(ctx context.Context, invoiceID string) ([]InvoiceLineItem, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+lineFields+` FROM invoice_line_items WHERE invoice_id = $1::uuid ORDER BY sort_order`,
		invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []InvoiceLineItem
	for rows.Next() {
		l, err := scanLine(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *l)
	}
	return list, rows.Err()
}

// Issue đánh dấu hóa đơn đã phát hành — trạng thái chuyển DRAFT → ISSUED.
// dueDate là chuỗi "YYYY-MM-DD" hoặc "" (không set due_date).
func (r *Repository) Issue(ctx context.Context, id, dueDate string) (*Invoice, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE invoices
		 SET status = 'ISSUED',
		     issue_date = CURRENT_DATE,
		     due_date = CASE WHEN $2 = '' THEN NULL ELSE $2::date END
		 WHERE id = $1::uuid AND status = 'DRAFT'
		 RETURNING `+invoiceFields, id, dueDate)
	return scanInvoice(row)
}

// HasPayments kiểm tra hóa đơn có bản ghi thanh toán nào không — dùng cho BR-IV-05.
func (r *Repository) HasPayments(ctx context.Context, invoiceID string) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM payments WHERE invoice_id = $1::uuid`, invoiceID).Scan(&count)
	return count > 0, err
}

// Void hủy hóa đơn — chỉ hóa đơn ISSUED hoặc PARTIAL (không có thanh toán) mới được void.
// Pre-check BR-IV-04/05 phải thực hiện ở command layer trước khi gọi hàm này.
func (r *Repository) Void(ctx context.Context, id, reason string) (*Invoice, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE invoices SET status = 'VOID', void_reason = $2
		 WHERE id = $1::uuid AND status IN ('ISSUED', 'PARTIAL')
		 RETURNING `+invoiceFields, id, reason)
	return scanInvoice(row)
}

// SetPublicToken lưu public_token để sinh link thanh toán công khai.
func (r *Repository) SetPublicToken(ctx context.Context, id, token string) (*Invoice, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE invoices SET public_token = $2 WHERE id = $1::uuid RETURNING `+invoiceFields,
		id, token)
	return scanInvoice(row)
}

// ListByContract lấy danh sách hóa đơn của một hợp đồng (không lấy line items).
func (r *Repository) ListByContract(ctx context.Context, contractID string) ([]Invoice, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+invoiceFields+` FROM invoices WHERE contract_id = $1::uuid ORDER BY period_from DESC`,
		contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *inv)
	}
	return list, rows.Err()
}

// ListByBillingPeriod lấy danh sách hóa đơn của một kỳ.
func (r *Repository) ListByBillingPeriod(ctx context.Context, billingPeriodID string) ([]Invoice, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+invoiceFields+` FROM invoices WHERE billing_period_id = $1::uuid ORDER BY period_from DESC`,
		billingPeriodID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *inv)
	}
	return list, rows.Err()
}

// AddLineItem thêm 1 dòng line item thủ công vào hóa đơn DRAFT và recalculate totals.
// BR: chỉ cho phép thêm vào hóa đơn DRAFT.
func (r *Repository) AddLineItem(ctx context.Context, invoiceID string, req AddLineItemReq) (*Invoice, error) {
	// Kiểm tra invoice ở DRAFT trước khi mở transaction
	var status string
	err := r.db.QueryRow(ctx,
		`SELECT status FROM invoices WHERE id = $1::uuid`, invoiceID).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}
	if status != "DRAFT" {
		return nil, errNotDraft
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// sort_order = MAX(sort_order) + 1 cho invoice này
	var maxSort int
	_ = tx.QueryRow(ctx,
		`SELECT COALESCE(MAX(sort_order), 0) FROM invoice_line_items WHERE invoice_id = $1::uuid`,
		invoiceID).Scan(&maxSort)

	_, err = tx.Exec(ctx,
		`INSERT INTO invoice_line_items
		 (invoice_id, line_type, description, quantity, unit, unit_price, amount, sort_order)
		 VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)`,
		invoiceID, req.LineType, req.Description, req.Quantity, req.Unit, req.UnitPrice, req.Amount, maxSort+1,
	)
	if err != nil {
		return nil, err
	}

	// Recalculate totals: total_amount = SUM(amount), remaining_amount = total_amount - paid_amount
	row := tx.QueryRow(ctx,
		`UPDATE invoices
		 SET total_amount     = (SELECT COALESCE(SUM(amount), 0) FROM invoice_line_items WHERE invoice_id = $1::uuid),
		     remaining_amount = (SELECT COALESCE(SUM(amount), 0) FROM invoice_line_items WHERE invoice_id = $1::uuid) - paid_amount
		 WHERE id = $1::uuid
		 RETURNING `+invoiceFields,
		invoiceID,
	)
	inv, err := scanInvoice(row)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return inv, nil
}

// RemoveLineItem xóa 1 dòng line item của hóa đơn DRAFT và recalculate totals.
// BR: chỉ cho phép xóa dòng của hóa đơn DRAFT.
func (r *Repository) RemoveLineItem(ctx context.Context, invoiceID, lineID string) (*Invoice, error) {
	// Kiểm tra invoice ở DRAFT trước khi mở transaction
	var status string
	err := r.db.QueryRow(ctx,
		`SELECT status FROM invoices WHERE id = $1::uuid`, invoiceID).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}
	if status != "DRAFT" {
		return nil, errNotDraft
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx,
		`DELETE FROM invoice_line_items WHERE id = $1::uuid AND invoice_id = $2::uuid`,
		lineID, invoiceID,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, pgx.ErrNoRows
	}

	// Recalculate totals: total_amount = SUM(amount), remaining_amount = total_amount - paid_amount
	row := tx.QueryRow(ctx,
		`UPDATE invoices
		 SET total_amount     = (SELECT COALESCE(SUM(amount), 0) FROM invoice_line_items WHERE invoice_id = $1::uuid),
		     remaining_amount = (SELECT COALESCE(SUM(amount), 0) FROM invoice_line_items WHERE invoice_id = $1::uuid) - paid_amount
		 WHERE id = $1::uuid
		 RETURNING `+invoiceFields,
		invoiceID,
	)
	inv, err := scanInvoice(row)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return inv, nil
}

// errNotDraft là sentinel error nội bộ — repo trả về khi invoice không ở trạng thái DRAFT.
// Command layer sẽ map sang apperror.ErrConflict.
var errNotDraft = fmt.Errorf("invoice not in DRAFT status")

// DeleteDraft xóa hóa đơn DRAFT. Trả về pgx.ErrNoRows nếu không tồn tại hoặc không ở DRAFT.
func (r *Repository) DeleteDraft(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM invoices WHERE id = $1::uuid AND status = 'DRAFT'`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
