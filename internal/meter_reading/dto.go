package meter_reading

import "fmt"

type CreateMeterReadingReq struct {
	RoomID                  string  `json:"roomId" binding:"required"`
	ContractID              string  `json:"contractId" binding:"required"`
	BillingPeriodID         string  `json:"billingPeriodId" binding:"required"`
	UtilityType             string  `json:"utilityType" binding:"required"`
	PreviousIndex           int     `json:"previousIndex" binding:"min=0"`
	CurrentIndex            int     `json:"currentIndex" binding:"min=0"`
	IsOpeningReading        bool    `json:"isOpeningReading"`
	MeterWasReplaced        bool    `json:"meterWasReplaced"`
	IndexBeforeReplacement  *int    `json:"indexBeforeReplacement"`
	ReadingDate             string  `json:"readingDate" binding:"required"` // "YYYY-MM-DD"
	Note                    *string `json:"note"`
}

type UpdateMeterReadingReq struct {
	PreviousIndex          *int    `json:"previousIndex"`
	CurrentIndex           *int    `json:"currentIndex"`
	MeterWasReplaced       *bool   `json:"meterWasReplaced"`
	IndexBeforeReplacement *int    `json:"indexBeforeReplacement"`
	ReadingDate            *string `json:"readingDate"`
	Note                   *string `json:"note"`
}

type MeterReadingResp struct {
	ID                      string  `json:"id"`
	RoomID                  string  `json:"roomId"`
	ContractID              string  `json:"contractId"`
	BillingPeriodID         string  `json:"billingPeriodId"`
	UtilityType             string  `json:"utilityType"`
	PreviousIndex           int     `json:"previousIndex"`
	CurrentIndex            int     `json:"currentIndex"`
	IsOpeningReading        bool    `json:"isOpeningReading"`
	MeterWasReplaced        bool    `json:"meterWasReplaced"`
	IndexBeforeReplacement  *int    `json:"indexBeforeReplacement"`
	Consumption             int     `json:"consumption"`
	ReadingDate             string  `json:"readingDate"`
	Note                    *string `json:"note"`
}

func toResp(mr MeterReading) MeterReadingResp {
	return MeterReadingResp{
		ID:                     uuidStr(mr.ID.Bytes),
		RoomID:                 uuidStr(mr.RoomID.Bytes),
		ContractID:             uuidStr(mr.ContractID.Bytes),
		BillingPeriodID:        uuidStr(mr.BillingPeriodID.Bytes),
		UtilityType:            mr.UtilityType,
		PreviousIndex:          mr.PreviousIndex,
		CurrentIndex:           mr.CurrentIndex,
		IsOpeningReading:       mr.IsOpeningReading,
		MeterWasReplaced:       mr.MeterWasReplaced,
		IndexBeforeReplacement: mr.IndexBeforeReplacement,
		Consumption:            mr.Consumption,
		ReadingDate:            mr.ReadingDate,
		Note:                   mr.Note,
	}
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
