package person

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/roomos/api/pkg/apperror"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListByProperty(ctx context.Context, propertyID, phone, idCardNumber string) ([]PersonResp, error) {
	list, err := s.repo.ListByProperty(ctx, propertyID, phone, idCardNumber)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách nhân khẩu")
	}
	resp := make([]PersonResp, len(list))
	for i, p := range list {
		resp[i] = toResp(p)
	}
	return resp, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*PersonResp, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhân khẩu")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin nhân khẩu")
	}
	resp := toResp(*p)
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, req CreatePersonReq) (*PersonResp, error) {
	p, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo hồ sơ nhân khẩu")
	}
	resp := toResp(*p)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdatePersonReq) (*PersonResp, error) {
	p, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhân khẩu")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật thông tin nhân khẩu")
	}
	resp := toResp(*p)
	return &resp, nil
}
