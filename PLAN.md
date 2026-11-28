# Kế hoạch scaffold Go backend — RoomOS

> Tham chiếu chi tiết: `docs/be-go-scaffold-plan.md`
> Cập nhật lần cuối: 2026-11-16

---

## Tổng quan tiến độ

```
Phase 0  ✅ Khởi tạo project (go.mod, Makefile, config, main.go, sqlc.yaml)
Phase 1  ✅ SQL migrations (000001–000006 up/down)
Phase 2  ✅ pkg/ infrastructure (response, apperror, middleware, pagination)
Phase 3a ✅ billing/ package + 10 unit tests (tất cả PASS)
Phase 3b ✅ Auth — build OK
Phase 3c ✅ Property + Room — build OK
Phase 3d ✅ Person + ServiceItem — build OK
Phase 3e ✅ BillingPeriod + MeterReading — build OK
Phase 3f ✅ Contract — build OK
Phase 3g ✅ Invoice — build OK (fix: xóa uuidStr trùng, bỏ import fmt thừa)
Phase 3h ✅ Payment — build OK (fix: xóa uuidStr trùng, bỏ import fmt thừa)
Phase 4  ✅ Wire tất cả vào cmd/api/main.go — go build ./... PASS, go test ./... PASS
```

> **Toàn bộ project build sạch.** `go build ./...` và `go test ./...` đều pass.

---

## Files đã tạo

### Cấu trúc thư mục
```
roomos-api/
├── cmd/api/main.go              ✅ skeleton + graceful shutdown
├── config/config.go             ✅ envconfig (PORT, POSTGRES_DSN, JWT_*)
├── sqlc.yaml                    ✅
├── Makefile                     ✅ run, build, test, migrate-up/down, sqlc-gen
├── .env.example                 ✅
├── go.mod / go.sum              ✅ dependencies installed
│
├── billing/
│   ├── types.go                 ✅ InvoiceInput, LineItem, InvoiceResult + snapshots
│   ├── engine.go                ✅ Calculate(), calcRent(), calcConsumption(), countBillableOccupants()
│   └── engine_test.go           ✅ 10 tests PASS
│
├── pkg/
│   ├── apperror/apperror.go     ✅ ErrNotFound/Unauthorized/Forbidden/Conflict/BadRequest/Unprocessable/Internal
│   ├── response/response.go     ✅ OK(), Created(), Error()
│   ├── middleware/auth.go       ✅ Auth(), OptionalAuth(), GetClaims(), RequireRole()
│   ├── middleware/logger.go     ✅ zap request logging
│   └── pagination/pagination.go ✅ FromQuery(), NewMeta(), PagedResult[T]
│
├── db/
│   ├── migrations/              ✅ 12 files (6 pairs up/down)
│   │   ├── 000001_init_schema.{up,down}.sql
│   │   ├── 000002_add_accounts.{up,down}.sql
│   │   ├── 000003_add_telegram_fields.{up,down}.sql
│   │   ├── 000004_add_room_display_order.{up,down}.sql
│   │   ├── 000005_add_property_owner.{up,down}.sql
│   │   └── 000006_add_public_token.{up,down}.sql
│   └── queries/                 ✅ SQL queries cho tất cả modules
│       ├── auth.sql, property.sql, room.sql, person.sql
│       ├── service_item.sql, billing_period.sql, meter_reading.sql
│       ├── contract.sql, invoice.sql, payment.sql
│
├── internal/
│   ├── auth/           🔄 4 files — cần verify build
│   ├── property/       🔄 4 files — cần verify build
│   ├── room/           🔄 4 files — cần verify build
│   ├── person/         🔄 4 files — cần verify build
│   ├── service_item/   🔄 4 files — cần verify build
│   ├── billing_period/ 🔄 4 files — cần verify build
│   ├── meter_reading/  🔄 4 files — cần verify build
│   ├── contract/       ⚠️  4 files — CÓ LỖI sai tên cột (xem mục fix bên dưới)
│   ├── invoice/        🔄 4 files — cần verify build
│   └── payment/        🔄 4 files — cần verify build
│
└── sqlc/            ⏳ chưa chạy sqlc generate (cần sqlc installed)
```

---

## Việc cần làm tiếp theo (ưu tiên theo thứ tự)

### 1. Verify build
```powershell
cd D:\RoomOS\roomos-api
go build ./...
```
Dự kiến lỗi ở: `internal/contract/` (sai tên cột).  
Fix contract/ trước khi tiếp tục các module khác.

### 2. Fix internal/contract/
**Lỗi đã biết trong repository.go:**
- `move_in_date` → đổi thành `start_date`
- `move_out_date` → đổi thành `actual_end_date`
- INSERT thiếu `contract_code` (bắt buộc, UNIQUE) và `property_id` (NOT NULL)
- Struct `Contract` thiếu trường `ContractCode`, `PropertyID`
- Status: 'TERMINATED' không tồn tại trong DB, phải dùng 'ENDED'

**Còn thiếu:**
- `internal/contract/service.go` — chưa viết
- `internal/contract/handler.go` — chưa viết

### 3. Viết Go files cho invoice/ và payment/
Chưa có file nào, cần viết đủ 4 files mỗi module:
- `internal/invoice/` — dto.go, repository.go, service.go (gọi billing.Calculate()), handler.go
- `internal/payment/` — dto.go, repository.go, service.go (cập nhật trạng thái hóa đơn), handler.go

### 4. Wire main.go
Sau khi tất cả modules xong:
```go
// cmd/api/main.go — setupRouter()
authRepo := auth.NewRepository(pool)
authSvc  := auth.NewService(authRepo, cfg)
authH    := auth.NewHandler(authSvc)
authH.RegisterRoutes(api)
// ... tương tự cho các modules khác
```

### 5. (Optional) Chạy sqlc generate
Cài sqlc: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
Rồi: `sqlc generate` trong `roomos-api/`

---

## Lưu ý kỹ thuật quan trọng

### Vấn đề với sub-agents
- **Sub-agents bị block Write tool** — không tự authorize file creation được
- Giải pháp: orchestrator (Claude Code chính) tự viết file, hoặc cấp quyền Write cho agents trong `.claude/settings.json`
- Agent `a7f9dbf86a4de3408` đang chạy background (7 modules) — có thể bị block, kiểm tra kết quả

### Model selection
- Hiện tại: tất cả agents dùng default Sonnet 4.6
- Cho tasks phức tạp (Contract, Invoice): có thể dùng `model: "opus"` khi spawn
- Cho tasks đơn giản (Person CRUD, ServiceItem): `model: "haiku"` đủ

### Quy ước bắt buộc (từ CLAUDE.md)
- Tiền: `int` (integer VND), không float
- Ngày thuần (date_of_birth, start_date, reading_date): `string` kiểu "YYYY-MM-DD"
- Timestamp (created_at, paid_at): `pgtype.Timestamptz`
- UUID trong struct: `pgtype.UUID`, helper `uuidStr(b [16]byte) string`
- Error: `apperror.New(apperror.ErrXxx, "tiếng Việt")`
- Transaction: `pool.BeginTx()` cho operations đụng nhiều bảng

### Business rules quan trọng chưa implement
- **BR-MT-06** (meter_reading): từ chối sửa nếu kỳ tiếp theo đã có chỉ số
- **Contract**: phải có ≥1 occupant role=REPRESENTATIVE khi tạo
- **ContractOccupant**: KHÔNG BAO GIỜ xóa, chỉ set moveOutDate
- **Invoice status**: tính từ tổng Payment, không set thủ công
- **Invoice line items**: snapshot giá lúc phát hành, không đọc lại

---

## Dependencies Go đã cài
```
github.com/gin-gonic/gin
github.com/jackc/pgx/v5
github.com/golang-jwt/jwt/v5
golang.org/x/crypto (bcrypt)
go.uber.org/zap
github.com/kelseyhightower/envconfig
github.com/golang-migrate/migrate/v4
```
