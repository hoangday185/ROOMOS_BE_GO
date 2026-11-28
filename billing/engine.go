// Package billing chứa pure Go functions tính tiền hóa đơn — không import DB hay framework.
// Mọi logic tính tiền trong hệ thống PHẢI đi qua package này.
package billing

import (
	"fmt"
	"math"
)

// Calculate tính toán các dòng hóa đơn từ dữ liệu đầu vào.
// Thứ tự dòng: Tiền thuê → Điện → Nước → Dịch vụ → Extra lines.
func Calculate(input InvoiceInput) InvoiceResult {
	var lines []LineItem
	sortOrder := 0

	nextOrder := func() int {
		sortOrder++
		return sortOrder
	}

	// Dòng 1: Tiền thuê
	rentLine := calcRent(input.Contract.RentPrice, input.Period)
	rentLine.SortOrder = nextOrder()
	lines = append(lines, rentLine)

	// Dòng 2: Tiền điện
	elecConsumption := calcConsumption(input.ElectricReading)
	elecUnitPrice := input.Property.ElectricUnitPrice
	if input.Contract.ElectricUnitPriceOverride != nil {
		elecUnitPrice = *input.Contract.ElectricUnitPriceOverride
	}
	elecAmount := floorInt(elecConsumption * elecUnitPrice)
	lines = append(lines, LineItem{
		LineType:    "ELECTRIC",
		Description: fmt.Sprintf("Điện %d số × %s đ/số", elecConsumption, formatMoney(elecUnitPrice)),
		Quantity:    elecConsumption,
		Unit:        "kWh",
		UnitPrice:   elecUnitPrice,
		Amount:      elecAmount,
		SortOrder:   nextOrder(),
	})

	// Dòng 3: Tiền nước
	waterUnitPrice := input.Property.WaterUnitPriceMeter
	if input.Contract.WaterUnitPriceOverride != nil {
		waterUnitPrice = *input.Contract.WaterUnitPriceOverride
	}

	if input.Contract.WaterBillingMode == "BY_METER" && input.WaterReading != nil {
		waterConsumption := calcConsumption(*input.WaterReading)
		waterAmount := floorInt(waterConsumption * waterUnitPrice)
		lines = append(lines, LineItem{
			LineType:    "WATER_METER",
			Description: fmt.Sprintf("Nước %d m³ × %s đ/m³", waterConsumption, formatMoney(waterUnitPrice)),
			Quantity:    waterConsumption,
			Unit:        "m³",
			UnitPrice:   waterUnitPrice,
			Amount:      waterAmount,
			SortOrder:   nextOrder(),
		})
	} else if input.Contract.WaterBillingMode == "BY_PERSON" {
		personCount := countBillableOccupants(input.Occupants, input.Period.ClosingDate, input.Contract.BillingOccupantCountOverride)
		personWaterPrice := input.Property.WaterUnitPricePerson
		if input.Contract.WaterUnitPriceOverride != nil {
			personWaterPrice = *input.Contract.WaterUnitPriceOverride
		}
		waterAmount := floorInt(personCount * personWaterPrice)
		lines = append(lines, LineItem{
			LineType:    "WATER_PERSON",
			Description: fmt.Sprintf("Nước %d người × %s đ/người", personCount, formatMoney(personWaterPrice)),
			Quantity:    personCount,
			Unit:        "người",
			UnitPrice:   personWaterPrice,
			Amount:      waterAmount,
			SortOrder:   nextOrder(),
		})
	}

	// Dòng 4+: Dịch vụ (theo DBML D10: amount = unitPrice × quantity)
	for _, svc := range input.Services {
		amount := floorInt(svc.UnitPrice * svc.Quantity)
		lines = append(lines, LineItem{
			LineType:    "SERVICE",
			Description: svc.Name,
			Quantity:    svc.Quantity,
			Unit:        "lần",
			UnitPrice:   svc.UnitPrice,
			Amount:      amount,
			SortOrder:   nextOrder(),
		})
	}

	// Dòng cuối: Extra lines (giảm giá, trừ cọc...)
	for _, extra := range input.ExtraLines {
		lines = append(lines, LineItem{
			LineType:    extra.LineType,
			Description: extra.Description,
			Quantity:    extra.Quantity,
			Unit:        extra.Unit,
			UnitPrice:   extra.UnitPrice,
			Amount:      extra.Amount, // extra lines giữ nguyên amount do caller cung cấp
			SortOrder:   nextOrder(),
		})
	}

	// Tổng = cộng các dòng; KHÔNG làm tròn ở tổng (quy tắc CLAUDE.md)
	total := 0
	for _, l := range lines {
		total += l.Amount
	}

	return InvoiceResult{
		Lines:       lines,
		TotalAmount: total,
	}
}

// calcConsumption tính lượng tiêu thụ từ chỉ số công tơ.
// Trường hợp thay công tơ: consumption = indexBeforeReplacement - previous + current.
func calcConsumption(r MeterReadingSnapshot) int {
	if r.MeterWasReplaced && r.IndexBeforeReplacement != nil {
		return (*r.IndexBeforeReplacement - r.PreviousIndex) + r.CurrentIndex
	}
	return r.CurrentIndex - r.PreviousIndex
}

// calcRent tính tiền thuê cho một kỳ.
// Toàn kỳ: dùng nguyên rentPrice. Kỳ lẻ: floor(rentPrice/daysInMonth) × occupiedDays.
func calcRent(rentPrice int, period PeriodSnapshot) LineItem {
	daysFrom := dateToInt(period.PeriodFrom)
	daysTo := dateToInt(period.PeriodTo)
	daysInPeriod := daysTo - daysFrom + 1 // inclusive cả hai đầu

	var amount int
	var description string

	if daysInPeriod >= period.DaysInMonth {
		amount = rentPrice
		description = "Tiền thuê"
	} else {
		dailyRate := floorInt(rentPrice / period.DaysInMonth)
		amount = floorInt(dailyRate * daysInPeriod)
		description = fmt.Sprintf("Tiền thuê %d ngày (tính từ %s)", daysInPeriod, period.PeriodFrom)
	}

	return LineItem{
		LineType:    "RENT",
		Description: description,
		Quantity:    1,
		Unit:        "tháng",
		UnitPrice:   rentPrice,
		Amount:      amount,
	}
}

// countBillableOccupants đếm số người tính tiền nước BY_PERSON.
// Người được tính: billable = true VÀ còn ở tại closingDate
// (moveInDate <= closingDate AND moveOutDate IS NULL OR moveOutDate >= closingDate).
// Quy tắc: người rời đúng ngày closingDate vẫn được đếm.
func countBillableOccupants(occupants []OccupantSnapshot, closingDate string, override *int) int {
	if override != nil {
		return *override
	}
	count := 0
	for _, o := range occupants {
		if !o.IsCountedForBilling {
			continue
		}
		if o.MoveInDate > closingDate {
			continue
		}
		if o.MoveOutDate != nil && *o.MoveOutDate < closingDate {
			continue
		}
		count++
	}
	return count
}

// floorInt áp dụng math.Floor cho phép nhân số nguyên (tránh float rounding khi nhân).
// Theo CLAUDE.md: làm tròn Math.floor từng dòng, áp dụng ở TỪNG DÒNG.
func floorInt(v int) int {
	return int(math.Floor(float64(v)))
}

// dateToInt chuyển "YYYY-MM-DD" sang số ngày tính từ epoch gần đúng (chỉ dùng để so sánh
// khoảng cách ngày, không cần chính xác tuyệt đối).
func dateToInt(date string) int {
	// Parse "YYYY-MM-DD" thủ công để tránh phụ thuộc timezone (theo CLAUDE.md)
	if len(date) < 10 {
		return 0
	}
	y := atoi(date[0:4])
	m := atoi(date[5:7])
	d := atoi(date[8:10])

	// Thuật toán Julian Day Number đơn giản hóa
	a := (14 - m) / 12
	yr := y + 4800 - a
	mr := m + 12*a - 3
	return d + (153*mr+2)/5 + 365*yr + yr/4 - yr/100 + yr/400 - 32045
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func formatMoney(v int) string {
	return fmt.Sprintf("%d", v)
}
