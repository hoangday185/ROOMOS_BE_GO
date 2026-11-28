package service_item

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

func (s *Service) ListByProperty(ctx context.Context, propertyID string) ([]ServiceItemResp, error) {
	list, err := s.repo.ListByProperty(ctx, propertyID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách dịch vụ")
	}
	resp := make([]ServiceItemResp, len(list))
	for i, si := range list {
		resp[i] = toResp(si)
	}
	return resp, nil
}

func (s *Service) Create(ctx context.Context, req CreateServiceItemReq) (*ServiceItemResp, error) {
	si, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo dịch vụ")
	}
	resp := toResp(*si)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateServiceItemReq) (*ServiceItemResp, error) {
	si, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy dịch vụ")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật dịch vụ")
	}
	resp := toResp(*si)
	return &resp, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return apperror.New(apperror.ErrInternal, "Lỗi xóa dịch vụ")
	}
	return nil
}
