---
name: roomos-go-testing
description: Testing patterns cho roomos-api/. Dùng khi viết tests — unit test billing (pure function), integration test repository với pgx real DB, table-driven tests. Chứa thứ tự viết test file và vị trí đặt file.
---

# RoomOS Go Testing Patterns

## Vị trí test file và thứ tự viết

```
Viết test SAU KHI có implementation:

billing/engine_test.go          ← unit test, không cần DB, viết ngay sau billing/engine.go
internal/<module>/queries_test.go   ← integration test QueryHandler (cần DB)
internal/<module>/commands_test.go  ← integration test CommandHandler (cần DB)
```

Chạy unit test trước để verify logic, integration test sau khi có DB.

---

## Hai loại test

| Loại | File | DB? | Chạy |
|---|---|---|---|
| Unit | `billing/engine_test.go` | Không | `go test ./billing/...` |
| Integration | `internal/<module>/*_test.go` | Có | `TEST_DATABASE_URL=... go test ./...` |

---

## Unit test — billing engine

Dùng package `billing_test` (external test package) để test qua public API.
Tạo helper `makeBaseInput()` để tránh lặp.

```go
// billing/engine_test.go
package billing_test

import (
    "testing"
    "github.com/roomos/api/billing"
)

// makeBaseInput trả về InvoiceInput đủ fields — override từng field trong test case
func makeBaseInput() billing.InvoiceInput {
    return billing.InvoiceInput{
        Contract: billing.ContractSnapshot{
            RentPrice:        3_000_000,
            WaterBillingMode: "BY_METER",
        },
        Property: billing.PropertySnapshot{
            ElectricUnitPrice:   4_000,
            WaterUnitPriceMeter: 15_000,
        },
        Period: billing.PeriodSnapshot{
            PeriodFrom:  "2026-01-01",
            PeriodTo:    "2026-01-31",
            ClosingDate: "2026-01-25",
            DaysInMonth: 31,
        },
        ElectricReading: billing.MeterReadingSnapshot{
            PreviousIndex: 100,
            CurrentIndex:  150,
        },
    }
}

func TestCalculate_FullMonth(t *testing.T) {
    result := billing.Calculate(makeBaseInput())

    if result.Lines[0].LineType != "RENT" {
        t.Errorf("line 0: got %s, want RENT", result.Lines[0].LineType)
    }
    if result.Lines[0].Amount != 3_000_000 {
        t.Errorf("tiền thuê: got %d, want 3_000_000", result.Lines[0].Amount)
    }
    // Điện: 50 kWh × 4000 = 200_000
    if result.Lines[1].Amount != 200_000 {
        t.Errorf("tiền điện: got %d, want 200_000", result.Lines[1].Amount)
    }
}
```

---

## Table-driven test — chuẩn Go

Dùng khi có nhiều cases biến thể (tiền thuê pro-rated, water BY_PERSON vs BY_METER,...):

```go
func TestCalculate_ProRatedRent(t *testing.T) {
    tests := []struct {
        name        string
        periodFrom  string
        periodTo    string
        daysInMonth int
        wantAmount  int
    }{
        {
            name:        "toàn tháng 31 ngày",
            periodFrom:  "2026-01-01",
            periodTo:    "2026-01-31",
            daysInMonth: 31,
            wantAmount:  3_000_000,
        },
        {
            name:        "15 ngày đầu tháng",
            periodFrom:  "2026-01-01",
            periodTo:    "2026-01-15",
            daysInMonth: 31,
            // floor(3_000_000/31) = 96_774; 96_774 × 15 = 1_451_610
            wantAmount: 1_451_610,
        },
        {
            name:        "nửa cuối tháng 28 ngày",
            periodFrom:  "2026-02-15",
            periodTo:    "2026-02-28",
            daysInMonth: 28,
            // floor(3_000_000/28) = 107_142; 107_142 × 14 = 1_499_988
            wantAmount: 1_499_988,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            input := makeBaseInput()
            input.Period.PeriodFrom = tt.periodFrom
            input.Period.PeriodTo = tt.periodTo
            input.Period.DaysInMonth = tt.daysInMonth

            result := billing.Calculate(input)
            if result.Lines[0].Amount != tt.wantAmount {
                t.Errorf("got %d, want %d", result.Lines[0].Amount, tt.wantAmount)
            }
        })
    }
}
```

---

## Integration test — CQRS QueryHandler/CommandHandler

```go
// internal/<module>/queries_test.go
package <module>_test

import (
    "context"
    "os"
    "testing"

    "github.com/jackc/pgx/v5/pgxpool"
)

// getTestDB skip nếu không có TEST_DATABASE_URL
func getTestDB(t *testing.T) *pgxpool.Pool {
    t.Helper()
    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" {
        t.Skip("TEST_DATABASE_URL không được set")
    }
    pool, err := pgxpool.New(context.Background(), dsn)
    if err != nil {
        t.Fatalf("kết nối DB thất bại: %v", err)
    }
    t.Cleanup(pool.Close)
    return pool
}

func TestQueryHandler_GetByID_NotFound(t *testing.T) {
    pool := getTestDB(t)
    qh := NewQueryHandler(NewRepository(pool))

    _, err := qh.GetByID(context.Background(), GetByIDQuery{
        ID:      "00000000-0000-0000-0000-000000000000",
        OwnerID: "any",
    })
    if err == nil {
        t.Fatal("expect error, got nil")
    }
}

func TestCommandHandler_CreateAndGet(t *testing.T) {
    pool := getTestDB(t)
    repo := NewRepository(pool)
    qh  := NewQueryHandler(repo)
    ch  := NewCommandHandler(repo)

    created, err := ch.Create(context.Background(), CreateCommand{
        OwnerID: "test-owner-id",
        Name:    "Test Entity",
    })
    if err != nil {
        t.Fatalf("Create: %v", err)
    }
    if created.ID == "" {
        t.Fatal("ID không được rỗng")
    }

    fetched, err := qh.GetByID(context.Background(), GetByIDQuery{
        ID:      created.ID,
        OwnerID: "test-owner-id",
    })
    if err != nil {
        t.Fatalf("GetByID: %v", err)
    }
    if fetched.Name != "Test Entity" {
        t.Errorf("Name = %q, want %q", fetched.Name, "Test Entity")
    }
}
```

---

## Chạy tests

```bash
# Unit tests (không cần DB):
go test ./billing/... -v

# Một test cụ thể:
go test ./billing/... -run TestCalculate_FullMonth -v

# Integration tests (cần DB):
TEST_DATABASE_URL="postgres://roomos:roomos@localhost:5432/roomos_test" go test ./internal/... -v

# Race detector (luôn chạy trước khi commit):
go test -race ./billing/...

# Coverage:
go test ./billing/... -coverprofile=coverage.out && go tool cover -html=coverage.out
```

---

## Không dùng mock DB

Billing engine là pure function — test trực tiếp.
Integration test dùng real DB với `TEST_DATABASE_URL`.
Không dùng gomock hay testify/mock cho DB layer — dễ diverge với production SQL.
