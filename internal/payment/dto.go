package payment

import "time"

type CreatePaymentReq struct {
	Amount    int     `json:"amount" binding:"required,min=1"`
	Method    string  `json:"method" binding:"required"`
	Note      *string `json:"note"`
	PaidAt    *string `json:"paidAt"` // timestamptz string, nil = NOW()
}

type PaymentResp struct {
	ID        string  `json:"id"`
	InvoiceID string  `json:"invoiceId"`
	Amount    int     `json:"amount"`
	Method    string  `json:"method"`
	Note      *string `json:"note"`
	PaidAt    string  `json:"paidAt"`
}

// PublicInvoiceResp là response cho endpoint công khai (không cần auth).
type PublicInvoiceResp struct {
	ID              string        `json:"id"`
	Status          string        `json:"status"`
	TotalAmount     int           `json:"totalAmount"`
	PaidAmount      int           `json:"paidAmount"`
	RemainingAmount int           `json:"remainingAmount"`
	Lines           []PublicLine  `json:"lines"`
}

type PublicLine struct {
	LineType    string `json:"lineType"`
	Description string `json:"description"`
	Amount      int    `json:"amount"`
}

func toPaymentResp(p Payment) PaymentResp {
	return PaymentResp{
		ID:        uuidStr(p.ID.Bytes),
		InvoiceID: uuidStr(p.InvoiceID.Bytes),
		Amount:    p.Amount,
		Method:    p.Method,
		Note:      p.Note,
		PaidAt:    p.PaidAt.Time.In(time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)).Format(time.RFC3339),
	}
}
