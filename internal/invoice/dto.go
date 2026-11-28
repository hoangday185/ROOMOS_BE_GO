package invoice

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/roomos/api/billing"
)

type CreateInvoiceReq struct {
	ContractID      string               `json:"contractId" binding:"required"`
	RoomID          string               `json:"roomId" binding:"required"`
	BillingPeriodID string               `json:"billingPeriodId" binding:"required"`
	PeriodFrom      string               `json:"periodFrom" binding:"required"` // "YYYY-MM-DD"
	PeriodTo        string               `json:"periodTo" binding:"required"`   // "YYYY-MM-DD"
	BillingInput    billing.InvoiceInput `json:"billingInput" binding:"required"`
}

type IssueInvoiceReq struct {
	DueDate *string `json:"dueDate"` // "YYYY-MM-DD", tuỳ chọn
}

type VoidInvoiceReq struct {
	Reason string `json:"reason" binding:"required"`
}

// AddLineItemReq dữ liệu đầu vào khi thêm dòng thủ công vào hóa đơn DRAFT.
// Amount có thể âm (DISCOUNT, DEPOSIT_APPLY).
type AddLineItemReq struct {
	LineType    string `json:"lineType" binding:"required"`    // ADJUSTMENT|DISCOUNT|DAMAGE
	Description string `json:"description" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	Unit        string `json:"unit" binding:"required"`
	UnitPrice   int    `json:"unitPrice"`                      // có thể âm (DISCOUNT)
	Amount      int    `json:"amount" binding:"required"`      // amount cuối cùng (đã tính sẵn)
}

type InvoiceResp struct {
	ID              string         `json:"id"`
	ContractID      string         `json:"contractId"`
	RoomID          string         `json:"roomId"`
	BillingPeriodID string         `json:"billingPeriodId"`
	InvoiceCode     string         `json:"invoiceCode"`
	IssueDate       *string        `json:"issueDate"`
	DueDate         *string        `json:"dueDate"`
	PeriodFrom      string         `json:"periodFrom"`
	PeriodTo        string         `json:"periodTo"`
	Subtotal        int            `json:"subtotal"`
	TotalAmount     int            `json:"totalAmount"`
	PaidAmount      int            `json:"paidAmount"`
	RemainingAmount int            `json:"remainingAmount"`
	Status          string         `json:"status"`
	IsFinalInvoice  bool           `json:"isFinalInvoice"`
	VoidReason      *string        `json:"voidReason"`
	PublicToken     *string        `json:"publicToken"`
	Lines           []LineItemResp `json:"lines"`
}

type LineItemResp struct {
	ID          string `json:"id"`
	InvoiceID   string `json:"invoiceId"`
	LineType    string `json:"lineType"`
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
	Unit        string `json:"unit"`
	UnitPrice   int    `json:"unitPrice"`
	Amount      int    `json:"amount"`
	SortOrder   int    `json:"sortOrder"`
}

func toInvoiceResp(inv Invoice, lines []InvoiceLineItem) InvoiceResp {
	lineResps := make([]LineItemResp, len(lines))
	for i, l := range lines {
		lineResps[i] = LineItemResp{
			ID:          uuidStr(l.ID.Bytes),
			InvoiceID:   uuidStr(l.InvoiceID.Bytes),
			LineType:    l.LineType,
			Description: l.Description,
			Quantity:    l.Quantity,
			Unit:        l.Unit,
			UnitPrice:   l.UnitPrice,
			Amount:      l.Amount,
			SortOrder:   l.SortOrder,
		}
	}
	return InvoiceResp{
		ID:              uuidStr(inv.ID.Bytes),
		ContractID:      uuidStr(inv.ContractID.Bytes),
		RoomID:          uuidStr(inv.RoomID.Bytes),
		BillingPeriodID: uuidStr(inv.BillingPeriodID.Bytes),
		InvoiceCode:     inv.InvoiceCode,
		IssueDate:       inv.IssueDate,
		DueDate:         inv.DueDate,
		PeriodFrom:      inv.PeriodFrom,
		PeriodTo:        inv.PeriodTo,
		Subtotal:        inv.Subtotal,
		TotalAmount:     inv.TotalAmount,
		PaidAmount:      inv.PaidAmount,
		RemainingAmount: inv.RemainingAmount,
		Status:          inv.Status,
		IsFinalInvoice:  inv.IsFinalInvoice,
		VoidReason:      inv.VoidReason,
		PublicToken:     inv.PublicToken,
		Lines:           lineResps,
	}
}

func generateToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
