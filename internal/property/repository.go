package property

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Property struct {
	ID                    pgtype.UUID
	OwnerAccountID        pgtype.UUID
	Name                  string
	Address               string
	ElectricUnitPrice     int
	WaterUnitPriceMeter   int
	WaterUnitPricePerson  int
	BankBin               *string
	BankAccountNumber     *string
	BankAccountName       *string
	CreatedAt             pgtype.Timestamptz
	UpdatedAt             pgtype.Timestamptz
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListByOwner(ctx context.Context, ownerID string) ([]Property, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, owner_account_id, name, address, electric_unit_price,
		        water_unit_price_meter, water_unit_price_person,
		        bank_bin, bank_account_number, bank_account_name, created_at, updated_at
		 FROM properties WHERE owner_account_id = $1::uuid ORDER BY created_at DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Property
	for rows.Next() {
		var p Property
		if err := rows.Scan(&p.ID, &p.OwnerAccountID, &p.Name, &p.Address,
			&p.ElectricUnitPrice, &p.WaterUnitPriceMeter, &p.WaterUnitPricePerson,
			&p.BankBin, &p.BankAccountNumber, &p.BankAccountName,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Property, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, owner_account_id, name, address, electric_unit_price,
		        water_unit_price_meter, water_unit_price_person,
		        bank_bin, bank_account_number, bank_account_name, created_at, updated_at
		 FROM properties WHERE id = $1::uuid LIMIT 1`, id)

	var p Property
	if err := row.Scan(&p.ID, &p.OwnerAccountID, &p.Name, &p.Address,
		&p.ElectricUnitPrice, &p.WaterUnitPriceMeter, &p.WaterUnitPricePerson,
		&p.BankBin, &p.BankAccountNumber, &p.BankAccountName,
		&p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Create(ctx context.Context, ownerID string, req CreatePropertyReq) (*Property, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO properties (owner_account_id, name, address, electric_unit_price, water_unit_price_meter, water_unit_price_person)
		 VALUES ($1::uuid, $2, $3, $4, $5, $6)
		 RETURNING id, owner_account_id, name, address, electric_unit_price,
		           water_unit_price_meter, water_unit_price_person,
		           bank_bin, bank_account_number, bank_account_name, created_at, updated_at`,
		ownerID, req.Name, req.Address, req.ElectricUnitPrice, req.WaterUnitPriceMeter, req.WaterUnitPricePerson)

	var p Property
	if err := row.Scan(&p.ID, &p.OwnerAccountID, &p.Name, &p.Address,
		&p.ElectricUnitPrice, &p.WaterUnitPriceMeter, &p.WaterUnitPricePerson,
		&p.BankBin, &p.BankAccountNumber, &p.BankAccountName,
		&p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

// OccupantExportRow là 1 dòng trong danh sách nhân khẩu xuất ra để khai báo tạm trú.
type OccupantExportRow struct {
	// Thông tin phòng
	RoomNumber string
	// Thông tin cá nhân (từ bảng persons)
	FullName         string
	DateOfBirth      string  // date → "YYYY-MM-DD"
	Gender           string
	IDCardNumber     *string
	Phone            *string
	IDCardIssueDate  *string // date → "YYYY-MM-DD"
	IDCardIssuePlace *string
	PermanentAddress *string
	Hometown         *string
	Nationality      *string
	Occupation       *string
	Workplace        *string
	// Thông tin tạm trú (từ bảng contract_occupants)
	Role                         string
	RelationshipToRepresentative *string
	MoveInDate                   string  // date → "YYYY-MM-DD"
	TempResidenceStatus          string
	TempResidenceFrom            *string // date → "YYYY-MM-DD"
	TempResidenceTo              *string // date → "YYYY-MM-DD"
}

// ListOccupantsAsOf trả danh sách nhân khẩu đang ở tại asOfDate.
// Điều kiện: move_in_date <= asOfDate AND (move_out_date IS NULL OR move_out_date >= asOfDate).
// roomID là filter tuỳ chọn — truyền "" để lấy toàn bộ property.
func (r *Repository) ListOccupantsAsOf(ctx context.Context, propertyID, asOfDate, roomID string) ([]OccupantExportRow, error) {
	const baseQuery = `
		SELECT r.room_number,
		       p.full_name, p.date_of_birth, p.gender, p.id_card_number, p.phone,
		       p.id_card_issue_date, p.id_card_issue_place, p.permanent_address, p.hometown,
		       p.nationality, p.occupation, p.workplace,
		       co.role, co.relationship_to_representative, co.move_in_date,
		       co.temp_residence_status, co.temp_residence_from, co.temp_residence_to
		FROM contract_occupants co
		JOIN contracts c ON c.id = co.contract_id
		JOIN persons p   ON p.id = co.person_id
		JOIN rooms r     ON r.id = c.room_id
		WHERE c.property_id = $1::uuid
		  AND co.move_in_date <= $2
		  AND (co.move_out_date IS NULL OR co.move_out_date >= $2)`

	var (
		query string
		args  []interface{}
	)

	if roomID != "" {
		query = strings.TrimSpace(baseQuery) + "\n\t\t  AND c.room_id = $3::uuid\n\t\tORDER BY r.room_number, co.move_in_date"
		args = []interface{}{propertyID, asOfDate, roomID}
	} else {
		query = strings.TrimSpace(baseQuery) + "\n\t\tORDER BY r.room_number, co.move_in_date"
		args = []interface{}{propertyID, asOfDate}
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]OccupantExportRow, 0)
	for rows.Next() {
		var row OccupantExportRow
		if err := rows.Scan(
			&row.RoomNumber,
			&row.FullName, &row.DateOfBirth, &row.Gender, &row.IDCardNumber, &row.Phone,
			&row.IDCardIssueDate, &row.IDCardIssuePlace, &row.PermanentAddress, &row.Hometown,
			&row.Nationality, &row.Occupation, &row.Workplace,
			&row.Role, &row.RelationshipToRepresentative, &row.MoveInDate,
			&row.TempResidenceStatus, &row.TempResidenceFrom, &row.TempResidenceTo,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// DashboardData chứa dữ liệu thô cho dashboard nhà trọ, trước khi map sang response.
type DashboardData struct {
	TotalRooms       int
	OccupiedRooms    int
	VacantRooms      int
	MaintenanceRooms int
	// Kỳ thanh toán đang mở (nil nếu không có)
	OpenPeriodID     *string
	OpenPeriodFrom   *string
	OpenPeriodTo     *string
	OpenPeriodStatus *string
	// Hóa đơn quá hạn
	OverdueCount  int
	OverdueAmount int
	// Phòng chưa có chỉ số công tơ trong kỳ đang mở
	MissingRooms []struct{ ID, RoomNumber string }
}

// GetDashboard chạy 4 query tuần tự (không dùng transaction — read-only) để lấy dữ liệu dashboard.
func (r *Repository) GetDashboard(ctx context.Context, propertyID string) (*DashboardData, error) {
	data := &DashboardData{
		MissingRooms: make([]struct{ ID, RoomNumber string }, 0),
	}

	// 1. Thống kê số lượng phòng theo trạng thái
	err := r.db.QueryRow(ctx, `
		SELECT
		  COUNT(*) AS total_rooms,
		  COUNT(*) FILTER (WHERE rental_status = 'OCCUPIED') AS occupied,
		  COUNT(*) FILTER (WHERE rental_status = 'VACANT') AS vacant,
		  COUNT(*) FILTER (WHERE rental_status = 'MAINTENANCE') AS maintenance
		FROM rooms WHERE property_id = $1::uuid`, propertyID).
		Scan(&data.TotalRooms, &data.OccupiedRooms, &data.VacantRooms, &data.MaintenanceRooms)
	if err != nil {
		return nil, err
	}

	// 2. Kỳ thanh toán đang mở (có thể không tồn tại)
	var periodID, periodFrom, periodTo, periodStatus string
	err = r.db.QueryRow(ctx, `
		SELECT id, period_from, period_to, status
		FROM billing_periods
		WHERE property_id = $1::uuid AND status = 'OPEN'
		ORDER BY period_from DESC LIMIT 1`, propertyID).
		Scan(&periodID, &periodFrom, &periodTo, &periodStatus)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	if err == nil {
		data.OpenPeriodID = &periodID
		data.OpenPeriodFrom = &periodFrom
		data.OpenPeriodTo = &periodTo
		data.OpenPeriodStatus = &periodStatus
	}

	// 3. Hóa đơn quá hạn (ISSUED/PARTIAL, due_date < hôm nay)
	var overdueAmount int64
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(remaining_amount::bigint), 0)
		FROM invoices i
		JOIN rooms r ON r.id = i.room_id
		WHERE r.property_id = $1::uuid
		  AND i.status IN ('ISSUED','PARTIAL')
		  AND i.due_date IS NOT NULL
		  AND i.due_date < CURRENT_DATE`, propertyID).
		Scan(&data.OverdueCount, &overdueAmount)
	if err != nil {
		return nil, err
	}
	data.OverdueAmount = int(overdueAmount)

	// 4. Phòng chưa có chỉ số công tơ trong kỳ đang mở — bỏ qua nếu không có kỳ mở
	if data.OpenPeriodID != nil {
		rows, err := r.db.Query(ctx, `
			SELECT r.id, r.room_number
			FROM rooms r
			WHERE r.property_id = $1::uuid
			  AND r.rental_status = 'OCCUPIED'
			  AND NOT EXISTS (
			    SELECT 1 FROM meter_readings mr
			    WHERE mr.room_id = r.id
			      AND mr.billing_period_id = $2::uuid
			  )
			ORDER BY r.room_number`, propertyID, *data.OpenPeriodID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var room struct{ ID, RoomNumber string }
			if err := rows.Scan(&room.ID, &room.RoomNumber); err != nil {
				return nil, err
			}
			data.MissingRooms = append(data.MissingRooms, room)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	return data, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdatePropertyReq) (*Property, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE properties SET
		   name                    = COALESCE($2, name),
		   address                 = COALESCE($3, address),
		   electric_unit_price     = COALESCE($4, electric_unit_price),
		   water_unit_price_meter  = COALESCE($5, water_unit_price_meter),
		   water_unit_price_person = COALESCE($6, water_unit_price_person),
		   bank_bin                = COALESCE($7, bank_bin),
		   bank_account_number     = COALESCE($8, bank_account_number),
		   bank_account_name       = COALESCE($9, bank_account_name),
		   updated_at              = NOW()
		 WHERE id = $1::uuid
		 RETURNING id, owner_account_id, name, address, electric_unit_price,
		           water_unit_price_meter, water_unit_price_person,
		           bank_bin, bank_account_number, bank_account_name, created_at, updated_at`,
		id, req.Name, req.Address, req.ElectricUnitPrice, req.WaterUnitPriceMeter, req.WaterUnitPricePerson,
		req.BankBin, req.BankAccountNumber, req.BankAccountName)

	var p Property
	if err := row.Scan(&p.ID, &p.OwnerAccountID, &p.Name, &p.Address,
		&p.ElectricUnitPrice, &p.WaterUnitPriceMeter, &p.WaterUnitPricePerson,
		&p.BankBin, &p.BankAccountNumber, &p.BankAccountName,
		&p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}
