package payment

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

func (s *Service) ListByInvoice(ctx context.Context, invoiceID string) ([]PaymentResp, error) {
	payments, err := s.repo.ListByInvoice(ctx, invoiceID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách thanh toán")
	}
	resp := make([]PaymentResp, len(payments))
	for i, p := range payments {
		resp[i] = toPaymentResp(p)
	}
	return resp, nil
}

// GetPublicInvoice lấy thông tin hóa đơn theo public_token — không cần auth.
func (s *Service) GetPublicInvoice(ctx context.Context, token string) (*PublicInvoiceResp, error) {
	inv, err := s.repo.GetInvoiceByToken(ctx, token)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin hóa đơn")
	}

	invoiceID := uuidStr(inv.ID.Bytes)
	lines, err := s.repo.ListLinesByInvoice(ctx, invoiceID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}

	pubLines := make([]PublicLine, len(lines))
	for i, l := range lines {
		pubLines[i] = PublicLine{
			LineType:    l.LineType,
			Description: l.Description,
			Amount:      l.Amount,
		}
	}

	return &PublicInvoiceResp{
		ID:              invoiceID,
		Status:          inv.Status,
		TotalAmount:     inv.TotalAmount,
		PaidAmount:      inv.PaidAmount,
		RemainingAmount: inv.RemainingAmount,
		Lines:           pubLines,
	}, nil
}

// CreatePayment ghi payment và tính lại trạng thái hóa đơn trong cùng một transaction.
func (s *Service) CreatePayment(ctx context.Context, invoiceID string, req CreatePaymentReq) (*PaymentResp, error) {
	p, _, err := s.repo.CreatePaymentAndRecalc(ctx, invoiceID, req)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể ghi nhận thanh toán")
	}
	resp := toPaymentResp(*p)
	return &resp, nil
}

// DeletePayment xóa payment và recalculate trạng thái hóa đơn.
func (s *Service) DeletePayment(ctx context.Context, paymentID string) error {
	err := s.repo.DeletePaymentAndRecalc(ctx, paymentID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return apperror.New(apperror.ErrNotFound, "Không tìm thấy thanh toán")
		}
		return apperror.New(apperror.ErrInternal, "Không thể xóa thanh toán")
	}
	return nil
}
