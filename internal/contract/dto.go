package contract

// --- Contract ---

// OpeningMeterReadingReq chỉ số công tơ khởi điểm khi tạo hợp đồng.
// Yêu cầu billingPeriodId để thỏa NOT NULL constraint của DB.
type OpeningMeterReadingReq struct {
	UtilityType     string `json:"utilityType" binding:"required"` // ELECTRIC | WATER
	CurrentIndex    int    `json:"currentIndex" binding:"min=0"`
	ReadingDate     string `json:"readingDate" binding:"required"` // "YYYY-MM-DD"
	BillingPeriodID string `json:"billingPeriodId" binding:"required"`
}

type CreateContractReq struct {
	PropertyID                   string                   `json:"propertyId" binding:"required"`
	RoomID                       string                   `json:"roomId" binding:"required"`
	StartDate                    string                   `json:"startDate" binding:"required"` // "YYYY-MM-DD"
	RentPrice                    int                      `json:"rentPrice" binding:"required,min=0"`
	DepositAmount                int                      `json:"depositAmount" binding:"min=0"`
	WaterBillingMode             string                   `json:"waterBillingMode" binding:"required"`
	BillingOccupantCountOverride *int                     `json:"billingOccupantCountOverride"`
	ElectricUnitPriceOverride    *int                     `json:"electricUnitPriceOverride"`
	WaterUnitPriceOverride       *int                     `json:"waterUnitPriceOverride"`
	Occupants                    []CreateOccupantReq      `json:"occupants" binding:"required,min=1"`
	OpeningReadings              []OpeningMeterReadingReq `json:"openingReadings"`  // optional
	Services                    []CreateContractServiceReq `json:"services"`        // optional
}

type UpdateContractReq struct {
	RentPrice                    *int    `json:"rentPrice"`
	DepositAmount                *int    `json:"depositAmount"`
	WaterBillingMode             *string `json:"waterBillingMode"`
	BillingOccupantCountOverride *int    `json:"billingOccupantCountOverride"`
	ElectricUnitPriceOverride    *int    `json:"electricUnitPriceOverride"`
	WaterUnitPriceOverride       *int    `json:"waterUnitPriceOverride"`
}

type TerminateContractReq struct {
	ActualEndDate string `json:"actualEndDate" binding:"required"` // "YYYY-MM-DD"
}

type ContractResp struct {
	ID                           string  `json:"id"`
	PropertyID                   string  `json:"propertyId"`
	RoomID                       string  `json:"roomId"`
	ContractCode                 string  `json:"contractCode"`
	StartDate                    string  `json:"startDate"`
	ActualEndDate                *string `json:"actualEndDate"`
	RentPrice                    int     `json:"rentPrice"`
	DepositAmount                int     `json:"depositAmount"`
	WaterBillingMode             string  `json:"waterBillingMode"`
	BillingOccupantCountOverride *int    `json:"billingOccupantCountOverride"`
	ElectricUnitPriceOverride    *int    `json:"electricUnitPriceOverride"`
	WaterUnitPriceOverride       *int    `json:"waterUnitPriceOverride"`
	Status                       string  `json:"status"`
}

// ContractListResp trả về trong endpoint GET /api/contracts — kèm room_number.
type ContractListResp struct {
	ContractResp
	RoomNumber string `json:"roomNumber"`
}

func toContractListResp(cwr ContractWithRoom) ContractListResp {
	return ContractListResp{
		ContractResp: toContractResp(cwr.Contract),
		RoomNumber:   cwr.RoomNumber,
	}
}

func toContractResp(c Contract) ContractResp {
	return ContractResp{
		ID:                           uuidStr(c.ID.Bytes),
		PropertyID:                   uuidStr(c.PropertyID.Bytes),
		RoomID:                       uuidStr(c.RoomID.Bytes),
		ContractCode:                 c.ContractCode,
		StartDate:                    c.StartDate,
		ActualEndDate:                c.ActualEndDate,
		RentPrice:                    c.RentPrice,
		DepositAmount:                c.DepositAmount,
		WaterBillingMode:             c.WaterBillingMode,
		BillingOccupantCountOverride: c.BillingOccupantCountOverride,
		ElectricUnitPriceOverride:    c.ElectricUnitPriceOverride,
		WaterUnitPriceOverride:       c.WaterUnitPriceOverride,
		Status:                       c.Status,
	}
}

// --- Occupant ---

type CreateOccupantReq struct {
	PersonID                     string  `json:"personId" binding:"required"`
	Role                         string  `json:"role" binding:"required"`
	RelationshipToRepresentative *string `json:"relationshipToRepresentative"`
	MoveInDate                   string  `json:"moveInDate" binding:"required"` // "YYYY-MM-DD"
	MoveOutDate                  *string `json:"moveOutDate"`
	IsCountedForBilling          *bool   `json:"isCountedForBilling"` // nil = default true
}

type UpdateOccupantReq struct {
	Role        *string `json:"role"`
	MoveOutDate *string `json:"moveOutDate"`
}

type UpdateTempResidenceReq struct {
	TempResidenceStatus string  `json:"tempResidenceStatus" binding:"required"` // NOT_DECLARED|DECLARED|EXPIRED
	TempResidenceFrom   *string `json:"tempResidenceFrom"`                       // "YYYY-MM-DD"
	TempResidenceTo     *string `json:"tempResidenceTo"`                         // "YYYY-MM-DD"
	TempResidenceNote   *string `json:"tempResidenceNote"`
}

type OccupantResp struct {
	ID                           string  `json:"id"`
	ContractID                   string  `json:"contractId"`
	PersonID                     string  `json:"personId"`
	Role                         string  `json:"role"`
	RelationshipToRepresentative *string `json:"relationshipToRepresentative"`
	MoveInDate                   string  `json:"moveInDate"`
	MoveOutDate                  *string `json:"moveOutDate"`
	IsCountedForBilling          bool    `json:"isCountedForBilling"`
	TempResidenceStatus          string  `json:"tempResidenceStatus"`
	TempResidenceFrom            *string `json:"tempResidenceFrom"`
	TempResidenceTo              *string `json:"tempResidenceTo"`
	TempResidenceNote            *string `json:"tempResidenceNote"`
}

func toOccupantResp(o ContractOccupant) OccupantResp {
	return OccupantResp{
		ID:                           uuidStr(o.ID.Bytes),
		ContractID:                   uuidStr(o.ContractID.Bytes),
		PersonID:                     uuidStr(o.PersonID.Bytes),
		Role:                         o.Role,
		RelationshipToRepresentative: o.RelationshipToRepresentative,
		MoveInDate:                   o.MoveInDate,
		MoveOutDate:                  o.MoveOutDate,
		IsCountedForBilling:          o.IsCountedForBilling,
		TempResidenceStatus:          o.TempResidenceStatus,
		TempResidenceFrom:            o.TempResidenceFrom,
		TempResidenceTo:              o.TempResidenceTo,
		TempResidenceNote:            o.TempResidenceNote,
	}
}

// --- ContractService ---

type CreateContractServiceReq struct {
	ServiceItemID string  `json:"serviceItemId" binding:"required"`
	UnitPrice     int     `json:"unitPrice" binding:"min=0"`
	Quantity      int     `json:"quantity" binding:"required,min=1"`
	EffectiveFrom string  `json:"effectiveFrom" binding:"required"` // "YYYY-MM-DD"
	EffectiveTo   *string `json:"effectiveTo"`
}

type CloseContractServiceReq struct {
	EffectiveTo string `json:"effectiveTo" binding:"required"` // "YYYY-MM-DD"
}

type ContractServiceResp struct {
	ID            string  `json:"id"`
	ContractID    string  `json:"contractId"`
	ServiceItemID string  `json:"serviceItemId"`
	UnitPrice     int     `json:"unitPrice"`
	Quantity      int     `json:"quantity"`
	EffectiveFrom string  `json:"effectiveFrom"`
	EffectiveTo   *string `json:"effectiveTo"`
}

func toCSResp(s ContractService) ContractServiceResp {
	return ContractServiceResp{
		ID:            uuidStr(s.ID.Bytes),
		ContractID:    uuidStr(s.ContractID.Bytes),
		ServiceItemID: uuidStr(s.ServiceItemID.Bytes),
		UnitPrice:     s.UnitPrice,
		Quantity:      s.Quantity,
		EffectiveFrom: s.EffectiveFrom,
		EffectiveTo:   s.EffectiveTo,
	}
}

