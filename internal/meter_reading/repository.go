package meter_reading

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MeterReading ánh xạ bảng meter_readings trong DB.
type MeterReading struct {
	ID                     pgtype.UUID
	RoomID                 pgtype.UUID
	ContractID             pgtype.UUID
	BillingPeriodID        pgtype.UUID
	UtilityType            string
	PreviousIndex          int
	CurrentIndex           int
	IsOpeningReading       bool
	MeterWasReplaced       bool
	IndexBeforeReplacement *int
	Consumption            int
	ReadingDate            string // date cột → chuỗi "YYYY-MM-DD"
	Note                   *string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectFields = `
	id, room_id, contract_id, billing_period_id, utility_type,
	previous_index, current_index, is_opening_reading,
	meter_was_replaced, index_before_replacement,
	consumption, reading_date, note`

func scanMR(row interface{ Scan(...interface{}) error }) (*MeterReading, error) {
	var mr MeterReading
	err := row.Scan(
		&mr.ID, &mr.RoomID, &mr.ContractID, &mr.BillingPeriodID, &mr.UtilityType,
		&mr.PreviousIndex, &mr.CurrentIndex, &mr.IsOpeningReading,
		&mr.MeterWasReplaced, &mr.IndexBeforeReplacement,
		&mr.Consumption, &mr.ReadingDate, &mr.Note,
	)
	return &mr, err
}

func (r *Repository) List(ctx context.Context, roomID, billingPeriodID string) ([]MeterReading, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+selectFields+`
		 FROM meter_readings
		 WHERE room_id = $1::uuid AND billing_period_id = $2::uuid
		 ORDER BY utility_type`, roomID, billingPeriodID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []MeterReading
	for rows.Next() {
		var mr MeterReading
		if err := rows.Scan(
			&mr.ID, &mr.RoomID, &mr.ContractID, &mr.BillingPeriodID, &mr.UtilityType,
			&mr.PreviousIndex, &mr.CurrentIndex, &mr.IsOpeningReading,
			&mr.MeterWasReplaced, &mr.IndexBeforeReplacement,
			&mr.Consumption, &mr.ReadingDate, &mr.Note,
		); err != nil {
			return nil, err
		}
		list = append(list, mr)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id string) (*MeterReading, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+selectFields+` FROM meter_readings WHERE id = $1::uuid LIMIT 1`, id)
	return scanMR(row)
}

// Upsert tạo mới hoặc cập nhật chỉ số công tơ cho cặp (room, period, utilityType).
func (r *Repository) Upsert(ctx context.Context, req CreateMeterReadingReq) (*MeterReading, error) {
	consumption := req.CurrentIndex - req.PreviousIndex
	if req.MeterWasReplaced && req.IndexBeforeReplacement != nil {
		consumption = (*req.IndexBeforeReplacement - req.PreviousIndex) + req.CurrentIndex
	}
	row := r.db.QueryRow(ctx,
		`INSERT INTO meter_readings
		 (room_id, contract_id, billing_period_id, utility_type,
		  previous_index, current_index, is_opening_reading,
		  meter_was_replaced, index_before_replacement,
		  consumption, reading_date, note)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 ON CONFLICT (room_id, billing_period_id, utility_type)
		 DO UPDATE SET
		   previous_index = EXCLUDED.previous_index,
		   current_index = EXCLUDED.current_index,
		   meter_was_replaced = EXCLUDED.meter_was_replaced,
		   index_before_replacement = EXCLUDED.index_before_replacement,
		   consumption = EXCLUDED.consumption,
		   reading_date = EXCLUDED.reading_date,
		   note = EXCLUDED.note
		 RETURNING `+selectFields,
		req.RoomID, req.ContractID, req.BillingPeriodID, req.UtilityType,
		req.PreviousIndex, req.CurrentIndex, req.IsOpeningReading,
		req.MeterWasReplaced, req.IndexBeforeReplacement,
		consumption, req.ReadingDate, req.Note,
	)
	return scanMR(row)
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateMeterReadingReq) (*MeterReading, error) {
	setClauses := []string{}
	args := []interface{}{id}
	argIdx := 2

	addField := func(col string, val interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, argIdx))
		args = append(args, val)
		argIdx++
	}

	if req.PreviousIndex != nil {
		addField("previous_index", *req.PreviousIndex)
	}
	if req.CurrentIndex != nil {
		addField("current_index", *req.CurrentIndex)
	}
	if req.MeterWasReplaced != nil {
		addField("meter_was_replaced", *req.MeterWasReplaced)
	}
	if req.IndexBeforeReplacement != nil {
		addField("index_before_replacement", *req.IndexBeforeReplacement)
	}
	if req.ReadingDate != nil {
		addField("reading_date", *req.ReadingDate)
	}
	if req.Note != nil {
		addField("note", *req.Note)
	}

	// Tính lại consumption nếu có thay đổi chỉ số
	setClauses = append(setClauses,
		`consumption = CASE WHEN meter_was_replaced AND index_before_replacement IS NOT NULL
		   THEN (index_before_replacement - previous_index) + current_index
		   ELSE current_index - previous_index END`)

	query := fmt.Sprintf(
		`UPDATE meter_readings SET %s WHERE id = $1::uuid RETURNING `+selectFields,
		strings.Join(setClauses, ", "),
	)
	row := r.db.QueryRow(ctx, query, args...)
	return scanMR(row)
}

// HasNextPeriodReading kiểm tra kỳ tiếp theo đã có chỉ số chưa (BR-MT-06).
func (r *Repository) HasNextPeriodReading(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM meter_readings mr2
		   JOIN billing_periods bp2 ON bp2.id = mr2.billing_period_id
		   JOIN meter_readings mr1 ON mr1.id = $1::uuid
		   JOIN billing_periods bp1 ON bp1.id = mr1.billing_period_id
		   WHERE mr2.room_id = mr1.room_id
		     AND mr2.utility_type = mr1.utility_type
		     AND (bp2.year > bp1.year OR (bp2.year = bp1.year AND bp2.month > bp1.month))
		 )`, id,
	).Scan(&exists)
	return exists, err
}
