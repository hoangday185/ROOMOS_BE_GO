package property

import "fmt"

type CreatePropertyReq struct {
	Name                  string `json:"name" binding:"required"`
	Address               string `json:"address" binding:"required"`
	ElectricUnitPrice     int    `json:"electricUnitPrice" binding:"required,min=0"`
	WaterUnitPriceMeter   int    `json:"waterUnitPriceMeter" binding:"required,min=0"`
	WaterUnitPricePerson  int    `json:"waterUnitPricePerson" binding:"required,min=0"`
}

type UpdatePropertyReq struct {
	Name                  *string `json:"name"`
	Address               *string `json:"address"`
	ElectricUnitPrice     *int    `json:"electricUnitPrice"`
	WaterUnitPriceMeter   *int    `json:"waterUnitPriceMeter"`
	WaterUnitPricePerson  *int    `json:"waterUnitPricePerson"`
	BankBin               *string `json:"bankBin"`
	BankAccountNumber     *string `json:"bankAccountNumber"`
	BankAccountName       *string `json:"bankAccountName"`
}

type PropertyResp struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	Address              string  `json:"address"`
	ElectricUnitPrice    int     `json:"electricUnitPrice"`
	WaterUnitPriceMeter  int     `json:"waterUnitPriceMeter"`
	WaterUnitPricePerson int     `json:"waterUnitPricePerson"`
	BankBin              *string `json:"bankBin"`
	BankAccountNumber    *string `json:"bankAccountNumber"`
	BankAccountName      *string `json:"bankAccountName"`
	OwnerAccountID       *string `json:"ownerAccountId"`
}

func toResp(p Property) PropertyResp {
	ownerID := uuidToStr(p.OwnerAccountID.Bytes)
	resp := PropertyResp{
		ID:                   uuidToStr(p.ID.Bytes),
		Name:                 p.Name,
		Address:              p.Address,
		ElectricUnitPrice:    p.ElectricUnitPrice,
		WaterUnitPriceMeter:  p.WaterUnitPriceMeter,
		WaterUnitPricePerson: p.WaterUnitPricePerson,
		BankBin:              p.BankBin,
		BankAccountNumber:    p.BankAccountNumber,
		BankAccountName:      p.BankAccountName,
	}
	if ownerID != "00000000-0000-0000-0000-000000000000" {
		resp.OwnerAccountID = &ownerID
	}
	return resp
}

func uuidToStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// OccupantExportResp là response cho endpoint GET /api/properties/:id/occupants.
type OccupantExportResp struct {
	// Thông tin phòng
	RoomNumber string `json:"roomNumber"`
	// Thông tin cá nhân
	FullName         string  `json:"fullName"`
	DateOfBirth      string  `json:"dateOfBirth"`
	Gender           string  `json:"gender"`
	IDCardNumber     *string `json:"idCardNumber"`
	Phone            *string `json:"phone"`
	IDCardIssueDate  *string `json:"idCardIssueDate"`
	IDCardIssuePlace *string `json:"idCardIssuePlace"`
	PermanentAddress *string `json:"permanentAddress"`
	Hometown         *string `json:"hometown"`
	Nationality      *string `json:"nationality"`
	Occupation       *string `json:"occupation"`
	Workplace        *string `json:"workplace"`
	// Thông tin tạm trú
	Role                         string  `json:"role"`
	RelationshipToRepresentative *string `json:"relationshipToRepresentative"`
	MoveInDate                   string  `json:"moveInDate"`
	TempResidenceStatus          string  `json:"tempResidenceStatus"`
	TempResidenceFrom            *string `json:"tempResidenceFrom"`
	TempResidenceTo              *string `json:"tempResidenceTo"`
}

// DashboardResp là response cho endpoint GET /api/properties/:id/dashboard.
type DashboardResp struct {
	// Thống kê phòng
	TotalRooms       int `json:"totalRooms"`
	OccupiedRooms    int `json:"occupiedRooms"`
	VacantRooms      int `json:"vacantRooms"`
	MaintenanceRooms int `json:"maintenanceRooms"`

	// Kỳ thanh toán đang mở (nil nếu không có)
	OpenBillingPeriod *BillingPeriodSummary `json:"openBillingPeriod"`

	// Hóa đơn quá hạn
	OverdueInvoiceCount  int `json:"overdueInvoiceCount"`
	OverdueInvoiceAmount int `json:"overdueInvoiceAmount"`

	// Phòng chưa có chỉ số công tơ trong kỳ đang mở (rỗng nếu không có kỳ mở)
	RoomsMissingReadings []RoomMissingReadingResp `json:"roomsMissingReadings"`
}

type BillingPeriodSummary struct {
	ID         string `json:"id"`
	PeriodFrom string `json:"periodFrom"`
	PeriodTo   string `json:"periodTo"`
	Status     string `json:"status"`
}

type RoomMissingReadingResp struct {
	RoomID     string `json:"roomId"`
	RoomNumber string `json:"roomNumber"`
}

func toOccupantResp(row OccupantExportRow) OccupantExportResp {
	return OccupantExportResp{
		RoomNumber:                   row.RoomNumber,
		FullName:                     row.FullName,
		DateOfBirth:                  row.DateOfBirth,
		Gender:                       row.Gender,
		IDCardNumber:                 row.IDCardNumber,
		Phone:                        row.Phone,
		IDCardIssueDate:              row.IDCardIssueDate,
		IDCardIssuePlace:             row.IDCardIssuePlace,
		PermanentAddress:             row.PermanentAddress,
		Hometown:                     row.Hometown,
		Nationality:                  row.Nationality,
		Occupation:                   row.Occupation,
		Workplace:                    row.Workplace,
		Role:                         row.Role,
		RelationshipToRepresentative: row.RelationshipToRepresentative,
		MoveInDate:                   row.MoveInDate,
		TempResidenceStatus:          row.TempResidenceStatus,
		TempResidenceFrom:            row.TempResidenceFrom,
		TempResidenceTo:              row.TempResidenceTo,
	}
}
