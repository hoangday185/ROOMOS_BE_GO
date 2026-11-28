---
name: roomos-go-graphql
description: Tích hợp GraphQL (gqlgen) vào roomos-api/ theo CQRS pattern. Dùng khi thêm GraphQL cho module đã có CQRS handlers. Chứa thứ tự code từng file — đọc SAU roomos-go-module.
---

# RoomOS Go GraphQL với gqlgen + CQRS

## Prerequisite

Module phải có đủ QueryHandler + CommandHandler (từ skill `roomos-go-module`) trước khi thêm GraphQL.
Thứ tự tổng thể:

```
roomos-go-module (bước 0–6)   ← làm trước
      ↓
roomos-go-graphql (bước 7–11) ← skill này
```

---

## Cài đặt một lần (chưa có gqlgen)

```bash
cd roomos-api
go get github.com/99designs/gqlgen@latest
go get github.com/vektah/gqlparser/v2@latest
# Xóa server.go tự động tạo — không cần, đã có cmd/api/main.go
```

---

## BƯỚC 7 — Thêm type vào graph/schema.graphqls

**Viết schema TRƯỚC** vì gqlgen generate code từ schema.

```graphql
# graph/schema.graphqls — thêm vào đúng section

# Thêm vào type Query:
type Query {
  # ... existing fields ...
  <module>(id: ID!): <Module>
  <module>s: [<Module>!]!
}

# Thêm vào type Mutation:
type Mutation {
  # ... existing fields ...
  create<Module>(input: Create<Module>Input!): <Module>!
  update<Module>(id: ID!, input: Update<Module>Input!): <Module>!
}

# Thêm type mới
type <Module> {
  id: ID!
  name: String!
  # date-only field: dùng scalar Date (trả về "YYYY-MM-DD" string)
  # timestamp field: dùng scalar DateTime
}

input Create<Module>Input {
  name: String!
}

input Update<Module>Input {
  name: String
}
```

**Mapping GraphQL scalar → Go type:**
- `ID` → `string`
- `String` → `string`
- `Int` → `int` (tiền VND — dùng Int, không phải Float)
- `Boolean` → `bool`
- `Date` (custom scalar) → `string` "YYYY-MM-DD"
- `DateTime` (custom scalar) → `string` RFC3339

---

## BƯỚC 8 — Cập nhật gqlgen.yml (nếu có Resp struct đã tồn tại)

Nếu module có `<Module>Resp` struct, bind để gqlgen không generate struct trùng:

```yaml
# gqlgen.yml — thêm vào section models:
models:
  <Module>:
    model: github.com/roomos/api/internal/<module>.<Module>Resp
```

**Lưu ý**: Fields trong `<Module>Resp` phải khớp tên với fields trong GraphQL type (gqlgen map camelCase ↔ PascalCase tự động).

---

## BƯỚC 9 — Chạy generate

```bash
cd roomos-api
go run github.com/99designs/gqlgen generate
```

Lệnh này tạo/cập nhật:
- `graph/generated.go` — KHÔNG sửa tay
- `graph/model/models_gen.go` — KHÔNG sửa tay
- `graph/<module>.resolvers.go` — **điền implementation vào đây**

---

## BƯỚC 10 — Điền resolver stubs (graph/<module>.resolvers.go)

Pattern cho Query resolver (gọi QueryHandler):

```go
// graph/property.resolvers.go (ví dụ)
func (r *queryResolver) Properties(ctx context.Context) ([]*model.Property, error) {
    claims, ok := middleware.GetClaimsFromCtx(ctx) // dùng GetClaimsFromCtx — KHÔNG GetClaims(c)
    if !ok {
        return nil, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập")
    }
    list, err := r.PropertyQueries.List(ctx, property.ListPropertiesQuery{
        OwnerID: claims.AccountID,
    })
    if err != nil {
        return nil, err
    }
    // Convert []PropertyResp → []*model.Property nếu không bind trong gqlgen.yml
    result := make([]*model.Property, len(list))
    for i := range list {
        result[i] = (*model.Property)(&list[i])
    }
    return result, nil
}

func (r *queryResolver) Property(ctx context.Context, id string) (*model.Property, error) {
    claims, ok := middleware.GetClaimsFromCtx(ctx)
    if !ok {
        return nil, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập")
    }
    resp, err := r.PropertyQueries.GetByID(ctx, property.GetPropertyQuery{
        ID:      id,
        OwnerID: claims.AccountID,
    })
    if err != nil {
        return nil, err
    }
    result := model.Property(*resp)
    return &result, nil
}
```

Pattern cho Mutation resolver (gọi CommandHandler):

```go
func (r *mutationResolver) CreateProperty(ctx context.Context, input model.CreatePropertyInput) (*model.Property, error) {
    claims, ok := middleware.GetClaimsFromCtx(ctx)
    if !ok {
        return nil, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập")
    }
    resp, err := r.PropertyCommands.Create(ctx, property.CreatePropertyCommand{
        OwnerID:              claims.AccountID,
        Name:                 input.Name,
        Address:              input.Address,
        ElectricUnitPrice:    input.ElectricUnitPrice,
        WaterUnitPriceMeter:  input.WaterUnitPriceMeter,
        WaterUnitPricePerson: input.WaterUnitPricePerson,
    })
    if err != nil {
        return nil, err
    }
    result := model.Property(*resp)
    return &result, nil
}
```

---

## BƯỚC 11 — Mount vào cmd/api/main.go

Thêm vào cuối `setupRouter()`, sau tất cả REST routes:

```go
import (
    "github.com/99designs/gqlgen/graphql/handler"
    "github.com/99designs/gqlgen/graphql/playground"
    "github.com/roomos/api/graph"
)

// GraphQL — sau khi đã wire tất cả repos
gqlResolver := &graph.Resolver{
    PropertyQueries:  property.NewQueryHandler(propRepo),
    PropertyCommands: property.NewCommandHandler(propRepo),
    InvoiceQueries:   invoice.NewQueryHandler(invoiceRepo),
    InvoiceCommands:  invoice.NewCommandHandler(invoiceRepo),
    // thêm module mới vào đây
}
gqlSrv := handler.NewDefaultServer(
    graph.NewExecutableSchema(graph.Config{Resolvers: gqlResolver}),
)

// Mount tại /api/graphql — sau Auth middleware, nên JWT đã được validate
// InjectClaimsToCtx đẩy claims vào standard context để resolver đọc được
api.POST("/graphql",
    middleware.InjectClaimsToCtx(),
    gin.WrapH(gqlSrv),
)

// GraphQL Playground — dev only
if cfg.Env == "development" {
    router.GET("/playground",
        gin.WrapH(playground.Handler("RoomOS GraphQL", "/api/graphql")),
    )
}
```

---

## BƯỚC 12 — Cập nhật graph/resolver.go

Thêm field mới vào Resolver struct khi có module mới:

```go
// graph/resolver.go
type Resolver struct {
    PropertyQueries  *property.QueryHandler
    PropertyCommands *property.CommandHandler
    InvoiceQueries   *invoice.QueryHandler
    InvoiceCommands  *invoice.CommandHandler
    // thêm vào đây khi có module mới:
    // <Module>Queries  *<module>.QueryHandler
    // <Module>Commands *<module>.CommandHandler
}
```

---

## Tóm tắt thứ tự file cho GraphQL

```
7.  graph/schema.graphqls       ← thêm type + Query/Mutation fields
8.  gqlgen.yml                  ← bind Resp struct nếu có
9.  go generate                 ← tạo generated.go + resolver stubs
10. graph/<module>.resolvers.go ← điền implementation
11. cmd/api/main.go             ← mount handler + wire resolver
12. graph/resolver.go           ← thêm field mới vào Resolver struct
```

---

## Auth trong resolver — luôn dùng GetClaimsFromCtx

```go
// ĐÚNG — resolver nhận context.Context tiêu chuẩn
claims, ok := middleware.GetClaimsFromCtx(ctx)

// SAI — GetClaims chỉ dùng trong Gin handler, không có *gin.Context trong resolver
claims, ok := middleware.GetClaims(c)
```

`InjectClaimsToCtx()` middleware (đã mount ở bước 11) copy claims từ Gin context → standard context trước khi vào resolver.
