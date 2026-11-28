# RoomOS API — Hướng dẫn viết code từng file

> Mọi module trong `internal/<tên_module>/` đều có cùng 4 file:
> `repository.go` → `dto.go` → `service.go` → `handler.go`
>
> Đọc theo thứ tự từ trên xuống khi thêm module mới.

---

## Cấu trúc một module

```
internal/
└── room/
    ├── repository.go   ← struct DB row + SQL queries
    ├── dto.go          ← request/response types + toResp()
    ├── service.go      ← business logic, validation nghiệp vụ
    └── handler.go      ← HTTP handler (Gin), bind JSON, gọi service
```

---

## 1. `repository.go` — Tầng dữ liệu

**Viết gì:** Struct ánh xạ row DB, kết nối pool, và các hàm SQL thuần.

**Quy tắc:**
- Struct DB dùng `pgtype.UUID`, `pgtype.Timestamptz` (không dùng `string` hay `time.Time` cho các kiểu này)
- Cột `date` trong Postgres trả về chuỗi `"YYYY-MM-DD"` → khai báo kiểu `string`, không phải `time.Time`
- Mọi thao tác đụng nhiều bảng → dùng transaction (`r.db.Begin`)
- Hàm chỉ trả `error` gốc (không wrap thành AppError) — tầng service xử lý lỗi
- Dùng `QueryRow` cho single-row, `Query` + vòng lặp cho multi-row
- Cột UUID trong query phải ép kiểu: `$1::uuid`

```go
package room

import (
    "context"

    "github.com/jackc/pgx/v5/pgtype"
    "github.com/jackc/pgx/v5/pgxpool"
)

// Room ánh xạ 1-1 với row trong bảng rooms.
type Room struct {
    ID                 pgtype.UUID
    PropertyID         pgtype.UUID
    RoomNumber         string
    Floor              *int
    BaseRentPrice      int
    RentalStatus       string
    IsUnderMaintenance bool
    CreatedAt          pgtype.Timestamptz
    UpdatedAt          pgtype.Timestamptz
}

type Repository struct {
    db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
    return &Repository{db: db}
}

// --- Single row ---

func (r *Repository) GetByID(ctx context.Context, id string) (*Room, error) {
    row := r.db.QueryRow(ctx,
        `SELECT id, property_id, room_number, floor, base_rent_price,
                rental_status, is_under_maintenance, created_at, updated_at
         FROM rooms WHERE id = $1::uuid LIMIT 1`, id)

    var rm Room
    if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor,
        &rm.BaseRentPrice, &rm.RentalStatus, &rm.IsUnderMaintenance,
        &rm.CreatedAt, &rm.UpdatedAt); err != nil {
        return nil, err // pgx.ErrNoRows nếu không tìm thấy
    }
    return &rm, nil
}

// --- Multi row ---

func (r *Repository) ListByProperty(ctx context.Context, propertyID string) ([]Room, error) {
    rows, err := r.db.Query(ctx,
        `SELECT id, property_id, room_number, floor, base_rent_price,
                rental_status, is_under_maintenance, created_at, updated_at
         FROM rooms WHERE property_id = $1::uuid
         ORDER BY floor NULLS LAST, room_number`, propertyID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []Room
    for rows.Next() {
        var rm Room
        if err := rows.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor,
            &rm.BaseRentPrice, &rm.RentalStatus, &rm.IsUnderMaintenance,
            &rm.CreatedAt, &rm.UpdatedAt); err != nil {
            return nil, err
        }
        list = append(list, rm)
    }
    return list, rows.Err()
}

// --- Write với RETURNING ---

func (r *Repository) Create(ctx context.Context, req CreateRoomReq) (*Room, error) {
    row := r.db.QueryRow(ctx,
        `INSERT INTO rooms (property_id, room_number, floor, base_rent_price)
         VALUES ($1::uuid, $2, $3, $4)
         RETURNING id, property_id, room_number, floor, base_rent_price,
                   rental_status, is_under_maintenance, created_at, updated_at`,
        req.PropertyID, req.RoomNumber, req.Floor, req.BaseRentPrice)

    var rm Room
    if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor,
        &rm.BaseRentPrice, &rm.RentalStatus, &rm.IsUnderMaintenance,
        &rm.CreatedAt, &rm.UpdatedAt); err != nil {
        return nil, err
    }
    return &rm, nil
}

// --- Partial update với COALESCE (chỉ cập nhật field không nil) ---

func (r *Repository) Update(ctx context.Context, id string, req UpdateRoomReq) (*Room, error) {
    row := r.db.QueryRow(ctx,
        `UPDATE rooms SET
           room_number    = COALESCE($2, room_number),
           floor          = COALESCE($3, floor),
           base_rent_price = COALESCE($4, base_rent_price),
           updated_at     = NOW()
         WHERE id = $1::uuid
         RETURNING id, property_id, room_number, floor, base_rent_price,
                   rental_status, is_under_maintenance, created_at, updated_at`,
        id, req.RoomNumber, req.Floor, req.BaseRentPrice)

    var rm Room
    if err := row.Scan(&rm.ID, &rm.PropertyID, &rm.RoomNumber, &rm.Floor,
        &rm.BaseRentPrice, &rm.RentalStatus, &rm.IsUnderMaintenance,
        &rm.CreatedAt, &rm.UpdatedAt); err != nil {
        return nil, err // pgx.ErrNoRows nếu id không tồn tại
    }
    return &rm, nil
}

// --- Transaction (thao tác nhiều bảng) ---

func (r *Repository) CreateWithOccupants(ctx context.Context, req CreateContractReq) (*Room, error) {
    tx, err := r.db.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx) //nolint:errcheck — rollback tự động nếu chưa Commit

    // bước 1
    row := tx.QueryRow(ctx, `INSERT INTO ... RETURNING ...`, ...)
    // bước 2
    _, err = tx.Exec(ctx, `INSERT INTO ...`, ...)
    if err != nil {
        return nil, err // Rollback tự kích hoạt qua defer
    }

    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }
    return &result, nil
}
```

**Những thứ KHÔNG viết trong repo:**
- Validation nghiệp vụ (không viết `if status == "PAID" return error` ở đây)
- Wrap lỗi thành `apperror` (để service làm)

---

## 2. `dto.go` — Dữ liệu vào/ra

**Viết gì:** Request struct (bind JSON), Response struct, hàm `toResp()` chuyển DB row → response.

**Quy tắc:**
- Request field bắt buộc: tag `binding:"required"`
- Request field tùy chọn: dùng con trỏ `*string`, `*int` (nil = không truyền)
- Response field UUID: dùng `string` (đã chuyển qua `uuidStr`)
- Response field date: dùng `string` (giữ nguyên "YYYY-MM-DD" từ DB)
- Hàm `uuidStr` đặt trong `dto.go` (hoặc file riêng trong package)

```go
package room

import "fmt"

// --- Request types ---

type CreateRoomReq struct {
    PropertyID    string  `json:"propertyId"    binding:"required"`
    RoomNumber    string  `json:"roomNumber"    binding:"required"`
    Floor         *int    `json:"floor"`                             // tùy chọn → con trỏ
    BaseRentPrice int     `json:"baseRentPrice" binding:"required,min=0"`
}

type UpdateRoomReq struct {
    RoomNumber    *string `json:"roomNumber"`    // nil = không đổi
    Floor         *int    `json:"floor"`
    BaseRentPrice *int    `json:"baseRentPrice"`
}

// --- Response type ---

type RoomResp struct {
    ID                 string  `json:"id"`
    PropertyID         string  `json:"propertyId"`
    RoomNumber         string  `json:"roomNumber"`
    Floor              *int    `json:"floor"`
    BaseRentPrice      int     `json:"baseRentPrice"`
    RentalStatus       string  `json:"rentalStatus"`
    IsUnderMaintenance bool    `json:"isUnderMaintenance"`
}

// toResp chuyển DB row → response gửi ra ngoài.
func toResp(rm Room) RoomResp {
    return RoomResp{
        ID:                 uuidStr(rm.ID.Bytes),
        PropertyID:         uuidStr(rm.PropertyID.Bytes),
        RoomNumber:         rm.RoomNumber,
        Floor:              rm.Floor,
        BaseRentPrice:      rm.BaseRentPrice,
        RentalStatus:       rm.RentalStatus,
        IsUnderMaintenance: rm.IsUnderMaintenance,
    }
}

// uuidStr chuyển [16]byte → chuỗi UUID chuẩn.
func uuidStr(b [16]byte) string {
    return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
        b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
```

**Những thứ KHÔNG viết trong dto:**
- Logic nghiệp vụ
- SQL query

---

## 3. `service.go` — Nghiệp vụ

**Viết gì:** Validation nghiệp vụ, orchestrate repo, map lỗi DB → AppError cụ thể.

**Quy tắc:**
- Nhận `*Repository`, trả `(*XxxResp, error)` hoặc `error`
- Chỉ dùng `pgx.ErrNoRows` để detect "not found" — không so sánh các error khác
- Mọi lỗi trả về đều wrap qua `apperror.New(apperror.ErrXxx, "thông báo tiếng Việt")`
- Validation nghiệp vụ (business rule) làm **trước** khi gọi repo
- Nếu cần gọi nhiều repo method, service nhận nhiều `*Repository` trong constructor

```go
package room

import (
    "context"

    "github.com/jackc/pgx/v5"

    "github.com/roomos/api/pkg/apperror"
)

type Service struct {
    repo *Repository
}

func NewService(repo *Repository) *Service {
    return &Service{repo: repo}
}

// --- Query (đọc dữ liệu) ---

func (s *Service) ListByProperty(ctx context.Context, propertyID string) ([]RoomResp, error) {
    list, err := s.repo.ListByProperty(ctx, propertyID)
    if err != nil {
        return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách phòng")
    }
    resp := make([]RoomResp, len(list))
    for i, rm := range list {
        resp[i] = toResp(rm)
    }
    return resp, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*RoomResp, error) {
    rm, err := s.repo.GetByID(ctx, id)
    if err != nil {
        if err == pgx.ErrNoRows {
            return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy phòng")
        }
        return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin phòng")
    }
    resp := toResp(*rm)
    return &resp, nil
}

// --- Command (ghi dữ liệu) ---

func (s *Service) Create(ctx context.Context, req CreateRoomReq) (*RoomResp, error) {
    // Validation nghiệp vụ nếu có
    if req.BaseRentPrice <= 0 {
        return nil, apperror.New(apperror.ErrBadRequest, "Giá thuê phải lớn hơn 0")
    }

    rm, err := s.repo.Create(ctx, req)
    if err != nil {
        return nil, apperror.New(apperror.ErrInternal, "Không thể tạo phòng")
    }
    resp := toResp(*rm)
    return &resp, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRoomReq) (*RoomResp, error) {
    rm, err := s.repo.Update(ctx, id, req)
    if err != nil {
        if err == pgx.ErrNoRows {
            return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy phòng")
        }
        return nil, apperror.New(apperror.ErrInternal, "Lỗi cập nhật phòng")
    }
    resp := toResp(*rm)
    return &resp, nil
}
```

**Bảng map lỗi:**

| Tình huống | AppError dùng |
|-----------|---------------|
| Không tìm thấy record (`pgx.ErrNoRows`) | `ErrNotFound` |
| Trạng thái không hợp lệ để thực hiện thao tác | `ErrConflict` |
| Input sai định dạng / vi phạm rule | `ErrBadRequest` |
| Không có quyền | `ErrForbidden` |
| Lỗi DB không xác định | `ErrInternal` |

**Những thứ KHÔNG viết trong service:**
- SQL query
- `c.JSON(...)` hay bất cứ thứ gì của HTTP
- Import `github.com/gin-gonic/gin`

---

## 4. `handler.go` — HTTP Controller

**Viết gì:** Đăng ký routes, bind request, gọi service, trả response.

**Quy tắc:**
- Handler KHÔNG có logic nghiệp vụ — chỉ bind → gọi service → trả kết quả
- Bind JSON dùng `c.ShouldBindJSON`, kiểm tra lỗi bằng `response.ValidationError` — **không** dùng `response.Error` cho lỗi này
- Lấy JWT claims dùng `middleware.GetClaims(c)` (nếu endpoint cần auth)
- Trả dữ liệu dùng `response.OK` / `response.Created`; trả lỗi nghiệp vụ từ service dùng `response.Error`
- Mỗi method HTTP là một function private (lowercase)
- Swagger `@Failure` dùng `response.Problem` (không phải `response.Response`)

```go
package room

import (
    "github.com/gin-gonic/gin"

    "github.com/roomos/api/pkg/apperror"
    "github.com/roomos/api/pkg/middleware" // chỉ import khi cần JWT claims
    "github.com/roomos/api/pkg/response"
)

type Handler struct {
    svc *Service
}

func NewHandler(svc *Service) *Handler {
    return &Handler{svc: svc}
}

// RegisterRoutes đăng ký tất cả routes của module này vào router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
    rooms := rg.Group("/rooms")
    rooms.GET("/map/:propertyId", h.listByProperty)
    rooms.GET("/:id", h.getByID)
    rooms.POST("", h.create)
    rooms.PATCH("/:id", h.update)
}

// @Summary      Danh sách phòng theo nhà trọ
// @Tags         room
// @Produce      json
// @Param        propertyId  path      string  true  "ID nhà trọ"
// @Success      200  {object}  response.Response{data=[]RoomResp}
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/map/{propertyId} [get]
func (h *Handler) listByProperty(c *gin.Context) {
    list, err := h.svc.ListByProperty(c.Request.Context(), c.Param("propertyId"))
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Thành công", list)
}

// @Summary      Chi tiết phòng
// @Tags         room
// @Produce      json
// @Param        id  path      string  true  "ID phòng"
// @Success      200  {object}  response.Response{data=RoomResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
    rm, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Thành công", rm)
}

// @Summary      Tạo phòng
// @Tags         room
// @Accept       json
// @Produce      json
// @Param        body body CreateRoomReq true "Thông tin phòng"
// @Success      201  {object}  response.Response{data=RoomResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Failure      422  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms [post]
func (h *Handler) create(c *gin.Context) {
    var req CreateRoomReq
    if err := c.ShouldBindJSON(&req); err != nil {
        response.ValidationError(c, err) // 422 với field errors, hoặc 400 nếu JSON lỗi
        return
    }
    rm, err := h.svc.Create(c.Request.Context(), req)
    if err != nil {
        response.Error(c, err)
        return
    }
    response.Created(c, "Tạo phòng thành công", rm)
}

// @Summary      Cập nhật thông tin phòng
// @Tags         room
// @Accept       json
// @Produce      json
// @Param        id   path      string        true  "ID phòng"
// @Param        body body UpdateRoomReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=RoomResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Failure      422  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/{id} [patch]
func (h *Handler) update(c *gin.Context) {
    var req UpdateRoomReq
    if err := c.ShouldBindJSON(&req); err != nil {
        response.ValidationError(c, err)
        return
    }
    rm, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Cập nhật phòng thành công", rm)
}

// --- Endpoint cần JWT claims ---

func (h *Handler) listOwnedByUser(c *gin.Context) {
    claims, ok := middleware.GetClaims(c)
    if !ok {
        response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
        return
    }
    list, err := h.svc.ListByOwner(c.Request.Context(), claims.AccountID)
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Thành công", list)
}
```

**Những thứ KHÔNG viết trong handler:**
- SQL query
- Validation nghiệp vụ (không được `if status == "PAID"` ở đây)
- Logic tính toán
- `pgx.ErrNoRows` hay bất kỳ DB error nào

---

## 5. `cmd/api/main.go` — Wire tất cả lại

**Viết gì:** Khởi tạo kết nối DB, tạo các dependency theo thứ tự, đăng ký routes.

**Thứ tự wire cho module mới:**

```go
// 1. Tạo repository (nhận pool)
xxxRepo := xxx.NewRepository(pool)

// 2. Tạo service (nhận repository)
//    Nếu service cần nhiều repo thì truyền đủ
xxxSvc := xxx.NewService(xxxRepo)                        // 1 repo
bpSvc  := billing_period.NewService(bpRepo, invoiceRepo) // nhiều repo

// 3. Tạo handler (nhận service)
xxxH := xxx.NewHandler(xxx.NewService(xxxRepo))

// 4. Đăng ký routes vào router group
xxxH.RegisterRoutes(api)        // authenticated route
xxxH.RegisterRoutes(api, public) // có cả public route
```

**Ví dụ thêm module `notification`:**

```go
// trong setupRouter():

// Notification
notifRepo := notification.NewRepository(pool)
notifH    := notification.NewHandler(notification.NewService(notifRepo))
notifH.RegisterRoutes(api)
```

**Hai router group có sẵn:**

| Group | Biến | Ý nghĩa |
|-------|------|---------|
| `api` | `api := router.Group("/api")` + `Auth` middleware | Yêu cầu Bearer token |
| `public` | `public := router.Group("/api/public")` | Không cần đăng nhập |

---

## 6. Quy tắc nhanh — Checklist khi thêm module

```
[ ] repository.go
      [ ] Struct DB row dùng pgtype.UUID, pgtype.Timestamptz
      [ ] Cột date khai báo kiểu string
      [ ] Hàm chỉ trả error gốc (không AppError)
      [ ] Transaction khi đụng nhiều bảng

[ ] dto.go
      [ ] Request field bắt buộc có binding:"required"
      [ ] Field tùy chọn dùng con trỏ *T
      [ ] Response UUID là string
      [ ] Có hàm toResp()

[ ] service.go
      [ ] Check pgx.ErrNoRows → ErrNotFound
      [ ] Các lỗi khác → ErrInternal
      [ ] Validation nghiệp vụ trước khi gọi repo
      [ ] Thông báo lỗi tiếng Việt

[ ] handler.go
      [ ] ShouldBindJSON cho mọi POST/PATCH
      [ ] response.ValidationError cho lỗi bind/validate
      [ ] response.Created cho 201, response.OK cho 200
      [ ] response.Error cho lỗi nghiệp vụ từ service
      [ ] Swagger @Failure 422 khi có ShouldBindJSON, dùng response.Problem
      [ ] Không có logic nghiệp vụ

[ ] main.go
      [ ] NewRepository → NewService → NewHandler
      [ ] RegisterRoutes vào đúng group (api hoặc public)
```

---

## 7. Các package dùng chung

### `pkg/apperror` — Tạo lỗi chuẩn

Mỗi `AppError` chứa 4 trường dùng để build RFC 9457 response:

| Trường | Ý nghĩa | Ví dụ |
|--------|---------|-------|
| `HTTPCode` | HTTP status code | `404` |
| `Key` | Machine-readable key (không đổi) | `"NOT_FOUND"` |
| `Type` | URI nhận dạng loại lỗi (RFC 9457 `type`) | `"/problems/not-found"` |
| `Title` | Mô tả ổn định bằng tiếng Anh (RFC 9457 `title`) | `"Resource Not Found"` |
| `Message` | Thông báo tiếng Việt cho lần xảy ra cụ thể (RFC 9457 `detail`) | `"Không tìm thấy phòng"` |

```go
// Dùng trong service.go
return nil, apperror.New(apperror.ErrNotFound,      "Không tìm thấy phòng")
return nil, apperror.New(apperror.ErrConflict,      "Phòng đang có người thuê")
return nil, apperror.New(apperror.ErrBadRequest,    "Giá thuê không hợp lệ")
return nil, apperror.New(apperror.ErrForbidden,     "Không có quyền xem nhà trọ này")
return nil, apperror.New(apperror.ErrUnprocessable, "Ngày bắt đầu không hợp lệ")
return nil, apperror.New(apperror.ErrInternal,      "Lỗi lưu dữ liệu")

// Kiểm tra loại lỗi (trong service khi cần phân nhánh)
if apperror.Is(err, apperror.ErrNotFound) { ... }
```

**Các lỗi có sẵn và URI tương ứng:**

| Biến | HTTP | Type URI |
|------|------|----------|
| `ErrNotFound` | 404 | `/problems/not-found` |
| `ErrBadRequest` | 400 | `/problems/bad-request` |
| `ErrUnauthorized` | 401 | `/problems/unauthorized` |
| `ErrForbidden` | 403 | `/problems/forbidden` |
| `ErrConflict` | 409 | `/problems/conflict` |
| `ErrUnprocessable` | 422 | `/problems/validation-failed` |
| `ErrInternal` | 500 | `/problems/internal-error` |

### `pkg/response` — Trả JSON

**Success** (`application/json`) — dùng `Response`:

```go
response.OK(c, "Thành công", data)          // 200
response.Created(c, "Tạo thành công", data) // 201
```

```json
{ "statusCode": 200, "message": "Thành công", "data": { ... } }
```

**Lỗi nghiệp vụ từ service** (`application/problem+json`) — dùng `response.Error`:

```go
response.Error(c, err)
```

```json
{
  "type":     "/problems/not-found",
  "title":    "Resource Not Found",
  "status":   404,
  "detail":   "Không tìm thấy phòng",
  "instance": "/api/rooms/abc123"
}
```

**Lỗi validation từ `ShouldBindJSON`** — dùng `response.ValidationError`:

```go
if err := c.ShouldBindJSON(&req); err != nil {
    response.ValidationError(c, err)
    return
}
```

Trả 422 với mảng `errors` khi binding tag thất bại:

```json
{
  "type":     "/problems/validation-failed",
  "title":    "Validation Failed",
  "status":   422,
  "detail":   "Dữ liệu đầu vào không hợp lệ",
  "instance": "/api/rooms",
  "errors": [
    { "field": "baseRentPrice", "message": "phải lớn hơn hoặc bằng 0" },
    { "field": "roomNumber",    "message": "không được để trống" }
  ]
}
```

Trả 400 (không có `errors`) nếu JSON bị lỗi cú pháp hoặc sai kiểu.

> Dùng `binding:"..."` tags trong dto.go để khai báo rule — validator/v10 xử lý tự động qua Gin.

**Các binding tag thường dùng:**

| Tag | Ý nghĩa | Message trả về |
|-----|---------|----------------|
| `required` | không được bỏ trống | "không được để trống" |
| `min=N` | số ≥ N hoặc chuỗi ≥ N ký tự | "phải lớn hơn hoặc bằng N" |
| `max=N` | số ≤ N hoặc chuỗi ≤ N ký tự | "phải nhỏ hơn hoặc bằng N" |
| `gte=N` / `lte=N` | so sánh số (tường minh hơn min/max) | tương tự |
| `oneof=A B C` | giá trị nằm trong danh sách | "phải là một trong: A, B, C" |
| `email` | định dạng email | "không đúng định dạng email" |
| `uuid` / `uuid4` | định dạng UUID | "không đúng định dạng UUID" |
| `url` | định dạng URL | "không đúng định dạng URL" |

### `pkg/middleware` — Lấy JWT claims

```go
// Trong handler cần biết user là ai
claims, ok := middleware.GetClaims(c)
if !ok {
    response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
    return
}
userID := claims.AccountID // string
role   := claims.Role      // string
```

### `billing/` — Engine tính tiền

```go
// Chỉ dùng trong service.go của billing_period và invoice
import "github.com/roomos/api/billing"

result := billing.Calculate(billing.InvoiceInput{ ... })
// result.Lines  []LineItem
// result.Total  int
```

> Package `billing/` là pure functions — không có DB, không có HTTP.
> Không được import từ bất kỳ package nào khác trong project.
