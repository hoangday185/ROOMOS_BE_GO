package property

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/roomos/api/pkg/apperror"
)

type CreatePropertyCommand struct {
	OwnerID              string
	Name                 string
	Address              string
	ElectricUnitPrice    int
	WaterUnitPriceMeter  int
	WaterUnitPricePerson int
}

type UpdatePropertyCommand struct {
	ID                   string
	OwnerID              string
	Name                 *string
	Address              *string
	ElectricUnitPrice    *int
	WaterUnitPriceMeter  *int
	WaterUnitPricePerson *int
	BankBin              *string
	BankAccountNumber    *string
	BankAccountName      *string
}

type ListPropertiesQuery struct {
	OwnerID string
}

type GetPropertyQuery struct {
	ID      string
	OwnerID string
}

// GetDashboardQuery là tham số cho truy vấn dashboard nhà trọ.
type GetDashboardQuery struct {
	PropertyID string
	OwnerID    string
}

// ListOccupantsAsOfQuery là tham số cho truy vấn danh sách nhân khẩu tại một ngày cụ thể.
type ListOccupantsAsOfQuery struct {
	PropertyID string
	OwnerID    string
	AsOfDate   string // "YYYY-MM-DD"
	RoomID     string // tuỳ chọn — "" để lấy toàn bộ property
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, q ListPropertiesQuery) ([]PropertyResp, error) {
	list, err := s.repo.ListByOwner(ctx, q.OwnerID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách nhà trọ")
	}
	resp := make([]PropertyResp, len(list))
	for i, p := range list {
		resp[i] = toResp(p)
	}
	return resp, nil
}

func (s *Service) GetByID(ctx context.Context, q GetPropertyQuery) (*PropertyResp, error) {
	p, err := s.repo.GetByID(ctx, q.ID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhà trọ")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin nhà trọ")
	}
	if uuidToStr(p.OwnerAccountID.Bytes) != q.OwnerID {
		return nil, apperror.New(apperror.ErrForbidden, "Không có quyền xem nhà trọ này")
	}
	resp := toResp(*p)
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, cmd CreatePropertyCommand) (*PropertyResp, error) {
	p, err := s.repo.Create(ctx, cmd.OwnerID, CreatePropertyReq{
		Name:                 cmd.Name,
		Address:              cmd.Address,
		ElectricUnitPrice:    cmd.ElectricUnitPrice,
		WaterUnitPriceMeter:  cmd.WaterUnitPriceMeter,
		WaterUnitPricePerson: cmd.WaterUnitPricePerson,
	})
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo nhà trọ")
	}
	resp := toResp(*p)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, cmd UpdatePropertyCommand) (*PropertyResp, error) {
	existing, err := s.repo.GetByID(ctx, cmd.ID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhà trọ")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi xử lý")
	}
	if uuidToStr(existing.OwnerAccountID.Bytes) != cmd.OwnerID {
		return nil, apperror.New(apperror.ErrForbidden, "Không có quyền cập nhật nhà trọ này")
	}
	p, err := s.repo.Update(ctx, cmd.ID, UpdatePropertyReq{
		Name:                 cmd.Name,
		Address:              cmd.Address,
		ElectricUnitPrice:    cmd.ElectricUnitPrice,
		WaterUnitPriceMeter:  cmd.WaterUnitPriceMeter,
		WaterUnitPricePerson: cmd.WaterUnitPricePerson,
		BankBin:              cmd.BankBin,
		BankAccountNumber:    cmd.BankAccountNumber,
		BankAccountName:      cmd.BankAccountName,
	})
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể cập nhật nhà trọ")
	}
	resp := toResp(*p)
	return &resp, nil
}

// GetDashboard trả dữ liệu dashboard cho một nhà trọ, kèm kiểm tra quyền sở hữu.
func (s *Service) GetDashboard(ctx context.Context, q GetDashboardQuery) (*DashboardResp, error) {
	// Kiểm tra quyền sở hữu nhà trọ trước khi truy vấn
	prop, err := s.repo.GetByID(ctx, q.PropertyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhà trọ")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin nhà trọ")
	}
	if uuidToStr(prop.OwnerAccountID.Bytes) != q.OwnerID {
		return nil, apperror.New(apperror.ErrForbidden, "Không có quyền xem nhà trọ này")
	}

	data, err := s.repo.GetDashboard(ctx, q.PropertyID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy dữ liệu dashboard")
	}

	resp := &DashboardResp{
		TotalRooms:           data.TotalRooms,
		OccupiedRooms:        data.OccupiedRooms,
		VacantRooms:          data.VacantRooms,
		MaintenanceRooms:     data.MaintenanceRooms,
		OverdueInvoiceCount:  data.OverdueCount,
		OverdueInvoiceAmount: data.OverdueAmount,
		RoomsMissingReadings: make([]RoomMissingReadingResp, len(data.MissingRooms)),
	}

	if data.OpenPeriodID != nil {
		resp.OpenBillingPeriod = &BillingPeriodSummary{
			ID:         *data.OpenPeriodID,
			PeriodFrom: *data.OpenPeriodFrom,
			PeriodTo:   *data.OpenPeriodTo,
			Status:     *data.OpenPeriodStatus,
		}
	}

	for i, room := range data.MissingRooms {
		resp.RoomsMissingReadings[i] = RoomMissingReadingResp{
			RoomID:     room.ID,
			RoomNumber: room.RoomNumber,
		}
	}

	return resp, nil
}

// ListOccupantsAsOf trả danh sách nhân khẩu đang ở tại asOfDate, kèm kiểm tra quyền sở hữu.
func (s *Service) ListOccupantsAsOf(ctx context.Context, q ListOccupantsAsOfQuery) ([]OccupantExportResp, error) {
	// Kiểm tra quyền sở hữu nhà trọ trước khi truy vấn nhân khẩu
	prop, err := s.repo.GetByID(ctx, q.PropertyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy nhà trọ")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin nhà trọ")
	}
	if uuidToStr(prop.OwnerAccountID.Bytes) != q.OwnerID {
		return nil, apperror.New(apperror.ErrForbidden, "Không có quyền xem nhà trọ này")
	}

	rows, err := s.repo.ListOccupantsAsOf(ctx, q.PropertyID, q.AsOfDate, q.RoomID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách nhân khẩu")
	}
	resp := make([]OccupantExportResp, len(rows))
	for i, row := range rows {
		resp[i] = toOccupantResp(row)
	}
	return resp, nil
}
