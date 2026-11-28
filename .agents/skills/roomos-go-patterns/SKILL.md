---
name: roomos-go-patterns
description: Core Go patterns đặc thù của RoomOS backend (roomos-api/). Dùng khi viết bất kỳ file Go nào trong roomos-api/ — UUID, money, date, error handling, response, transaction với pgx. Đọc skill này TRƯỚC KHI viết bất kỳ file Go nào.
---

# RoomOS Go Core Patterns

## Thứ tự đọc skills khi bắt đầu task

1. **roomos-go-patterns** (file này) — đọc trước, luôn luôn
2. **roomos-go-module** — khi thêm module mới hoặc hiểu cấu trúc CQRS
3. **roomos-go-billing** — khi đụng đến billing/invoice/payment
4. **roomos-go-graphql** — khi thêm GraphQL cho module
5. **roomos-go-testing** — khi viết tests

---

## UUID — pgtype.UUID

pgx v5 trả UUID từ DB dưới dạng `pgtype.UUID{Bytes: [16]byte, Valid: bool}`.
Helper `uuidToStr()` / `uuidStr()` PHẢI có trong mỗi package cần convert:

```go
func uuidToStr(b [16]byte) string {
    return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
        b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
```

Đặt helper này trong `dto.go` của mỗi module.
Khi truyền UUID vào SQL query: dùng `$1::uuid` (không dùng pgtype.UUID làm param).

---

## Tiền — integer VND

```go
// ĐÚNG: int, Math.Floor TỪNG DÒNG
amount := int(math.Floor(float64(quantity * unitPrice)))

// SAI: float64, decimal, round ở tổng
```

Báo cáo tổng nhiều invoice → ép sang `bigint` trong SQL:
```sql
SELECT COALESCE(SUM(total_amount::bigint), 0) FROM invoices WHERE ...
```

---

## Ngày tháng — string "YYYY-MM-DD"

```go
// Trường date-only: string, KHÔNG phải time.Time
type Contract struct {
    StartDate string  // cột date trong DB, trả về "YYYY-MM-DD"
    EndDate   *string // nullable date
    CreatedAt pgtype.Timestamptz // cột timestamptz — có giờ, dùng kiểu này
}

// So sánh date: string comparison hợp lệ với "YYYY-MM-DD"
if startDate <= closingDate { ... }
```

---

## Error Handling — apperror

```go
import "github.com/roomos/api/pkg/apperror"

// Tạo error — message tiếng Việt
return nil, apperror.New(apperror.ErrNotFound,      "Không tìm thấy hợp đồng")
return nil, apperror.New(apperror.ErrConflict,      "Hóa đơn không ở trạng thái DRAFT")
return nil, apperror.New(apperror.ErrBadRequest,    "Ngày kết thúc phải sau ngày bắt đầu")
return nil, apperror.New(apperror.ErrForbidden,     "Không có quyền thực hiện")
return nil, apperror.New(apperror.ErrUnauthorized,  "Chưa đăng nhập")
return nil, apperror.New(apperror.ErrInternal,      "Lỗi hệ thống")

// Phân biệt pgx.ErrNoRows
if err == pgx.ErrNoRows {
    return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy X")
}
```

Các error types: `ErrNotFound(404)`, `ErrUnauthorized(401)`, `ErrForbidden(403)`,
`ErrConflict(409)`, `ErrBadRequest(400)`, `ErrUnprocessable(422)`, `ErrInternal(500)`.

---

## Response — pkg/response

```go
import "github.com/roomos/api/pkg/response"

// Trong Gin handler:
response.OK(c, "Thành công", data)         // 200
response.Created(c, "Tạo thành công", data) // 201
response.Error(c, err)                      // map AppError → HTTP status tự động
```

---

## Transaction — pgx

```go
// Mọi operation đụng nhiều bảng PHẢI dùng transaction
func (r *Repository) CreateWithLines(ctx context.Context, ...) (*Entity, error) {
    tx, err := r.db.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx) //nolint:errcheck

    // ... queries ...

    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }
    return entity, nil
}
```

---

## Scan helper pattern

```go
// Nhận interface để dùng được cả QueryRow lẫn rows.Next()
func scanEntity(row interface{ Scan(...interface{}) error }) (*Entity, error) {
    var e Entity
    err := row.Scan(&e.ID, &e.Name, ...)
    return &e, err
}
```

---

## Auth trong Gin handler vs GraphQL resolver

```go
// Gin handler — dùng GetClaims(c *gin.Context)
claims, ok := middleware.GetClaims(c)

// GraphQL resolver — dùng GetClaimsFromCtx(ctx context.Context)
claims, ok := middleware.GetClaimsFromCtx(ctx)
```

---

## Cấm tuyệt đối

- Không dùng `any`
- Không viết logic tính tiền ngoài `billing/` package
- Không để file dài quá 300 dòng
- Không dùng `synchronize: true` (TypeORM — không apply ở Go nhưng nhắc để không nhầm)
- `billing/` package không được import `pgx`, `gin`, hay bất cứ thứ gì ngoài stdlib
