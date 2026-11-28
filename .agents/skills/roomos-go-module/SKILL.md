---
name: roomos-go-module
description: Scaffold một module mới trong roomos-api/internal/ theo CQRS pattern. Dùng khi thêm entity mới. Chứa thứ tự code chính xác từng file — đọc skill này trước khi viết bất kỳ file nào cho module mới.
---

# RoomOS Go Module — Thứ tự code CQRS

## Cấu trúc 5 files (không có service.go)

```
roomos-api/internal/<module>/
├── repository.go  — [VIẾT TRƯỚC NHẤT] DB struct + CRUD + scan helper
├── dto.go         — [THỨ 2] Req/Resp structs + toResp() + uuidToStr()
├── queries.go     — [THỨ 3] QueryHandler: List, GetByID (read)
├── commands.go    — [THỨ 4] CommandHandler: Create, Update, Delete (write)
└── handler.go     — [THỨ 5] Gin HTTP adapter (thin layer)
```

Sau đó wire vào `cmd/api/main.go` — [BƯỚC 6].
Nếu cần GraphQL, xem skill `roomos-go-graphql` — [BƯỚC 7+].

---

## BƯỚC 0 — Migration SQL (nếu bảng mới)

Tạo file `db/migrations/00000N_<name>.{up,down}.sql` TRƯỚC KHI viết Go.

```sql
-- 00000N_add_<name>.up.sql
CREATE TABLE <table> (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 00000N_add_<name>.down.sql
DROP TABLE IF EXISTS <table>;
```

---

## BƯỚC 1 — repository.go

**Viết file này đầu tiên** vì dto.go và queries/commands phụ thuộc vào DB struct ở đây.

```go
package <module>

import (
    "context"

    "github.com/jackc/pgx/v5/pgtype"
    "github.com/jackc/pgx/v5/pgxpool"
)

// <Entity> ánh xạ 1-1 với bảng trong DB — chỉ dùng nội bộ package, không expose ra ngoài.
type <Entity> struct {
    ID        pgtype.UUID
    Name      string
    CreatedAt pgtype.Timestamptz
    UpdatedAt pgtype.Timestamptz
    // date-only fields: string — KHÔNG phải time.Time
    // nullable fields: pointer (*string, *int)
}

type Repository struct {
    db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
    return &Repository{db: db}
}

// fields liệt kê cột SELECT — dùng lại trong mọi query để tránh lặp
const entityFields = `id, name, created_at, updated_at`

// scan<Entity> nhận interface để dùng được cả db.QueryRow() lẫn rows.Next()
func scan<Entity>(row interface{ Scan(...interface{}) error }) (*<Entity>, error) {
    var e <Entity>
    err := row.Scan(&e.ID, &e.Name, &e.CreatedAt, &e.UpdatedAt)
    return &e, err
}

func (r *Repository) Create(ctx context.Context, name string) (*<Entity>, error) {
    row := r.db.QueryRow(ctx,
        `INSERT INTO <table> (name) VALUES ($1)
         RETURNING `+entityFields,
        name)
    return scan<Entity>(row)
}

func (r *Repository) GetByID(ctx context.Context, id string) (*<Entity>, error) {
    row := r.db.QueryRow(ctx,
        `SELECT `+entityFields+` FROM <table> WHERE id = $1::uuid LIMIT 1`, id)
    return scan<Entity>(row)
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]<Entity>, error) {
    rows, err := r.db.Query(ctx,
        `SELECT `+entityFields+` FROM <table> ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
        limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []<Entity>
    for rows.Next() {
        e, err := scan<Entity>(rows)
        if err != nil {
            return nil, err
        }
        list = append(list, *e)
    }
    return list, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id string, name string) (*<Entity>, error) {
    row := r.db.QueryRow(ctx,
        `UPDATE <table> SET name = $2, updated_at = NOW()
         WHERE id = $1::uuid
         RETURNING `+entityFields,
        id, name)
    return scan<Entity>(row)
}
```

---

## BƯỚC 2 — dto.go

**Viết sau repository.go** vì toResp() chuyển DB struct → Resp.

```go
package <module>

import "fmt"

// Create<Entity>Req — payload từ client
type Create<Entity>Req struct {
    Name string `json:"name" binding:"required"`
}

// Update<Entity>Req — partial update, tất cả fields đều optional (pointer)
type Update<Entity>Req struct {
    Name *string `json:"name"`
}

// <Entity>Resp — DTO trả về client, không expose pgtype trực tiếp
type <Entity>Resp struct {
    ID        string `json:"id"`
    Name      string `json:"name"`
    CreatedAt string `json:"createdAt,omitempty"`
}

// toResp chuyển DB struct → API response
func toResp(e <Entity>) <Entity>Resp {
    return <Entity>Resp{
        ID:   uuidToStr(e.ID.Bytes),
        Name: e.Name,
    }
}

// uuidToStr convert pgtype.UUID.Bytes → string UUID
func uuidToStr(b [16]byte) string {
    return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
        b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
```

---

## BƯỚC 3 — queries.go

**Viết sau dto.go** — QueryHandler chỉ chứa read operations.
Mỗi query là một struct + method riêng, không dùng generic params.

```go
package <module>

import (
    "context"

    "github.com/jackc/pgx/v5"

    "github.com/roomos/api/pkg/apperror"
    "github.com/roomos/api/pkg/pagination"
)

// --- Query types ---

type GetByIDQuery struct {
    ID      string
    OwnerID string // dùng nếu cần kiểm tra ownership
}

type ListQuery struct {
    OwnerID string
    Params  pagination.Params
}

// --- QueryHandler ---

type QueryHandler struct {
    repo *Repository
}

func NewQueryHandler(repo *Repository) *QueryHandler {
    return &QueryHandler{repo: repo}
}

func (h *QueryHandler) GetByID(ctx context.Context, q GetByIDQuery) (*<Entity>Resp, error) {
    e, err := h.repo.GetByID(ctx, q.ID)
    if err != nil {
        if err == pgx.ErrNoRows {
            return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy <entity>")
        }
        return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy thông tin <entity>")
    }
    // ownership check nếu cần:
    // if uuidToStr(e.OwnerID.Bytes) != q.OwnerID {
    //     return nil, apperror.New(apperror.ErrForbidden, "Không có quyền xem <entity> này")
    // }
    resp := toResp(*e)
    return &resp, nil
}

func (h *QueryHandler) List(ctx context.Context, q ListQuery) ([]<Entity>Resp, error) {
    list, err := h.repo.List(ctx, q.Params.Limit, q.Params.Offset())
    if err != nil {
        return nil, apperror.New(apperror.ErrInternal, "Lỗi lấy danh sách <entity>")
    }
    resp := make([]<Entity>Resp, len(list))
    for i, e := range list {
        resp[i] = toResp(e)
    }
    return resp, nil
}
```

---

## BƯỚC 4 — commands.go

**Viết sau queries.go** — CommandHandler chỉ chứa write operations.

```go
package <module>

import (
    "context"

    "github.com/jackc/pgx/v5"

    "github.com/roomos/api/pkg/apperror"
)

// --- Command types ---

type CreateCommand struct {
    OwnerID string
    Name    string
}

type UpdateCommand struct {
    ID      string
    OwnerID string
    Name    *string
}

// --- CommandHandler ---

type CommandHandler struct {
    repo *Repository
}

func NewCommandHandler(repo *Repository) *CommandHandler {
    return &CommandHandler{repo: repo}
}

func (h *CommandHandler) Create(ctx context.Context, cmd CreateCommand) (*<Entity>Resp, error) {
    e, err := h.repo.Create(ctx, cmd.Name)
    if err != nil {
        return nil, apperror.New(apperror.ErrInternal, "Không thể tạo <entity>")
    }
    resp := toResp(*e)
    return &resp, nil
}

func (h *CommandHandler) Update(ctx context.Context, cmd UpdateCommand) (*<Entity>Resp, error) {
    // Kiểm tra tồn tại + ownership trước khi update
    existing, err := h.repo.GetByID(ctx, cmd.ID)
    if err != nil {
        if err == pgx.ErrNoRows {
            return nil, apperror.New(apperror.ErrNotFound, "Không tìm thấy <entity>")
        }
        return nil, apperror.New(apperror.ErrInternal, "Lỗi xử lý")
    }
    _ = existing // dùng để check ownership nếu cần

    name := ""
    if cmd.Name != nil {
        name = *cmd.Name
    }
    e, err := h.repo.Update(ctx, cmd.ID, name)
    if err != nil {
        return nil, apperror.New(apperror.ErrInternal, "Không thể cập nhật <entity>")
    }
    resp := toResp(*e)
    return &resp, nil
}
```

---

## BƯỚC 5 — handler.go

**Viết sau commands.go** — Gin HTTP adapter. Chỉ làm 3 việc:
parse HTTP request → gọi QueryHandler/CommandHandler → trả response.
Không có business logic ở đây.

```go
package <module>

import (
    "github.com/gin-gonic/gin"

    "github.com/roomos/api/pkg/apperror"
    "github.com/roomos/api/pkg/middleware"
    "github.com/roomos/api/pkg/pagination"
    "github.com/roomos/api/pkg/response"
)

type Handler struct {
    queries  *QueryHandler
    commands *CommandHandler
}

func NewHandler(queries *QueryHandler, commands *CommandHandler) *Handler {
    return &Handler{queries: queries, commands: commands}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
    g := rg.Group("/<module>s")
    g.GET("", h.list)
    g.POST("", h.create)
    g.GET("/:id", h.getByID)
    g.PATCH("/:id", h.update)
}

func (h *Handler) list(c *gin.Context) {
    claims, ok := middleware.GetClaims(c)
    if !ok {
        response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
        return
    }
    result, err := h.queries.List(c.Request.Context(), ListQuery{
        OwnerID: claims.AccountID,
        Params:  pagination.FromQuery(c),
    })
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Thành công", result)
}

func (h *Handler) getByID(c *gin.Context) {
    claims, ok := middleware.GetClaims(c)
    if !ok {
        response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
        return
    }
    result, err := h.queries.GetByID(c.Request.Context(), GetByIDQuery{
        ID:      c.Param("id"),
        OwnerID: claims.AccountID,
    })
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Thành công", result)
}

func (h *Handler) create(c *gin.Context) {
    claims, ok := middleware.GetClaims(c)
    if !ok {
        response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
        return
    }
    var req Create<Entity>Req
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Error(c, apperror.New(apperror.ErrBadRequest, err.Error()))
        return
    }
    result, err := h.commands.Create(c.Request.Context(), CreateCommand{
        OwnerID: claims.AccountID,
        Name:    req.Name,
    })
    if err != nil {
        response.Error(c, err)
        return
    }
    response.Created(c, "Tạo thành công", result)
}

func (h *Handler) update(c *gin.Context) {
    claims, ok := middleware.GetClaims(c)
    if !ok {
        response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
        return
    }
    var req Update<Entity>Req
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Error(c, apperror.New(apperror.ErrBadRequest, err.Error()))
        return
    }
    result, err := h.commands.Update(c.Request.Context(), UpdateCommand{
        ID:      c.Param("id"),
        OwnerID: claims.AccountID,
        Name:    req.Name,
    })
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, "Cập nhật thành công", result)
}
```

---

## BƯỚC 6 — Wire vào cmd/api/main.go

Tìm section `setupRouter`, thêm vào cuối (trước `return router`):

```go
// <Module>
<module>Repo := <module>.NewRepository(pool)
<module>H   := <module>.NewHandler(
    <module>.NewQueryHandler(<module>Repo),
    <module>.NewCommandHandler(<module>Repo),
)
<module>H.RegisterRoutes(api)
```

---

## Checklist sau khi tạo xong

- [ ] `go build ./...` không lỗi
- [ ] Wire vào main.go
- [ ] Migration file đã tạo (nếu bảng mới)
- [ ] Nếu cần GraphQL → xem skill `roomos-go-graphql`
- [ ] Nếu cần test → xem skill `roomos-go-testing`
