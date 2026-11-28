package meter_reading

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

func (s *Service) List(ctx context.Context, roomID, billingPeriodID string) ([]MeterReadingResp, error) {
	list, err := s.repo.List(ctx, roomID, billingPeriodID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách chỉ số công tơ")
	}
	resp := make([]MeterReadingResp, len(list))
	for i, mr := range list {
		resp[i] = toResp(mr)
	}
	return resp, nil
}

func (s *Service) Upsert(ctx context.Context, req CreateMeterReadingReq) (*MeterReadingResp, error) {
	mr, err := s.repo.Upsert(ctx, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể lưu chỉ số công tơ")
	}
	resp := toResp(*mr)
	return &resp, nil
}

// Update cập nhật chỉ số công tơ. BR-MT-06: không được sửa nếu kỳ tiếp theo đã ghi chỉ số.
func (s *Service) Update(ctx context.Context, id string, req UpdateMeterReadingReq) (*MeterReadingResp, error) {
	hasNext, err := s.repo.HasNextPeriodReading(ctx, id)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra dữ liệu công tơ")
	}
	if hasNext {
		return nil, apperror.New(apperror.ErrConflict,
			"Không thể sửa chỉ số kỳ này vì kỳ tiếp theo đã được ghi chỉ số. Sửa sẽ làm sai toàn bộ chuỗi kỳ sau (BR-MT-06)")
	}
	mr, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy chỉ số công tơ")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật chỉ số công tơ")
	}
	resp := toResp(*mr)
	return &resp, nil
}
