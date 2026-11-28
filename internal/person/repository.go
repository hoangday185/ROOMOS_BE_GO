package person

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Person là struct ánh xạ bảng persons trong DB.
type Person struct {
	ID               pgtype.UUID
	PropertyID       pgtype.UUID
	FullName         string
	DateOfBirth      *string // date cột → chuỗi "YYYY-MM-DD"
	Gender           string
	IDCardNumber     *string
	Phone            *string
	IDCardIssueDate  *string // date cột → chuỗi "YYYY-MM-DD"
	IDCardIssuePlace *string
	PermanentAddress *string
	Hometown         *string
	Nationality      *string
	Ethnicity        *string
	Occupation       *string
	Workplace        *string
	IDCardFrontImage *string
	IDCardBackImage  *string
	Note             *string
	CreatedAt        pgtype.Timestamptz
	UpdatedAt        pgtype.Timestamptz
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectFields = `
	id, property_id, full_name, date_of_birth, gender,
	id_card_number, phone, id_card_issue_date, id_card_issue_place,
	permanent_address, hometown, nationality, ethnicity, occupation, workplace,
	id_card_front_image, id_card_back_image, note,
	created_at, updated_at`

func (r *Repository) scanPerson(row interface {
	Scan(...interface{}) error
}) (*Person, error) {
	var p Person
	err := row.Scan(
		&p.ID, &p.PropertyID, &p.FullName, &p.DateOfBirth, &p.Gender,
		&p.IDCardNumber, &p.Phone, &p.IDCardIssueDate, &p.IDCardIssuePlace,
		&p.PermanentAddress, &p.Hometown, &p.Nationality, &p.Ethnicity,
		&p.Occupation, &p.Workplace,
		&p.IDCardFrontImage, &p.IDCardBackImage, &p.Note,
		&p.CreatedAt, &p.UpdatedAt,
	)
	return &p, err
}

func (r *Repository) ListByProperty(ctx context.Context, propertyID, phone, idCardNumber string) ([]Person, error) {
	query := `SELECT` + selectFields + `
		 FROM persons WHERE property_id = $1::uuid`
	args := []interface{}{propertyID}

	if phone != "" {
		args = append(args, phone)
		query += fmt.Sprintf(" AND phone = $%d", len(args))
	}
	if idCardNumber != "" {
		args = append(args, idCardNumber)
		query += fmt.Sprintf(" AND id_card_number = $%d", len(args))
	}
	query += " ORDER BY full_name"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(
			&p.ID, &p.PropertyID, &p.FullName, &p.DateOfBirth, &p.Gender,
			&p.IDCardNumber, &p.Phone, &p.IDCardIssueDate, &p.IDCardIssuePlace,
			&p.PermanentAddress, &p.Hometown, &p.Nationality, &p.Ethnicity,
			&p.Occupation, &p.Workplace,
			&p.IDCardFrontImage, &p.IDCardBackImage, &p.Note,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Person, error) {
	row := r.db.QueryRow(ctx,
		`SELECT`+selectFields+`
		 FROM persons WHERE id = $1::uuid LIMIT 1`, id)
	return r.scanPerson(row)
}

func (r *Repository) Create(ctx context.Context, req CreatePersonReq) (*Person, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO persons
		 (property_id, full_name, date_of_birth, gender,
		  id_card_number, phone, id_card_issue_date, id_card_issue_place,
		  permanent_address, hometown, nationality, ethnicity,
		  occupation, workplace,
		  id_card_front_image, id_card_back_image, note)
		 VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		 RETURNING`+selectFields,
		req.PropertyID, req.FullName, req.DateOfBirth, req.Gender,
		req.IDCardNumber, req.Phone, req.IDCardIssueDate, req.IDCardIssuePlace,
		req.PermanentAddress, req.Hometown, req.Nationality, req.Ethnicity,
		req.Occupation, req.Workplace,
		req.IDCardFrontImage, req.IDCardBackImage, req.Note,
	)
	return r.scanPerson(row)
}

func (r *Repository) Update(ctx context.Context, id string, req UpdatePersonReq) (*Person, error) {
	// Xây SET clause động — chỉ cập nhật các field được truyền vào
	setClauses := []string{}
	args := []interface{}{id}
	argIdx := 2

	addField := func(col string, val interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, argIdx))
		args = append(args, val)
		argIdx++
	}

	if req.FullName != nil {
		addField("full_name", *req.FullName)
	}
	if req.DateOfBirth != nil {
		addField("date_of_birth", *req.DateOfBirth)
	}
	if req.Gender != nil {
		addField("gender", *req.Gender)
	}
	if req.IDCardNumber != nil {
		addField("id_card_number", *req.IDCardNumber)
	}
	if req.Phone != nil {
		addField("phone", *req.Phone)
	}
	if req.IDCardIssueDate != nil {
		addField("id_card_issue_date", *req.IDCardIssueDate)
	}
	if req.IDCardIssuePlace != nil {
		addField("id_card_issue_place", *req.IDCardIssuePlace)
	}
	if req.PermanentAddress != nil {
		addField("permanent_address", *req.PermanentAddress)
	}
	if req.Hometown != nil {
		addField("hometown", *req.Hometown)
	}
	if req.Nationality != nil {
		addField("nationality", *req.Nationality)
	}
	if req.Ethnicity != nil {
		addField("ethnicity", *req.Ethnicity)
	}
	if req.Occupation != nil {
		addField("occupation", *req.Occupation)
	}
	if req.Workplace != nil {
		addField("workplace", *req.Workplace)
	}
	if req.IDCardFrontImage != nil {
		addField("id_card_front_image", *req.IDCardFrontImage)
	}
	if req.IDCardBackImage != nil {
		addField("id_card_back_image", *req.IDCardBackImage)
	}
	if req.Note != nil {
		addField("note", *req.Note)
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	query := fmt.Sprintf(
		`UPDATE persons SET %s WHERE id = $1::uuid RETURNING`+selectFields,
		strings.Join(setClauses, ", "),
	)
	row := r.db.QueryRow(ctx, query, args...)
	return r.scanPerson(row)
}
