package invoice

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/roomos/api/billing"
	"github.com/roomos/api/pkg/apperror"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetByID(ctx context.Context, id string) (*InvoiceResp, error) {
	inv, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, uuidStr(inv.ID.Bytes))
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

func (s *Service) GetByPublicToken(ctx context.Context, token string) (*InvoiceResp, error) {
	inv, err := s.repo.GetByPublicToken(ctx, token)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, uuidStr(inv.ID.Bytes))
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

func (s *Service) ListByContract(ctx context.Context, contractID string) ([]InvoiceResp, error) {
	invs, err := s.repo.ListByContract(ctx, contractID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách hóa đơn theo hợp đồng")
	}
	result := make([]InvoiceResp, len(invs))
	for i, inv := range invs {
		result[i] = toInvoiceResp(inv, []InvoiceLineItem{})
	}
	return result, nil
}

func (s *Service) ListByBillingPeriod(ctx context.Context, billingPeriodID string) ([]InvoiceResp, error) {
	invs, err := s.repo.ListByBillingPeriod(ctx, billingPeriodID)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách hóa đơn theo kỳ")
	}
	result := make([]InvoiceResp, len(invs))
	for i, inv := range invs {
		result[i] = toInvoiceResp(inv, []InvoiceLineItem{})
	}
	return result, nil
}

// Create tạo hóa đơn DRAFT. Giá được snapshot vào từng dòng line item.
func (s *Service) Create(ctx context.Context, req CreateInvoiceReq) (*InvoiceResp, error) {
	result := billing.Calculate(req.BillingInput)
	inv, err := s.repo.Create(ctx, req.ContractID, req.RoomID, req.BillingPeriodID, req.PeriodFrom, req.PeriodTo, result)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, uuidStr(inv.ID.Bytes))
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

// Issue phát hành hóa đơn — chuyển DRAFT → ISSUED.
func (s *Service) Issue(ctx context.Context, id, dueDate string) (*InvoiceResp, error) {
	inv, err := s.repo.Issue(ctx, id, dueDate)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrConflict, "Hóa đơn không ở trạng thái DRAFT hoặc không tồn tại")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi phát hành hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, id)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

func (s *Service) Void(ctx context.Context, id, reason string) (*InvoiceResp, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin hóa đơn")
	}
	if existing.Status == "PAID" {
		return nil, apperror.New(apperror.ErrConflict, "Không thể hủy hóa đơn đã thanh toán đầy đủ (BR-IV-04)")
	}
	if existing.Status == "VOID" {
		return nil, apperror.New(apperror.ErrConflict, "Hóa đơn này đã bị hủy trước đó")
	}
	if existing.Status == "DRAFT" {
		return nil, apperror.New(apperror.ErrConflict, "Hóa đơn nháp cần xóa, không phải hủy")
	}
	hasPayments, err := s.repo.HasPayments(ctx, id)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi kiểm tra thanh toán")
	}
	if hasPayments {
		return nil, apperror.New(apperror.ErrConflict,
			"Phải xóa tất cả bản ghi thanh toán trước khi hủy hóa đơn (BR-IV-05)")
	}
	inv, err := s.repo.Void(ctx, id, reason)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi hủy hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, id)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

func (s *Service) DeleteDraft(ctx context.Context, id string) error {
	err := s.repo.DeleteDraft(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return apperror.New(apperror.ErrConflict, "Hóa đơn không tồn tại hoặc không ở trạng thái DRAFT")
		}
		return apperror.New(apperror.ErrInternal, "Lỗi xóa hóa đơn")
	}
	return nil
}

func (s *Service) AddLineItem(ctx context.Context, invoiceID string, req AddLineItemReq) (*InvoiceResp, error) {
	allowedTypes := map[string]bool{"ADJUSTMENT": true, "DISCOUNT": true, "DAMAGE": true}
	if !allowedTypes[req.LineType] {
		return nil, apperror.New(apperror.ErrBadRequest,
			"Loại dòng không hợp lệ — chỉ chấp nhận ADJUSTMENT, DISCOUNT, DAMAGE")
	}
	inv, err := s.repo.AddLineItem(ctx, invoiceID, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn")
		}
		if err == errNotDraft {
			return nil, apperror.New(apperror.ErrConflict, "Hóa đơn không ở trạng thái DRAFT")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi thêm dòng hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, uuidStr(inv.ID.Bytes))
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

func (s *Service) RemoveLineItem(ctx context.Context, invoiceID, lineID string) (*InvoiceResp, error) {
	inv, err := s.repo.RemoveLineItem(ctx, invoiceID, lineID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn hoặc dòng hóa đơn")
		}
		if err == errNotDraft {
			return nil, apperror.New(apperror.ErrConflict, "Hóa đơn không ở trạng thái DRAFT")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi xóa dòng hóa đơn")
	}
	lines, err := s.repo.ListLines(ctx, uuidStr(inv.ID.Bytes))
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}

// IssueLink sinh public_token để tạo link thanh toán công khai.
func (s *Service) IssueLink(ctx context.Context, id string) (*InvoiceResp, error) {
	token, err := generateToken()
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi sinh token thanh toán")
	}
	inv, err := s.repo.SetPublicToken(ctx, id, token)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy hóa đơn")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lưu token thanh toán")
	}
	lines, err := s.repo.ListLines(ctx, id)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy chi tiết hóa đơn")
	}
	resp := toInvoiceResp(*inv, lines)
	return &resp, nil
}
