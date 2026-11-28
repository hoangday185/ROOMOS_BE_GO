package billing

// ContractSnapshot là snapshot các trường hợp đồng cần cho tính tiền.
type ContractSnapshot struct {
	RentPrice                      int
	WaterBillingMode               string // "BY_METER" | "BY_PERSON"
	BillingOccupantCountOverride   *int
	ElectricUnitPriceOverride      *int
	WaterUnitPriceOverride         *int
}

// PropertySnapshot là snapshot giá điện/nước của khu trọ.
type PropertySnapshot struct {
	ElectricUnitPrice      int
	WaterUnitPriceMeter    int
	WaterUnitPricePerson   int
}

// PeriodSnapshot mô tả kỳ hóa đơn.
type PeriodSnapshot struct {
	PeriodFrom  string // "YYYY-MM-DD"
	PeriodTo    string // "YYYY-MM-DD"
	ClosingDate string // "YYYY-MM-DD"
	DaysInMonth int
}

// MeterReadingSnapshot là chỉ số công tơ cho một kỳ.
type MeterReadingSnapshot struct {
	PreviousIndex           int
	CurrentIndex            int
	MeterWasReplaced        bool
	IndexBeforeReplacement  *int
}

// OccupantSnapshot dùng để đếm người cư trú tính tiền nước BY_PERSON.
type OccupantSnapshot struct {
	MoveInDate           string  // "YYYY-MM-DD"
	MoveOutDate          *string // nil = chưa rời
	IsCountedForBilling  bool
}

// ServiceSnapshot là snapshot dịch vụ trong hợp đồng.
// Theo DBML D10: đơn giản hoá thành unit_price × quantity, không dùng charge_type nữa.
type ServiceSnapshot struct {
	Name      string
	UnitPrice int
	Quantity  int
}

// ExtraLineInput cho phép thêm dòng thủ công (giảm giá, trừ cọc...).
type ExtraLineInput struct {
	LineType    string
	Description string
	Quantity    int
	Unit        string
	UnitPrice   int
	Amount      int
}

// InvoiceInput là toàn bộ dữ liệu đầu vào cho billing engine.
type InvoiceInput struct {
	Contract        ContractSnapshot
	Property        PropertySnapshot
	Period          PeriodSnapshot
	ElectricReading MeterReadingSnapshot
	WaterReading    *MeterReadingSnapshot // nil nếu BY_PERSON
	Occupants       []OccupantSnapshot
	Services        []ServiceSnapshot
	ExtraLines      []ExtraLineInput
}

// LineItem là một dòng chi tiết trong hóa đơn.
type LineItem struct {
	LineType    string
	Description string
	Quantity    int
	Unit        string
	UnitPrice   int
	Amount      int // Math.Floor từng dòng, có thể âm (DEPOSIT_APPLY, DISCOUNT)
	SortOrder   int
}

// InvoiceResult là kết quả tính toán hóa đơn.
type InvoiceResult struct {
	Lines       []LineItem
	TotalAmount int
}
