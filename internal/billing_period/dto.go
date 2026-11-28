package billing_period

import "fmt"

type CreateBillingPeriodReq struct {
	PropertyID   string `json:"propertyId" binding:"required"`
	Month        int    `json:"month" binding:"required,min=1,max=12"`
	Year         int    `json:"year" binding:"required,min=2000"`
	PeriodLabel  string `json:"periodLabel" binding:"required"`
	ClosingDate  string `json:"closingDate" binding:"required"` // "YYYY-MM-DD"
}

type BillingPeriodResp struct {
	ID          string `json:"id"`
	PropertyID  string `json:"propertyId"`
	Month       int    `json:"month"`
	Year        int    `json:"year"`
	PeriodLabel string `json:"periodLabel"`
	ClosingDate string `json:"closingDate"`
	Status      string `json:"status"`
}

func toResp(bp BillingPeriod) BillingPeriodResp {
	return BillingPeriodResp{
		ID:          uuidStr(bp.ID.Bytes),
		PropertyID:  uuidStr(bp.PropertyID.Bytes),
		Month:       bp.Month,
		Year:        bp.Year,
		PeriodLabel: bp.PeriodLabel,
		ClosingDate: bp.ClosingDate,
		Status:      bp.Status,
	}
}

// RoomMeterStatusResp trả về trạng thái ghi chỉ số công tơ của từng phòng trong kỳ.
type RoomMeterStatusResp struct {
	RoomID       string `json:"roomId"`
	RoomNumber   string `json:"roomNumber"`
	ElectricDone bool   `json:"electricDone"`
	WaterDone    bool   `json:"waterDone"`
}

// BulkGenerateResult là kết quả của thao tác sinh hóa đơn hàng loạt.
type BulkGenerateResult struct {
	Created int      `json:"created"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors"` // lỗi không nghiêm trọng theo từng phòng
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
