package billing_period

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/roomos/api/billing"
)

// BillingPeriod ánh xạ bảng billing_periods trong DB.
type BillingPeriod struct {
	ID          pgtype.UUID
	PropertyID  pgtype.UUID
	Month       int
	Year        int
	PeriodLabel string
	ClosingDate string // date cột → chuỗi "YYYY-MM-DD"
	Status      string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectFields = `id, property_id, month, year, period_label, closing_date, status`

func scan(row interface{ Scan(...interface{}) error }) (*BillingPeriod, error) {
	var bp BillingPeriod
	err := row.Scan(&bp.ID, &bp.PropertyID, &bp.Month, &bp.Year,
		&bp.PeriodLabel, &bp.ClosingDate, &bp.Status)
	return &bp, err
}

func (r *Repository) ListByProperty(ctx context.Context, propertyID string) ([]BillingPeriod, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+selectFields+`
		 FROM billing_periods WHERE property_id = $1::uuid
		 ORDER BY year DESC, month DESC`, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []BillingPeriod
	for rows.Next() {
		var bp BillingPeriod
		if err := rows.Scan(&bp.ID, &bp.PropertyID, &bp.Month, &bp.Year,
			&bp.PeriodLabel, &bp.ClosingDate, &bp.Status); err != nil {
			return nil, err
		}
		list = append(list, bp)
	}
	return list, rows.Err()
}

func (r *Repository) Create(ctx context.Context, req CreateBillingPeriodReq) (*BillingPeriod, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO billing_periods (property_id, month, year, period_label, closing_date)
		 VALUES ($1::uuid, $2, $3, $4, $5)
		 RETURNING `+selectFields,
		req.PropertyID, req.Month, req.Year, req.PeriodLabel, req.ClosingDate,
	)
	return scan(row)
}

func (r *Repository) GetByID(ctx context.Context, id string) (*BillingPeriod, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+selectFields+` FROM billing_periods WHERE id = $1::uuid LIMIT 1`, id)
	return scan(row)
}

// Close chốt kỳ (OPEN → CLOSED). Trả về ErrNoRows nếu không tìm thấy hoặc không ở OPEN.
func (r *Repository) Close(ctx context.Context, id string) (*BillingPeriod, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE billing_periods SET status = 'CLOSED'
		 WHERE id = $1::uuid AND status = 'OPEN'
		 RETURNING `+selectFields, id)
	return scan(row)
}

// RoomMeterStatus mô tả trạng thái chỉ số công tơ của một phòng trong kỳ.
type RoomMeterStatus struct {
	RoomID       string
	RoomNumber   string
	ElectricDone bool
	WaterDone    bool
}

// GetMeterReadingStatus lấy danh sách phòng có hợp đồng ACTIVE,
// kèm trạng thái đã ghi chỉ số chưa trong kỳ này.
func (r *Repository) GetMeterReadingStatus(ctx context.Context, billingPeriodID string) ([]RoomMeterStatus, error) {
	rows, err := r.db.Query(ctx,
		`SELECT r.id, r.room_number,
		   EXISTS(SELECT 1 FROM meter_readings mr WHERE mr.room_id = r.id AND mr.billing_period_id = $1::uuid AND mr.utility_type = 'ELECTRIC') AS electric_done,
		   EXISTS(SELECT 1 FROM meter_readings mr WHERE mr.room_id = r.id AND mr.billing_period_id = $1::uuid AND mr.utility_type = 'WATER') AS water_done
		 FROM rooms r
		 JOIN contracts c ON c.room_id = r.id AND c.status = 'ACTIVE'
		 JOIN billing_periods bp ON bp.id = $1::uuid
		 WHERE c.property_id = bp.property_id
		 ORDER BY r.room_number`,
		billingPeriodID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []RoomMeterStatus
	for rows.Next() {
		var s RoomMeterStatus
		var roomID pgtype.UUID
		if err := rows.Scan(&roomID, &s.RoomNumber, &s.ElectricDone, &s.WaterDone); err != nil {
			return nil, err
		}
		s.RoomID = uuidStr(roomID.Bytes)
		list = append(list, s)
	}
	return list, rows.Err()
}

// CountDraftInvoices đếm số hóa đơn DRAFT còn tồn tại trong kỳ.
// Dùng để kiểm tra trước khi đóng kỳ.
func (r *Repository) CountDraftInvoices(ctx context.Context, periodID string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM invoices WHERE billing_period_id = $1::uuid AND status = 'DRAFT'`,
		periodID,
	).Scan(&count)
	return count, err
}

// propertyPrices chứa cấu hình đơn giá điện/nước của khu trọ.
type propertyPrices struct {
	ElectricUnitPrice    int
	WaterUnitPriceMeter  int
	WaterUnitPricePerson int
}

// roomBillingRow là một dòng dữ liệu tổng hợp cho một phòng đang thuê
// cùng hợp đồng, chỉ số công tơ, và cờ kiểm tra hóa đơn đã tồn tại chưa.
type roomBillingRow struct {
	RoomID     string
	RoomNumber string
	// Trường hợp đồng
	ContractID                   string
	RentPrice                    int
	WaterBillingMode             string
	BillingOccupantCountOverride *int
	ElectricUnitPriceOverride    *int
	WaterUnitPriceOverride       *int
	// Chỉ số điện (is_opening_reading = false)
	ElectricPresent          bool
	ElectricPreviousIndex    int
	ElectricCurrentIndex     int
	ElectricMeterWasReplaced bool
	ElectricIndexBefore      *int
	// Chỉ số nước (is_opening_reading = false)
	WaterPresent          bool
	WaterPreviousIndex    int
	WaterCurrentIndex     int
	WaterMeterWasReplaced bool
	WaterIndexBefore      *int
	// Cờ kiểm tra hóa đơn đã tồn tại
	InvoiceExists bool
}

// getPropertyPrices lấy đơn giá điện/nước của khu trọ.
func (r *Repository) getPropertyPrices(ctx context.Context, propertyID string) (*propertyPrices, error) {
	var p propertyPrices
	err := r.db.QueryRow(ctx,
		`SELECT electric_unit_price, water_unit_price_meter, water_unit_price_person
		 FROM properties WHERE id = $1::uuid`,
		propertyID,
	).Scan(&p.ElectricUnitPrice, &p.WaterUnitPriceMeter, &p.WaterUnitPricePerson)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// getRoomBillingRows trả về tất cả phòng OCCUPIED của khu trọ trong kỳ cùng
// hợp đồng ACTIVE, chỉ số công tơ hiện tại (không phải chỉ số mở đầu kỳ),
// và cờ kiểm tra hóa đơn đã tồn tại chưa.
func (r *Repository) getRoomBillingRows(ctx context.Context, billingPeriodID, propertyID string) ([]roomBillingRow, error) {
	rows, err := r.db.Query(ctx,
		`SELECT
		    r.id::text, r.room_number,
		    c.id::text,
		    c.rent_price, c.water_billing_mode,
		    c.billing_occupant_count_override,
		    c.electric_unit_price_override, c.water_unit_price_override,
		    -- điện
		    (mr_e.id IS NOT NULL),
		    COALESCE(mr_e.previous_index, 0), COALESCE(mr_e.current_index, 0),
		    COALESCE(mr_e.meter_was_replaced, false), mr_e.index_before_replacement,
		    -- nước
		    (mr_w.id IS NOT NULL),
		    COALESCE(mr_w.previous_index, 0), COALESCE(mr_w.current_index, 0),
		    COALESCE(mr_w.meter_was_replaced, false), mr_w.index_before_replacement,
		    -- hóa đơn đã tồn tại?
		    EXISTS(
		        SELECT 1 FROM invoices inv
		        WHERE inv.contract_id = c.id
		          AND inv.billing_period_id = $1::uuid
		          AND inv.status != 'VOID'
		    )
		FROM rooms r
		INNER JOIN contracts c ON c.room_id = r.id AND c.status = 'ACTIVE'
		LEFT JOIN meter_readings mr_e
		    ON mr_e.room_id = r.id AND mr_e.billing_period_id = $1::uuid
		   AND mr_e.utility_type = 'ELECTRIC' AND mr_e.is_opening_reading = false
		LEFT JOIN meter_readings mr_w
		    ON mr_w.room_id = r.id AND mr_w.billing_period_id = $1::uuid
		   AND mr_w.utility_type = 'WATER' AND mr_w.is_opening_reading = false
		WHERE r.property_id = $2::uuid AND r.rental_status = 'OCCUPIED'
		ORDER BY r.room_number`,
		billingPeriodID, propertyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []roomBillingRow
	for rows.Next() {
		var row roomBillingRow
		if err := rows.Scan(
			&row.RoomID, &row.RoomNumber,
			&row.ContractID,
			&row.RentPrice, &row.WaterBillingMode,
			&row.BillingOccupantCountOverride,
			&row.ElectricUnitPriceOverride, &row.WaterUnitPriceOverride,
			&row.ElectricPresent,
			&row.ElectricPreviousIndex, &row.ElectricCurrentIndex,
			&row.ElectricMeterWasReplaced, &row.ElectricIndexBefore,
			&row.WaterPresent,
			&row.WaterPreviousIndex, &row.WaterCurrentIndex,
			&row.WaterMeterWasReplaced, &row.WaterIndexBefore,
			&row.InvoiceExists,
		); err != nil {
			return nil, err
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

// getOccupants trả về snapshot nhân khẩu của hợp đồng — dùng để đếm người tính tiền nước BY_PERSON.
func (r *Repository) getOccupants(ctx context.Context, contractID string) ([]billing.OccupantSnapshot, error) {
	rows, err := r.db.Query(ctx,
		`SELECT move_in_date, move_out_date, is_counted_for_billing
		 FROM contract_occupants WHERE contract_id = $1::uuid`,
		contractID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []billing.OccupantSnapshot
	for rows.Next() {
		var o billing.OccupantSnapshot
		if err := rows.Scan(&o.MoveInDate, &o.MoveOutDate, &o.IsCountedForBilling); err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

// getServices trả về snapshot các dịch vụ đang hoạt động của hợp đồng trong kỳ.
func (r *Repository) getServices(ctx context.Context, contractID, periodFrom, periodTo string) ([]billing.ServiceSnapshot, error) {
	rows, err := r.db.Query(ctx,
		`SELECT si.name, cs.unit_price, cs.quantity
		 FROM contract_services cs
		 JOIN service_items si ON si.id = cs.service_item_id
		 WHERE cs.contract_id = $1::uuid
		   AND cs.effective_from <= $2
		   AND (cs.effective_to IS NULL OR cs.effective_to > $3)`,
		contractID, periodTo, periodFrom,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []billing.ServiceSnapshot
	for rows.Next() {
		var s billing.ServiceSnapshot
		if err := rows.Scan(&s.Name, &s.UnitPrice, &s.Quantity); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
