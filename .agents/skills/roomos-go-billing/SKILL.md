---
name: roomos-go-billing
description: Quy tắc bất biến của billing engine trong roomos-api/billing/. Dùng khi đọc, sửa billing/engine.go hoặc viết invoice/payment module. Đọc TRƯỚC KHI đụng bất kỳ thứ gì liên quan đến tiền, hóa đơn, chỉ số công tơ.
---

# RoomOS Go Billing Engine

## Vị trí trong thứ tự code

Billing engine là dependency của `invoice` module.
Thứ tự khi implement invoice:

```
billing/types.go      ← đọc để hiểu InvoiceInput struct
billing/engine.go     ← đọc để hiểu Calculate() output
     ↓
internal/invoice/repository.go   ← Create() gọi billing.Calculate() trước khi INSERT
internal/invoice/queries.go
internal/invoice/commands.go     ← Create command build InvoiceInput rồi gọi billing.Calculate()
internal/invoice/handler.go
```

---

## Quy tắc bất khả xâm phạm

**`billing/` là pure Go — không được import bất kỳ thứ gì ngoài stdlib.**

```go
// billing/engine.go — CHỈ được import stdlib
import (
    "fmt"
    "math"
)
// CẤM: pgx, gin, zap, internal/...
```

Lý do: billing phải test được không cần DB hay HTTP server.

---

## Interface duy nhất: billing.Calculate()

```go
result := billing.Calculate(input)
// result.Lines       — []LineItem (các dòng đã tính, có SortOrder)
// result.TotalAmount — int (tổng, KHÔNG làm tròn thêm)
```

Caller (thường `invoice.CommandHandler.Create`) phải:
1. Fetch tất cả dữ liệu cần thiết từ DB
2. Build `billing.InvoiceInput`
3. Gọi `billing.Calculate(input)`
4. Truyền `result` vào `invoice.Repository.Create()`

---

## Thứ tự build InvoiceInput (quan trọng — snapshot tại thời điểm phát hành)

```go
// Trong invoice.CommandHandler.Create():

// 1. Lấy contract (chứa rentPrice — KHÔNG lấy từ bảng rooms)
contract, _ := contractRepo.GetByID(ctx, contractID)

// 2. Lấy property (chứa đơn giá điện/nước mặc định)
property, _ := propertyRepo.GetByID(ctx, contract.PropertyID)

// 3. Lấy billing period
period, _ := billingPeriodRepo.GetByID(ctx, billingPeriodID)

// 4. Lấy meter readings của kỳ này
elecReading, _ := meterReadingRepo.GetByPeriod(ctx, contractID, "ELECTRIC", billingPeriodID)
waterReading, _ := meterReadingRepo.GetByPeriod(ctx, contractID, "WATER", billingPeriodID)

// 5. Lấy occupants
occupants, _ := contractRepo.ListOccupants(ctx, contractID)

// 6. Lấy services đính kèm contract
services, _ := contractRepo.ListServices(ctx, contractID)

// 7. Build input — TẤT CẢ dữ liệu đã fetch xong, KHÔNG để Calculate() tự fetch
input := billing.InvoiceInput{
    Contract: billing.ContractSnapshot{
        RentPrice:        contract.RentPrice,  // từ contracts.rent_price — KHÔNG từ rooms
        WaterBillingMode: contract.WaterBillingMode,
        ElectricUnitPriceOverride: contract.ElectricUnitPriceOverride,
    },
    Property: billing.PropertySnapshot{
        ElectricUnitPrice:    property.ElectricUnitPrice,
        WaterUnitPriceMeter:  property.WaterUnitPriceMeter,
        WaterUnitPricePerson: property.WaterUnitPricePerson,
    },
    Period: billing.PeriodSnapshot{
        PeriodFrom:  period.PeriodFrom,   // "YYYY-MM-DD"
        PeriodTo:    period.PeriodTo,
        ClosingDate: period.ClosingDate,
        DaysInMonth: period.DaysInMonth,
    },
    ElectricReading: billing.MeterReadingSnapshot{
        PreviousIndex: elecReading.PreviousIndex,
        CurrentIndex:  elecReading.CurrentIndex,
    },
    WaterReading: waterReadingSnapshot, // nil nếu BY_PERSON
    Occupants:    occupantSnapshots,
    Services:     serviceSnapshots,
}

result := billing.Calculate(input)
// Truyền result vào repo.Create() — KHÔNG tính lại
inv, _ := invoiceRepo.Create(ctx, contractID, billingPeriodID, result)
```

---

## Quy tắc làm tròn tiền

```go
// ĐÚNG: Math.Floor TỪNG DÒNG (trong billing/engine.go)
amount := int(math.Floor(float64(quantity * unitPrice)))

// SAI: làm tròn ở tổng
total = int(math.Round(float64(total))) // KHÔNG
```

---

## Thứ tự dòng trong hóa đơn

| SortOrder | LineType | Mô tả |
|---|---|---|
| 1 | RENT | Tiền thuê (toàn kỳ hoặc tính ngày) |
| 2 | ELECTRIC | Điện kWh × đơn giá |
| 3 | WATER_METER hoặc WATER_PERSON | Nước |
| 4+ | SERVICE | Dịch vụ (loop) |
| cuối | EXTRA_* | Giảm giá, trừ cọc, v.v. |

---

## Business rules không được vi phạm

**BR-INV-01**: Giá thuê lấy từ `contract.rent_price` — KHÔNG từ `rooms.base_price`.

**BR-INV-02**: Đơn giá snapshot vào từng `invoice_line_items` lúc phát hành.
Sau khi phát hành, không đọc lại cấu hình. Không sửa line items.

**BR-INV-03**: `invoice.status` KHÔNG set thủ công. Tính lại từ tổng Payment:
- `paid_amount == 0` → ISSUED
- `0 < paid_amount < total_amount` → PARTIAL
- `paid_amount >= total_amount` → PAID

**BR-MT-06**: Từ chối sửa meter reading nếu kỳ tiếp theo đã có chỉ số:
```go
next, _ := repo.GetNextReading(ctx, meterID, currentDate)
if next != nil {
    return apperror.New(apperror.ErrConflict,
        "Không thể sửa chỉ số khi kỳ tiếp theo đã được ghi nhận")
}
```

**BR-OCC-01**: `contract_occupants` KHÔNG BAO GIỜ bị xóa. Chỉ điền `move_out_date`.
