package contract

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Contract struct {
	ID                           pgtype.UUID
	PropertyID                   pgtype.UUID
	RoomID                       pgtype.UUID
	ContractCode                 string
	StartDate                    string // date → "YYYY-MM-DD"
	ActualEndDate                *string
	RentPrice                    int
	DepositAmount                int
	WaterBillingMode             string
	BillingOccupantCountOverride *int
	ElectricUnitPriceOverride    *int
	WaterUnitPriceOverride       *int
	Status                       string
}

// ContractOccupant — KHÔNG BAO GIỜ xóa, chỉ điền ActualEndDate.
type ContractOccupant struct {
	ID                           pgtype.UUID
	ContractID                   pgtype.UUID
	PersonID                     pgtype.UUID
	Role                         string
	RelationshipToRepresentative *string
	MoveInDate                   string // date → "YYYY-MM-DD"
	MoveOutDate                  *string
	IsCountedForBilling          bool
	TempResidenceStatus          string
	TempResidenceFrom            *string
	TempResidenceTo              *string
	TempResidenceNote            *string
}

type ContractService struct {
	ID            pgtype.UUID
	ContractID    pgtype.UUID
	ServiceItemID pgtype.UUID
	UnitPrice     int
	Quantity      int
	EffectiveFrom string // date → "YYYY-MM-DD"
	EffectiveTo   *string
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

func genContractCode() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now()
	suffix := make([]byte, 4)
	for i := range suffix {
		suffix[i] = chars[r.Intn(len(chars))]
	}
	return fmt.Sprintf("HD-%d%02d-%s", now.Year(), now.Month(), string(suffix))
}

// ContractWithRoom gộp Contract với room_number để dùng trong List endpoint.
type ContractWithRoom struct {
	Contract
	RoomNumber string
}

// --- Contract ---

const contractFields = `
	id, property_id, room_id, contract_code, start_date, actual_end_date,
	rent_price, deposit_amount, water_billing_mode, billing_occupant_count_override,
	electric_unit_price_override, water_unit_price_override, status`

func scanContract(row interface{ Scan(...interface{}) error }) (*Contract, error) {
	var c Contract
	err := row.Scan(
		&c.ID, &c.PropertyID, &c.RoomID, &c.ContractCode, &c.StartDate, &c.ActualEndDate,
		&c.RentPrice, &c.DepositAmount, &c.WaterBillingMode, &c.BillingOccupantCountOverride,
		&c.ElectricUnitPriceOverride, &c.WaterUnitPriceOverride, &c.Status,
	)
	return &c, err
}

func (r *Repository) Create(ctx context.Context, req CreateContractReq) (*Contract, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO contracts
		 (property_id, room_id, contract_code, start_date, rent_price, deposit_amount,
		  water_billing_mode, billing_occupant_count_override,
		  electric_unit_price_override, water_unit_price_override)
		 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING `+contractFields,
		req.PropertyID, req.RoomID, genContractCode(), req.StartDate,
		req.RentPrice, req.DepositAmount, req.WaterBillingMode,
		req.BillingOccupantCountOverride, req.ElectricUnitPriceOverride, req.WaterUnitPriceOverride,
	)
	return scanContract(row)
}

// CreateFull tạo hợp đồng, occupants, opening meter readings, contract services
// và cập nhật rental_status = OCCUPIED cho phòng — tất cả trong 1 transaction (BRD F-04).
func (r *Repository) CreateFull(ctx context.Context, req CreateContractReq) (*Contract, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// 1. INSERT contract
	row := tx.QueryRow(ctx,
		`INSERT INTO contracts
		 (property_id, room_id, contract_code, start_date, rent_price, deposit_amount,
		  water_billing_mode, billing_occupant_count_override,
		  electric_unit_price_override, water_unit_price_override)
		 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING `+contractFields,
		req.PropertyID, req.RoomID, genContractCode(), req.StartDate,
		req.RentPrice, req.DepositAmount, req.WaterBillingMode,
		req.BillingOccupantCountOverride, req.ElectricUnitPriceOverride, req.WaterUnitPriceOverride,
	)
	c, err := scanContract(row)
	if err != nil {
		return nil, err
	}
	contractID := uuidStr(c.ID.Bytes)

	// 2. INSERT contract_occupants
	for _, occ := range req.Occupants {
		isCounted := true
		if occ.IsCountedForBilling != nil {
			isCounted = *occ.IsCountedForBilling
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO contract_occupants
			 (contract_id, person_id, role, relationship_to_representative,
			  move_in_date, move_out_date, is_counted_for_billing)
			 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7)`,
			contractID, occ.PersonID, occ.Role, occ.RelationshipToRepresentative,
			occ.MoveInDate, occ.MoveOutDate, isCounted,
		)
		if err != nil {
			return nil, err
		}
	}

	// 3. INSERT opening meter readings (is_opening_reading=true, previous_index=0, consumption=currentIndex)
	for _, mr := range req.OpeningReadings {
		_, err := tx.Exec(ctx,
			`INSERT INTO meter_readings
			 (room_id, contract_id, billing_period_id, utility_type,
			  previous_index, current_index, is_opening_reading,
			  meter_was_replaced, index_before_replacement,
			  consumption, reading_date, note)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 0, $5, true, false, NULL, $5, $6, NULL)`,
			req.RoomID, contractID, mr.BillingPeriodID, mr.UtilityType,
			mr.CurrentIndex, mr.ReadingDate,
		)
		if err != nil {
			return nil, err
		}
	}

	// 4. INSERT contract_services
	for _, svc := range req.Services {
		_, err := tx.Exec(ctx,
			`INSERT INTO contract_services (contract_id, service_item_id, unit_price, quantity, effective_from, effective_to)
			 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)`,
			contractID, svc.ServiceItemID, svc.UnitPrice, svc.Quantity, svc.EffectiveFrom, svc.EffectiveTo,
		)
		if err != nil {
			return nil, err
		}
	}

	// 5. UPDATE rooms SET rental_status = 'OCCUPIED'
	_, err = tx.Exec(ctx,
		`UPDATE rooms SET rental_status = 'OCCUPIED' WHERE id = $1::uuid`,
		req.RoomID,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Contract, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+contractFields+` FROM contracts WHERE id = $1::uuid LIMIT 1`, id)
	return scanContract(row)
}

// List lấy danh sách hợp đồng theo propertyID, có thể lọc thêm theo status.
// JOIN với bảng rooms để lấy room_number phục vụ hiển thị.
func (r *Repository) List(ctx context.Context, propertyID, status string) ([]ContractWithRoom, error) {
	var args []interface{}
	args = append(args, propertyID)

	whereClause := "contracts.property_id = $1::uuid"
	if status != "" {
		args = append(args, status)
		whereClause += " AND contracts.status = $2"
	}

	query := `SELECT contracts.id, contracts.property_id, contracts.room_id,
		contracts.contract_code, contracts.start_date, contracts.actual_end_date,
		contracts.rent_price, contracts.deposit_amount, contracts.water_billing_mode,
		contracts.billing_occupant_count_override, contracts.electric_unit_price_override,
		contracts.water_unit_price_override, contracts.status,
		rooms.room_number
		FROM contracts
		JOIN rooms ON rooms.id = contracts.room_id
		WHERE ` + whereClause + `
		ORDER BY contracts.start_date DESC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ContractWithRoom
	for rows.Next() {
		var cwr ContractWithRoom
		err := rows.Scan(
			&cwr.ID, &cwr.PropertyID, &cwr.RoomID,
			&cwr.ContractCode, &cwr.StartDate, &cwr.ActualEndDate,
			&cwr.RentPrice, &cwr.DepositAmount, &cwr.WaterBillingMode,
			&cwr.BillingOccupantCountOverride, &cwr.ElectricUnitPriceOverride,
			&cwr.WaterUnitPriceOverride, &cwr.Status,
			&cwr.RoomNumber,
		)
		if err != nil {
			return nil, err
		}
		list = append(list, cwr)
	}
	return list, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateContractReq) (*Contract, error) {
	setClauses := []string{}
	args := []interface{}{id}
	argIdx := 2

	addField := func(col string, val interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, argIdx))
		args = append(args, val)
		argIdx++
	}

	if req.RentPrice != nil {
		addField("rent_price", *req.RentPrice)
	}
	if req.DepositAmount != nil {
		addField("deposit_amount", *req.DepositAmount)
	}
	if req.WaterBillingMode != nil {
		addField("water_billing_mode", *req.WaterBillingMode)
	}
	if req.BillingOccupantCountOverride != nil {
		addField("billing_occupant_count_override", *req.BillingOccupantCountOverride)
	}
	if req.ElectricUnitPriceOverride != nil {
		addField("electric_unit_price_override", *req.ElectricUnitPriceOverride)
	}
	if req.WaterUnitPriceOverride != nil {
		addField("water_unit_price_override", *req.WaterUnitPriceOverride)
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	query := fmt.Sprintf(
		`UPDATE contracts SET %s WHERE id = $1::uuid RETURNING `+contractFields,
		strings.Join(setClauses, ", "),
	)
	row := r.db.QueryRow(ctx, query, args...)
	return scanContract(row)
}

// Terminate đặt trạng thái ENDED và điền actual_end_date.
func (r *Repository) Terminate(ctx context.Context, id string, req TerminateContractReq) (*Contract, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE contracts SET status = 'ENDED', actual_end_date = $2
		 WHERE id = $1::uuid AND status = 'ACTIVE'
		 RETURNING `+contractFields,
		id, req.ActualEndDate,
	)
	return scanContract(row)
}

// --- Occupant ---

const occupantFields = `
	id, contract_id, person_id, role, relationship_to_representative,
	move_in_date, move_out_date, is_counted_for_billing,
	temp_residence_status, temp_residence_from, temp_residence_to, temp_residence_note`

func scanOccupant(row interface{ Scan(...interface{}) error }) (*ContractOccupant, error) {
	var o ContractOccupant
	err := row.Scan(
		&o.ID, &o.ContractID, &o.PersonID, &o.Role, &o.RelationshipToRepresentative,
		&o.MoveInDate, &o.MoveOutDate, &o.IsCountedForBilling,
		&o.TempResidenceStatus, &o.TempResidenceFrom, &o.TempResidenceTo, &o.TempResidenceNote,
	)
	return &o, err
}

func (r *Repository) ListOccupants(ctx context.Context, contractID string) ([]ContractOccupant, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+occupantFields+` FROM contract_occupants WHERE contract_id = $1::uuid ORDER BY move_in_date`,
		contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ContractOccupant
	for rows.Next() {
		o, err := scanOccupant(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *o)
	}
	return list, rows.Err()
}

func (r *Repository) AddOccupant(ctx context.Context, contractID string, req CreateOccupantReq) (*ContractOccupant, error) {
	isCounted := true
	if req.IsCountedForBilling != nil {
		isCounted = *req.IsCountedForBilling
	}
	row := r.db.QueryRow(ctx,
		`INSERT INTO contract_occupants
		 (contract_id, person_id, role, relationship_to_representative,
		  move_in_date, move_out_date, is_counted_for_billing)
		 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7)
		 RETURNING `+occupantFields,
		contractID, req.PersonID, req.Role, req.RelationshipToRepresentative,
		req.MoveInDate, req.MoveOutDate, isCounted,
	)
	return scanOccupant(row)
}

// UpdateOccupant cập nhật move_out_date hoặc role — KHÔNG xóa bản ghi.
func (r *Repository) UpdateOccupant(ctx context.Context, occupantID string, req UpdateOccupantReq) (*ContractOccupant, error) {
	setClauses := []string{}
	args := []interface{}{occupantID}
	argIdx := 2

	if req.Role != nil {
		setClauses = append(setClauses, fmt.Sprintf("role = $%d", argIdx))
		args = append(args, *req.Role)
		argIdx++
	}
	if req.MoveOutDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("move_out_date = $%d", argIdx))
		args = append(args, *req.MoveOutDate)
		argIdx++
	}

	if len(setClauses) == 0 {
		row := r.db.QueryRow(ctx, `SELECT `+occupantFields+` FROM contract_occupants WHERE id = $1::uuid`, occupantID)
		return scanOccupant(row)
	}

	query := fmt.Sprintf(
		`UPDATE contract_occupants SET %s WHERE id = $1::uuid RETURNING `+occupantFields,
		strings.Join(setClauses, ", "),
	)
	row := r.db.QueryRow(ctx, query, args...)
	return scanOccupant(row)
}

// UpdateTempResidence cập nhật các trường khai báo tạm trú cho một nhân khẩu.
func (r *Repository) UpdateTempResidence(ctx context.Context, occupantID string, req UpdateTempResidenceReq) (*ContractOccupant, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE contract_occupants
		 SET temp_residence_status = $2,
		     temp_residence_from   = $3,
		     temp_residence_to     = $4,
		     temp_residence_note   = $5
		 WHERE id = $1::uuid
		 RETURNING `+occupantFields,
		occupantID,
		req.TempResidenceStatus,
		req.TempResidenceFrom,
		req.TempResidenceTo,
		req.TempResidenceNote,
	)
	return scanOccupant(row)
}

// SetAllOccupantsMoveOut điền move_out_date cho tất cả occupants còn active khi terminate.
func (r *Repository) SetAllOccupantsMoveOut(ctx context.Context, contractID, moveOutDate string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE contract_occupants SET move_out_date = $2
		 WHERE contract_id = $1::uuid AND move_out_date IS NULL`,
		contractID, moveOutDate)
	return err
}

// GetOccupantByID lấy một occupant theo id — dùng để check BR-OC-05.
func (r *Repository) GetOccupantByID(ctx context.Context, occupantID string) (*ContractOccupant, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+occupantFields+` FROM contract_occupants WHERE id = $1::uuid LIMIT 1`, occupantID)
	return scanOccupant(row)
}

// HasActiveOccupancyElsewhere kiểm tra person đang ở phòng khác (BR-OC-01).
func (r *Repository) HasActiveOccupancyElsewhere(ctx context.Context, personID, excludeContractID string) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM contract_occupants
		 WHERE person_id = $1::uuid AND move_out_date IS NULL AND contract_id != $2::uuid`,
		personID, excludeContractID).Scan(&count)
	return count > 0, err
}

func countRepresentatives(occupants []CreateOccupantReq) int {
	count := 0
	for _, o := range occupants {
		if o.Role == "REPRESENTATIVE" {
			count++
		}
	}
	return count
}

// --- ContractService ---

const csFields = `id, contract_id, service_item_id, unit_price, quantity, effective_from, effective_to`

func scanCS(row interface{ Scan(...interface{}) error }) (*ContractService, error) {
	var s ContractService
	err := row.Scan(&s.ID, &s.ContractID, &s.ServiceItemID, &s.UnitPrice, &s.Quantity,
		&s.EffectiveFrom, &s.EffectiveTo)
	return &s, err
}

func (r *Repository) ListServices(ctx context.Context, contractID string) ([]ContractService, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+csFields+` FROM contract_services WHERE contract_id = $1::uuid ORDER BY effective_from`,
		contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ContractService
	for rows.Next() {
		s, err := scanCS(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, rows.Err()
}

func (r *Repository) AddService(ctx context.Context, contractID string, req CreateContractServiceReq) (*ContractService, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO contract_services (contract_id, service_item_id, unit_price, quantity, effective_from, effective_to)
		 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)
		 RETURNING `+csFields,
		contractID, req.ServiceItemID, req.UnitPrice, req.Quantity, req.EffectiveFrom, req.EffectiveTo,
	)
	return scanCS(row)
}

// CloseService đặt effective_to — kết thúc dịch vụ trong hợp đồng.
func (r *Repository) CloseService(ctx context.Context, serviceID string, req CloseContractServiceReq) (*ContractService, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE contract_services SET effective_to = $2 WHERE id = $1::uuid RETURNING `+csFields,
		serviceID, req.EffectiveTo,
	)
	return scanCS(row)
}
