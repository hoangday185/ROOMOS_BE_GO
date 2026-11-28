package service_item

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ServiceItem ánh xạ bảng service_items trong DB.
type ServiceItem struct {
	ID           pgtype.UUID
	PropertyID   pgtype.UUID
	Name         string
	DefaultPrice int
	ChargeType   string
	IsActive     bool
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectFields = `id, property_id, name, default_price, charge_type, is_active`

func scan(row interface{ Scan(...interface{}) error }) (*ServiceItem, error) {
	var s ServiceItem
	err := row.Scan(&s.ID, &s.PropertyID, &s.Name, &s.DefaultPrice, &s.ChargeType, &s.IsActive)
	return &s, err
}

func (r *Repository) ListByProperty(ctx context.Context, propertyID string) ([]ServiceItem, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+selectFields+`
		 FROM service_items WHERE property_id = $1::uuid
		 ORDER BY name`, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ServiceItem
	for rows.Next() {
		var s ServiceItem
		if err := rows.Scan(&s.ID, &s.PropertyID, &s.Name, &s.DefaultPrice, &s.ChargeType, &s.IsActive); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *Repository) Create(ctx context.Context, req CreateServiceItemReq) (*ServiceItem, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO service_items (property_id, name, default_price, charge_type)
		 VALUES ($1::uuid, $2, $3, $4)
		 RETURNING `+selectFields,
		req.PropertyID, req.Name, req.DefaultPrice, req.ChargeType,
	)
	return scan(row)
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateServiceItemReq) (*ServiceItem, error) {
	setClauses := []string{}
	args := []interface{}{id}
	argIdx := 2

	addField := func(col string, val interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, argIdx))
		args = append(args, val)
		argIdx++
	}

	if req.Name != nil {
		addField("name", *req.Name)
	}
	if req.DefaultPrice != nil {
		addField("default_price", *req.DefaultPrice)
	}
	if req.ChargeType != nil {
		addField("charge_type", *req.ChargeType)
	}
	if req.IsActive != nil {
		addField("is_active", *req.IsActive)
	}

	if len(setClauses) == 0 {
		row := r.db.QueryRow(ctx, `SELECT `+selectFields+` FROM service_items WHERE id = $1::uuid`, id)
		return scan(row)
	}

	query := fmt.Sprintf(
		`UPDATE service_items SET %s WHERE id = $1::uuid RETURNING `+selectFields,
		strings.Join(setClauses, ", "),
	)
	row := r.db.QueryRow(ctx, query, args...)
	return scan(row)
}

// SoftDelete đặt is_active = false thay vì xóa vật lý.
func (r *Repository) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE service_items SET is_active = false WHERE id = $1::uuid`, id)
	return err
}
