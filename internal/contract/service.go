package contract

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

func (s *Service) List(ctx context.Context, propertyID, status string) ([]ContractListResp, error) {
	list, err := s.repo.List(ctx, propertyID, status)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách hợp đồng")
	}
	resp := make([]ContractListResp, len(list))
	for i, cwr := range list {
		resp[i] = toContractListResp(cwr)
	}
	return resp, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*ContractResp, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hợp đồng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin hợp đồng")
	}
	resp := toContractResp(*c)
	return &resp, nil
}

func (s *Service) ListOccupants(ctx context.Context, contractID string) ([]OccupantResp, error) {
	list, err := s.repo.ListOccupants(ctx, contractID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách nhân khẩu")
	}
	resp := make([]OccupantResp, len(list))
	for i, o := range list {
		resp[i] = toOccupantResp(o)
	}
	return resp, nil
}

func (s *Service) ListServices(ctx context.Context, contractID string) ([]ContractServiceResp, error) {
	list, err := s.repo.ListServices(ctx, contractID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách dịch vụ hợp đồng")
	}
	resp := make([]ContractServiceResp, len(list))
	for i, cs := range list {
		resp[i] = toCSResp(cs)
	}
	return resp, nil
}

// Create tạo hợp đồng kèm occupants, opening meter readings, contract services
// và cập nhật rental_status phòng thành OCCUPIED — tất cả atomic trong 1 transaction (BRD F-04).
func (s *Service) Create(ctx context.Context, req CreateContractReq) (*ContractResp, error) {
	if countRepresentatives(req.Occupants) == 0 {
		return nil, apperror.New(apperror.ErrBadRequest,
			"Hợp đồng phải có ít nhất một người đại diện (role = REPRESENTATIVE)")
	}
	c, err := s.repo.CreateFull(ctx, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo hợp đồng")
	}
	resp := toContractResp(*c)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateContractReq) (*ContractResp, error) {
	c, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hợp đồng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật hợp đồng")
	}
	resp := toContractResp(*c)
	return &resp, nil
}

func (s *Service) Terminate(ctx context.Context, id string, req TerminateContractReq) (*ContractResp, error) {
	c, err := s.repo.Terminate(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hợp đồng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi chấm dứt hợp đồng")
	}
	if err := s.repo.SetAllOccupantsMoveOut(ctx, id, req.ActualEndDate); err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật ngày rời phòng cho nhân khẩu")
	}
	resp := toContractResp(*c)
	return &resp, nil
}

// AddOccupant thêm nhân khẩu. BR-OC-01: một người không được đang ở hai phòng cùng lúc.
func (s *Service) AddOccupant(ctx context.Context, contractID string, req CreateOccupantReq) (*OccupantResp, error) {
	if req.MoveOutDate == nil {
		elsewhere, err := s.repo.HasActiveOccupancyElsewhere(ctx, req.PersonID, contractID)
		if err != nil {
			return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra nhân khẩu")
		}
		if elsewhere {
			return nil, apperror.New(apperror.ErrConflict,
				"Người này đang ở một phòng khác trong hệ thống. Phải đánh dấu rời phòng cũ trước (BR-OC-01)")
		}
	}
	o, err := s.repo.AddOccupant(ctx, contractID, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể thêm nhân khẩu vào hợp đồng")
	}
	resp := toOccupantResp(*o)
	return &resp, nil
}

// UpdateOccupant cập nhật nhân khẩu. BR-OC-05: không đánh dấu rời đi cho người đại diện khi hợp đồng còn ACTIVE.
func (s *Service) UpdateOccupant(ctx context.Context, occupantID string, req UpdateOccupantReq) (*OccupantResp, error) {
	if req.MoveOutDate != nil {
		occ, err := s.repo.GetOccupantByID(ctx, occupantID)
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhân khẩu")
			}
			return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra thông tin nhân khẩu")
		}
		if occ.Role == "REPRESENTATIVE" && occ.MoveOutDate == nil {
			return nil, apperror.New(apperror.ErrConflict,
				"Không thể đánh dấu rời đi cho người đại diện. Phải đổi người đại diện trước (BR-OC-05)")
		}
	}
	o, err := s.repo.UpdateOccupant(ctx, occupantID, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhân khẩu")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật nhân khẩu")
	}
	resp := toOccupantResp(*o)
	return &resp, nil
}

func (s *Service) UpdateTempResidence(ctx context.Context, occupantID string, req UpdateTempResidenceReq) (*OccupantResp, error) {
	validStatuses := map[string]bool{
		"NOT_DECLARED": true,
		"DECLARED":     true,
		"EXPIRED":      true,
	}
	if !validStatuses[req.TempResidenceStatus] {
		return nil, apperror.New(apperror.ErrBadRequest,
			"tempResidenceStatus không hợp lệ. Chỉ chấp nhận: NOT_DECLARED, DECLARED, EXPIRED")
	}
	occ, err := s.repo.UpdateTempResidence(ctx, occupantID, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhân khẩu")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật thông tin tạm trú")
	}
	resp := toOccupantResp(*occ)
	return &resp, nil
}

func (s *Service) AddService(ctx context.Context, contractID string, req CreateContractServiceReq) (*ContractServiceResp, error) {
	cs, err := s.repo.AddService(ctx, contractID, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể thêm dịch vụ vào hợp đồng")
	}
	resp := toCSResp(*cs)
	return &resp, nil
}

func (s *Service) CloseService(ctx context.Context, serviceID string, req CloseContractServiceReq) (*ContractServiceResp, error) {
	cs, err := s.repo.CloseService(ctx, serviceID, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy dịch vụ hợp đồng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi đóng dịch vụ hợp đồng")
	}
	resp := toCSResp(*cs)
	return &resp, nil
}
