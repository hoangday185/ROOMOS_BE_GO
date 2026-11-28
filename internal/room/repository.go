package room

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Room struct {
	ID                  pgtype.UUID
	PropertyID          pgtype.UUID
	RoomNumber          string
	Floor               *int
	RoomType            *string
	BaseRentPrice       int
	Area                float64
	MaxOccupants        int
	RentalStatus        string
	IsUnderMaintenance  bool
	DisplayOrder        *int
	Note                *string
	CreatedAt           pgtype.Timestamptz
	UpdatedAt           pgtype.Timestamptz
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListByProperty(ctx context.Context, propertyID string) ([]Room, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, property_id, room_number, floor, room_type, base_rent_price, area,
		        max_occupants, rental_status, is_under_maintenance, display_order, note,
		        created_at, updated_at
		 FROM rooms WHERE property_id = $1::uuid
		 ORDER BY floor NULLS LAST, display_order NULLS LAST, room_number`, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Room
	for rows.Next() {
		var rm Room
		if err := rows.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor, &rm.RoomType,
			&rm.BaseRentPrice, &rm.Area, &rm.MaxOccupants, &rm.RentalStatus,
			&rm.IsUnderMaintenance, &rm.DisplayOrder, &rm.Note,
			&rm.CreatedAt, &rm.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, rm)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Room, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, property_id, room_number, floor, room_type, base_rent_price, area,
		        max_occupants, rental_status, is_under_maintenance, display_order, note,
		        created_at, updated_at
		 FROM rooms WHERE id = $1::uuid LIMIT 1`, id)

	var rm Room
	if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor, &rm.RoomType,
		&rm.BaseRentPrice, &rm.Area, &rm.MaxOccupants, &rm.RentalStatus,
		&rm.IsUnderMaintenance, &rm.DisplayOrder, &rm.Note,
		&rm.CreatedAt, &rm.UpdatedAt); err != nil {
		return nil, err
	}
	return &rm, nil
}

func (r *Repository) Create(ctx context.Context, req CreateRoomReq) (*Room, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO rooms (property_id, room_number, floor, room_type, base_rent_price, area, max_occupants)
		 VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		 RETURNING id, property_id, room_number, floor, room_type, base_rent_price, area,
		           max_occupants, rental_status, is_under_maintenance, display_order, note,
		           created_at, updated_at`,
		req.PropertyID, req.RoomNumber, req.Floor, req.RoomType,
		req.BaseRentPrice, req.Area, req.MaxOccupants)

	var rm Room
	if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor, &rm.RoomType,
		&rm.BaseRentPrice, &rm.Area, &rm.MaxOccupants, &rm.RentalStatus,
		&rm.IsUnderMaintenance, &rm.DisplayOrder, &rm.Note,
		&rm.CreatedAt, &rm.UpdatedAt); err != nil {
		return nil, err
	}
	return &rm, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateRoomReq) (*Room, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE rooms SET
		  room_number      = COALESCE($2, room_number),
		  floor            = COALESCE($3, floor),
		  room_type        = COALESCE($4, room_type),
		  base_rent_price  = COALESCE($5, base_rent_price),
		  area             = COALESCE($6, area),
		  max_occupants    = COALESCE($7, max_occupants),
		  note             = COALESCE($8, note),
		  display_order    = COALESCE($9, display_order),
		  updated_at       = NOW()
		 WHERE id = $1::uuid
		 RETURNING id, property_id, room_number, floor, room_type, base_rent_price, area,
		           max_occupants, rental_status, is_under_maintenance, display_order, note,
		           created_at, updated_at`,
		id, req.RoomNumber, req.Floor, req.RoomType,
		req.BaseRentPrice, req.Area, req.MaxOccupants, req.Note, req.DisplayOrder)

	var rm Room
	if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor, &rm.RoomType,
		&rm.BaseRentPrice, &rm.Area, &rm.MaxOccupants, &rm.RentalStatus,
		&rm.IsUnderMaintenance, &rm.DisplayOrder, &rm.Note,
		&rm.CreatedAt, &rm.UpdatedAt); err != nil {
		return nil, err
	}
	return &rm, nil
}

func (r *Repository) SetMaintenance(ctx context.Context, id string, isMaintenance bool) (*Room, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE rooms SET is_under_maintenance = $2, updated_at = NOW()
		 WHERE id = $1::uuid
		 RETURNING id, property_id, room_number, floor, room_type, base_rent_price, area,
		           max_occupants, rental_status, is_under_maintenance, display_order, note,
		           created_at, updated_at`, id, isMaintenance)

	var rm Room
	if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor, &rm.RoomType,
		&rm.BaseRentPrice, &rm.Area, &rm.MaxOccupants, &rm.RentalStatus,
		&rm.IsUnderMaintenance, &rm.DisplayOrder, &rm.Note,
		&rm.CreatedAt, &rm.UpdatedAt); err != nil {
		return nil, err
	}
	return &rm, nil
}
