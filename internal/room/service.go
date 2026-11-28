package room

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

func (s *Service) ListByProperty(ctx context.Context, propertyID string) ([]RoomResp, error) {
	list, err := s.repo.ListByProperty(ctx, propertyID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách phòng")
	}
	resp := make([]RoomResp, len(list))
	for i, rm := range list {
		resp[i] = toResp(rm)
	}
	return resp, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*RoomResp, error) {
	rm, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy phòng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin phòng")
	}
	resp := toResp(*rm)
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, req CreateRoomReq) (*RoomResp, error) {
	rm, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo phòng")
	}
	resp := toResp(*rm)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRoomReq) (*RoomResp, error) {
	rm, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy phòng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật phòng")
	}
	resp := toResp(*rm)
	return &resp, nil
}

func (s *Service) SetMaintenance(ctx context.Context, id string, isMaintenance bool) (*RoomResp, error) {
	rm, err := s.repo.SetMaintenance(ctx, id, isMaintenance)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy phòng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật trạng thái bảo trì")
	}
	resp := toResp(*rm)
	return &resp, nil
}
