package billing

import (
	"testing"
)

func ptr[T any](v T) *T { return &v }

// --- helpers ---

func defaultContract() ContractSnapshot {
	return ContractSnapshot{
		RentPrice:        3_000_000,
		WaterBillingMode: "BY_METER",
	}
}

func defaultProperty() PropertySnapshot {
	return PropertySnapshot{
		ElectricUnitPrice:    4_000,
		WaterUnitPriceMeter:  15_000,
		WaterUnitPricePerson: 100_000,
	}
}

func fullMonthPeriod() PeriodSnapshot {
	return PeriodSnapshot{
		PeriodFrom:  "2026-11-01",
		PeriodTo:    "2026-11-30",
		ClosingDate: "2026-11-25",
		DaysInMonth: 30,
	}
}

func elecReading(prev, cur int) MeterReadingSnapshot {
	return MeterReadingSnapshot{PreviousIndex: prev, CurrentIndex: cur}
}

func waterReading(prev, cur int) *MeterReadingSnapshot {
	r := MeterReadingSnapshot{PreviousIndex: prev, CurrentIndex: cur}
	return &r
}

// --- tests ---

func TestFullMonth_ByMeter(t *testing.T) {
	result := Calculate(InvoiceInput{
		Contract:        defaultContract(),
		Property:        defaultProperty(),
		Period:          fullMonthPeriod(),
		ElectricReading: elecReading(100, 200), // 100 kWh × 4000 = 400_000
		WaterReading:    waterReading(50, 60),  // 10 m³ × 15000 = 150_000
	})

	if result.TotalAmount != 3_550_000 {
		t.Errorf("expected 3_550_000, got %d", result.TotalAmount)
	}
	if len(result.Lines) != 3 {
		t.Errorf("expected 3 lines, got %d", len(result.Lines))
	}
}

func TestFullMonth_ByPerson(t *testing.T) {
	contract := defaultContract()
	contract.WaterBillingMode = "BY_PERSON"

	occupants := []OccupantSnapshot{
		{MoveInDate: "2026-10-01", IsCountedForBilling: true},
		{MoveInDate: "2026-10-01", IsCountedForBilling: true},
		{MoveInDate: "2026-10-01", IsCountedForBilling: false}, // không tính
	}

	result := Calculate(InvoiceInput{
		Contract:        contract,
		Property:        defaultProperty(),
		Period:          fullMonthPeriod(),
		ElectricReading: elecReading(0, 100),
		Occupants:       occupants,
	})

	// Rent: 3_000_000 + Electric: 100×4000=400_000 + Water: 2×100_000=200_000 = 3_600_000
	if result.TotalAmount != 3_600_000 {
		t.Errorf("expected 3_600_000, got %d", result.TotalAmount)
	}
}

func TestPartialMonth_Rent(t *testing.T) {
	period := PeriodSnapshot{
		PeriodFrom:  "2026-11-15",
		PeriodTo:    "2026-11-30",
		ClosingDate: "2026-11-25",
		DaysInMonth: 30,
	}

	result := Calculate(InvoiceInput{
		Contract:        defaultContract(),
		Property:        defaultProperty(),
		Period:          period,
		ElectricReading: elecReading(0, 0),
		WaterReading:    waterReading(0, 0),
	})

	// Daily rate = floor(3_000_000 / 30) = 100_000
	// 16 ngày (15 đến 30 inclusive) × 100_000 = 1_600_000
	rentLine := result.Lines[0]
	if rentLine.Amount != 1_600_000 {
		t.Errorf("partial rent: expected 1_600_000, got %d", rentLine.Amount)
	}
}

func TestOccupantCountOverride(t *testing.T) {
	contract := defaultContract()
	contract.WaterBillingMode = "BY_PERSON"
	contract.BillingOccupantCountOverride = ptr(3)

	result := Calculate(InvoiceInput{
		Contract:        contract,
		Property:        defaultProperty(),
		Period:          fullMonthPeriod(),
		ElectricReading: elecReading(0, 0),
		Occupants:       []OccupantSnapshot{{MoveInDate: "2026-01-01", IsCountedForBilling: true}},
	})

	// Water = 3 × 100_000 = 300_000 (override ignores actual occupant list)
	waterLine := result.Lines[2]
	if waterLine.Amount != 300_000 {
		t.Errorf("override count: expected 300_000, got %d", waterLine.Amount)
	}
}

func TestMeterReplacement(t *testing.T) {
	reading := MeterReadingSnapshot{
		PreviousIndex:          80,
		CurrentIndex:           30,
		MeterWasReplaced:       true,
		IndexBeforeReplacement: ptr(100), // consumption = (100-80) + 30 = 50
	}

	consumption := calcConsumption(reading)
	if consumption != 50 {
		t.Errorf("meter replacement: expected 50, got %d", consumption)
	}
}

func TestService_FixedCharge(t *testing.T) {
	services := []ServiceSnapshot{
		{Name: "Internet", UnitPrice: 150_000, Quantity: 1},
		{Name: "Rác", UnitPrice: 30_000, Quantity: 2},
	}

	result := Calculate(InvoiceInput{
		Contract:        defaultContract(),
		Property:        defaultProperty(),
		Period:          fullMonthPeriod(),
		ElectricReading: elecReading(0, 0),
		WaterReading:    waterReading(0, 0),
		Services:        services,
	})

	// Internet: 150_000 + Rác: 60_000 = 210_000 extra
	if len(result.Lines) != 5 {
		t.Errorf("expected 5 lines (rent+elec+water+2 services), got %d", len(result.Lines))
	}
	if result.Lines[3].Amount != 150_000 {
		t.Errorf("internet: expected 150_000, got %d", result.Lines[3].Amount)
	}
	if result.Lines[4].Amount != 60_000 {
		t.Errorf("rác: expected 60_000, got %d", result.Lines[4].Amount)
	}
}

func TestOccupant_MoveOutOnClosingDate_StillCounts(t *testing.T) {
	occupants := []OccupantSnapshot{
		{MoveInDate: "2026-11-01", MoveOutDate: ptr("2026-11-25"), IsCountedForBilling: true},
	}
	// closingDate = "2026-11-25" → người này rời đúng ngày closing → vẫn đếm
	count := countBillableOccupants(occupants, "2026-11-25", nil)
	if count != 1 {
		t.Errorf("move out on closing date: expected 1, got %d", count)
	}
}

func TestOccupant_MoveOutBeforeClosing_NotCounted(t *testing.T) {
	occupants := []OccupantSnapshot{
		{MoveInDate: "2026-11-01", MoveOutDate: ptr("2026-11-20"), IsCountedForBilling: true},
	}
	count := countBillableOccupants(occupants, "2026-11-25", nil)
	if count != 0 {
		t.Errorf("moved out before closing: expected 0, got %d", count)
	}
}

func TestElectricUnitPriceOverride(t *testing.T) {
	contract := defaultContract()
	contract.ElectricUnitPriceOverride = ptr(5_000) // override 4000 → 5000

	result := Calculate(InvoiceInput{
		Contract:        contract,
		Property:        defaultProperty(),
		Period:          fullMonthPeriod(),
		ElectricReading: elecReading(0, 100), // 100 × 5000 = 500_000
		WaterReading:    waterReading(0, 0),
	})

	elecLine := result.Lines[1]
	if elecLine.Amount != 500_000 {
		t.Errorf("electric override: expected 500_000, got %d", elecLine.Amount)
	}
}

func TestExtraLines(t *testing.T) {
	extra := []ExtraLineInput{
		{
			LineType:    "DISCOUNT",
			Description: "Giảm giá tháng đầu",
			Quantity:    1,
			Unit:        "lần",
			UnitPrice:   -500_000,
			Amount:      -500_000,
		},
	}

	result := Calculate(InvoiceInput{
		Contract:        defaultContract(),
		Property:        defaultProperty(),
		Period:          fullMonthPeriod(),
		ElectricReading: elecReading(0, 0),
		WaterReading:    waterReading(0, 0),
		ExtraLines:      extra,
	})

	// 3_000_000 + 0 + 0 - 500_000 = 2_500_000
	if result.TotalAmount != 2_500_000 {
		t.Errorf("extra discount: expected 2_500_000, got %d", result.TotalAmount)
	}
}
