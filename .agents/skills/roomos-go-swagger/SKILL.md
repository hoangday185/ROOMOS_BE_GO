---
name: roomos-go-swagger
description: Tích hợp Swagger (swaggo) vào roomos-api/ với Gin. Dùng khi thêm Swagger docs cho REST handler đã có. Chứa annotation convention khớp với CQRS handler pattern của dự án.
---

# RoomOS Go Swagger với swaggo + Gin

## Prerequisite

Handler đã có theo pattern `roomos-go-module` (bước 5 — handler.go).
Swagger chỉ annotate REST handler, không liên quan đến GraphQL resolver.

---

## BƯỚC 1 — Cài đặt một lần

```bash
cd roomos-api

# swag CLI — dùng để generate docs/
go install github.com/swaggo/swag/cmd/swag@latest

# packages cần import trong code
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
go get github.com/swaggo/swag
```

Kiểm tra cài thành công:
```bash
swag --version
```

---

## BƯỚC 2 — Annotation @main trong cmd/api/main.go

Thêm comment block vào hàm `main()` hoặc ngay trên `setupRouter()`:

```go
// @title           RoomOS API
// @version         1.0
// @description     API quản lý phòng trọ — RoomOS

// @contact.name    RoomOS Team
// @contact.email   support@roomos.vn

// @host            localhost:8080
// @BasePath        /api

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Nhập "Bearer <token>"
func main() {
```

---

## BƯỚC 3 — Annotation pattern cho handler.go

### GET list (phân trang)

```go
// @Summary      Danh sách <entity>
// @Description  Lấy danh sách <entity> của chủ trọ hiện tại
// @Tags         <Module>
// @Produce      json
// @Param        page   query  int  false  "Trang (mặc định 1)"
// @Param        limit  query  int  false  "Số bản ghi mỗi trang (mặc định 20)"
// @Success      200  {object}  response.ListResponse[<Entity>Resp]
// @Failure      401  {object}  apperror.ErrorResponse
// @Failure      500  {object}  apperror.ErrorResponse
// @Security     BearerAuth
// @Router       /<module>s [get]
func (h *Handler) list(c *gin.Context) {
```

### GET by ID

```go
// @Summary      Chi tiết <entity>
// @Description  Lấy thông tin một <entity> theo ID
// @Tags         <Module>
// @Produce      json
// @Param        id  path  string  true  "ID của <entity>"
// @Success      200  {object}  response.DataResponse[<Entity>Resp]
// @Failure      401  {object}  apperror.ErrorResponse
// @Failure      404  {object}  apperror.ErrorResponse
// @Failure      500  {object}  apperror.ErrorResponse
// @Security     BearerAuth
// @Router       /<module>s/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
```

### POST create

```go
// @Summary      Tạo <entity> mới
// @Description  Tạo một <entity> mới cho chủ trọ hiện tại
// @Tags         <Module>
// @Accept       json
// @Produce      json
// @Param        body  body  Create<Entity>Req  true  "Thông tin <entity>"
// @Success      201  {object}  response.DataResponse[<Entity>Resp]
// @Failure      400  {object}  apperror.ErrorResponse
// @Failure      401  {object}  apperror.ErrorResponse
// @Failure      500  {object}  apperror.ErrorResponse
// @Security     BearerAuth
// @Router       /<module>s [post]
func (h *Handler) create(c *gin.Context) {
```

### PATCH update

```go
// @Summary      Cập nhật <entity>
// @Description  Cập nhật thông tin một <entity> (partial update)
// @Tags         <Module>
// @Accept       json
// @Produce      json
// @Param        id    path  string            true  "ID của <entity>"
// @Param        body  body  Update<Entity>Req  true  "Trường cần cập nhật"
// @Success      200  {object}  response.DataResponse[<Entity>Resp]
// @Failure      400  {object}  apperror.ErrorResponse
// @Failure      401  {object}  apperror.ErrorResponse
// @Failure      404  {object}  apperror.ErrorResponse
// @Failure      500  {object}  apperror.ErrorResponse
// @Security     BearerAuth
// @Router       /<module>s/{id} [patch]
func (h *Handler) update(c *gin.Context) {
```

### DELETE (nếu có)

```go
// @Summary      Xóa <entity>
// @Tags         <Module>
// @Produce      json
// @Param        id  path  string  true  "ID của <entity>"
// @Success      200  {object}  response.MessageResponse
// @Failure      401  {object}  apperror.ErrorResponse
// @Failure      404  {object}  apperror.ErrorResponse
// @Security     BearerAuth
// @Router       /<module>s/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
```

---

## BƯỚC 4 — Quy ước type trong annotation

| Trường          | Go type    | swag annotation           |
|-----------------|------------|---------------------------|
| Tiền VND        | `int`      | `example:"500000"`        |
| Ngày (date-only)| `string`   | `example:"2024-01-15"`    |
| Timestamp       | `string`   | `example:"2024-01-15T07:00:00Z"` |
| UUID            | `string`   | `example:"550e8400-e29b-41d4-a716-446655440000"` |
| Tiền nullable   | `*int`     | `example:"150000"`        |

**Luật tiền**: annotation dùng `int`, KHÔNG dùng `number` hay `float`.
**Luật ngày**: annotation dùng `string`, KHÔNG dùng `date` hay `time.Time`.

Thêm `swaggertype` và `example` vào DTO struct khi cần:

```go
type PropertyResp struct {
    ID                   string `json:"id"                   example:"550e8400-e29b-41d4-a716-446655440000"`
    Name                 string `json:"name"                 example:"Nhà trọ Bình Thạnh"`
    ElectricUnitPrice    int    `json:"electricUnitPrice"    example:"3500"`
    WaterUnitPriceMeter  int    `json:"waterUnitPriceMeter"  example:"15000"`
    StartDate            string `json:"startDate"            example:"2024-01-01"` // date-only: string
}
```

---

## BƯỚC 5 — Response wrapper types (khai báo cho swag)

Swag cần thấy generic-compatible structs. Tạo file `pkg/response/swagger_types.go`:

```go
package response

// DataResponse wrapper cho response đơn lẻ — chỉ dùng bởi swag annotation
type DataResponse[T any] struct {
    Message string `json:"message" example:"Thành công"`
    Data    T      `json:"data"`
}

// ListResponse wrapper cho response danh sách
type ListResponse[T any] struct {
    Message string `json:"message" example:"Thành công"`
    Data    []T    `json:"data"`
    Total   int    `json:"total"   example:"42"`
}

// MessageResponse wrapper cho response không có data
type MessageResponse struct {
    Message string `json:"message" example:"Xóa thành công"`
}
```

Nếu `pkg/apperror` chưa có `ErrorResponse`, tạo thêm:

```go
// pkg/apperror/swagger_types.go
package apperror

type ErrorResponse struct {
    Code    string `json:"code"    example:"NOT_FOUND"`
    Message string `json:"message" example:"Không tìm thấy tài nguyên"`
}
```

---

## BƯỚC 6 — Generate docs

```bash
cd roomos-api
swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
```

Lệnh này tạo:
- `docs/docs.go` — KHÔNG sửa tay
- `docs/swagger.json`
- `docs/swagger.yaml`

Thêm vào `.gitignore` nếu không muốn commit generated files:
```
# docs/ nếu generate lại mỗi lần build
# (optional — cũng có thể commit để CI không cần swag)
```

Tái generate sau mỗi lần sửa annotation:
```bash
swag fmt && swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
```

---

## BƯỚC 7 — Mount Swagger UI vào cmd/api/main.go

```go
import (
    _ "github.com/roomos/api/docs" // side-effect import — load generated docs
    ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
)

// Trong setupRouter(), sau tất cả route khác:

// Swagger UI — dev only (tương tự GraphQL Playground)
if cfg.Env == "development" {
    router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
```

Truy cập tại: `http://localhost:8080/swagger/index.html`

---

## Tóm tắt thứ tự

```
1. go install swag + go get packages
2. cmd/api/main.go       ← thêm @title, @BasePath, @securityDefinitions
3. handler.go            ← thêm annotation cho từng method
4. dto.go                ← thêm example tag vào Resp struct
5. pkg/response/         ← tạo swagger_types.go (nếu chưa có)
6. pkg/apperror/         ← tạo swagger_types.go (nếu chưa có)
7. swag init             ← generate docs/
8. cmd/api/main.go       ← mount ginSwagger handler (dev only)
```

---

## Checklist

- [ ] `swag init` chạy không lỗi
- [ ] `go build ./...` không lỗi sau khi thêm `_ "github.com/roomos/api/docs"`
- [ ] Truy cập `/swagger/index.html` thấy UI
- [ ] Tất cả tiền hiện thị kiểu `integer`, không phải `number`
- [ ] Tất cả date hiển thị kiểu `string`, không phải `string($date-time)`
- [ ] Auth lock icon xuất hiện (BearerAuth đã khai báo)
- [ ] `swag fmt` chạy không có diff lớn (format annotation nhất quán)
