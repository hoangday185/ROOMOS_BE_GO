package billing_period

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/roomos/api/billing"
	"github.com/roomos/api/internal/invoice"
	"github.com/roomos/api/pkg/apperror"
)

type Service struct {
	repo        *Repository
	invoiceRepo *invoice.Repository
}

func NewService(repo *Repository, invoiceRepo *invoice.Repository) *Service {
	return &Service{repo: repo, invoiceRepo: invoiceRepo}
}

func (s *Service) ListByProperty(ctx context.Context, propertyID string) ([]BillingPeriodResp, error) {
	list, err := s.repo.ListByProperty(ctx, propertyID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách kỳ thanh toán")
	}
	resp := make([]BillingPeriodResp, len(list))
	for i, bp := range list {
		resp[i] = toResp(bp)
	}
	return resp, nil
}

func (s *Service) GetMeterReadingStatus(ctx context.Context, billingPeriodID string) ([]RoomMeterStatusResp, error) {
	_, err := s.repo.GetByID(ctx, billingPeriodID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy kỳ thanh toán")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra kỳ thanh toán")
	}
	list, err := s.repo.GetMeterReadingStatus(ctx, billingPeriodID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy trạng thái ghi chỉ số")
	}
	resp := make([]RoomMeterStatusResp, len(list))
	for i, s2 := range list {
		resp[i] = RoomMeterStatusResp{
			RoomID:       s2.RoomID,
			RoomNumber:   s2.RoomNumber,
			ElectricDone: s2.ElectricDone,
			WaterDone:    s2.WaterDone,
		}
	}
	return resp, nil
}

func (s *Service) Create(ctx context.Context, req CreateBillingPeriodReq) (*BillingPeriodResp, error) {
	bp, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo kỳ thanh toán")
	}
	resp := toResp(*bp)
	return &resp, nil
}

func (s *Service) Close(ctx context.Context, id string) (*BillingPeriodResp, error) {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy kỳ thanh toán")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra kỳ thanh toán")
	}
	draftCount, err := s.repo.CountDraftInvoices(ctx, id)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra hóa đơn trong kỳ")
	}
	if draftCount > 0 {
		return nil, apperror.New(apperror.ErrConflict,
			fmt.Sprintf("Còn %d hóa đơn chưa phát hành trong kỳ, vui lòng xử lý trước khi đóng kỳ", draftCount))
	}
	bp, err := s.repo.Close(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrConflict, "Kỳ thanh toán đã được đóng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi đóng kỳ thanh toán")
	}
	resp := toResp(*bp)
	return &resp, nil
}

func (s *Service) BulkGenerate(ctx context.Context, id string) (*BulkGenerateResult, error) {
	bp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy kỳ thanh toán")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin kỳ thanh toán")
	}

	periodFrom := fmt.Sprintf("%04d-%02d-01", bp.Year, bp.Month)
	lastDay := time.Date(bp.Year, time.Month(bp.Month+1), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	periodTo := lastDay.Format("2006-01-02")
	daysInMonth := lastDay.Day()
	propertyID := uuidStr(bp.PropertyID.Bytes)

	prices, err := s.repo.getPropertyPrices(ctx, propertyID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy đơn giá khu trọ")
	}
	roomRows, err := s.repo.getRoomBillingRows(ctx, id, propertyID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy dữ liệu phòng")
	}

	var result BulkGenerateResult
	result.Errors = []string{}

	for _, row := range roomRows {
		if row.InvoiceExists {
			result.Skipped++
			continue
		}
		if !row.ElectricPresent {
			result.Errors = append(result.Errors, "Phòng "+row.RoomNumber+": chưa nhập chỉ số điện")
			continue
		}

		occupants, err := s.repo.getOccupants(ctx, row.ContractID)
		if err != nil {
			result.Errors = append(result.Errors, "Phòng "+row.RoomNumber+": lỗi lấy nhân khẩu - "+err.Error())
			continue
		}
		services, err := s.repo.getServices(ctx, row.ContractID, periodFrom, periodTo)
		if err != nil {
			result.Errors = append(result.Errors, "Phòng "+row.RoomNumber+": lỗi lấy dịch vụ - "+err.Error())
			continue
		}

		input := billing.InvoiceInput{
			Contract: billing.ContractSnapshot{
				RentPrice:                    row.RentPrice,
				WaterBillingMode:             row.WaterBillingMode,
				BillingOccupantCountOverride: row.BillingOccupantCountOverride,
				ElectricUnitPriceOverride:    row.ElectricUnitPriceOverride,
				WaterUnitPriceOverride:       row.WaterUnitPriceOverride,
			},
			Property: billing.PropertySnapshot{
				ElectricUnitPrice:    prices.ElectricUnitPrice,
				WaterUnitPriceMeter:  prices.WaterUnitPriceMeter,
				WaterUnitPricePerson: prices.WaterUnitPricePerson,
			},
			Period: billing.PeriodSnapshot{
				PeriodFrom:  periodFrom,
				PeriodTo:    periodTo,
				ClosingDate: bp.ClosingDate,
				DaysInMonth: daysInMonth,
			},
			ElectricReading: billing.MeterReadingSnapshot{
				PreviousIndex:          row.ElectricPreviousIndex,
				CurrentIndex:           row.ElectricCurrentIndex,
				MeterWasReplaced:       row.ElectricMeterWasReplaced,
				IndexBeforeReplacement: row.ElectricIndexBefore,
			},
			Occupants: occupants,
			Services:  services,
		}
		if row.WaterBillingMode == "BY_METER" {
			input.WaterReading = &billing.MeterReadingSnapshot{
				PreviousIndex:          row.WaterPreviousIndex,
				CurrentIndex:           row.WaterCurrentIndex,
				MeterWasReplaced:       row.WaterMeterWasReplaced,
				IndexBeforeReplacement: row.WaterIndexBefore,
			}
		}

		calcResult := billing.Calculate(input)
		if _, err := s.invoiceRepo.Create(ctx, row.ContractID, row.RoomID, id, periodFrom, periodTo, calcResult); err != nil {
			result.Errors = append(result.Errors, "Phòng "+row.RoomNumber+": lỗi tạo hóa đơn - "+err.Error())
			continue
		}
		result.Created++
	}
	return &result, nil
}
