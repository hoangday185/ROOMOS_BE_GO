# RoomOS Go Backend — hướng dẫn cho agent

## Phân công

| Agent | Phạm vi |
|-------|---------|
| **Claude** | Toàn bộ Go backend — handler, service, repository, billing, DB migration |
| **GPT / Codex** | Hỗ trợ khi Claude yêu cầu |

## Cấu trúc repo

```
internal/        — modules: auth, property, room, contract, invoice, payment, person, ...
billing/         — billing engine (pure functions, không import ngoài pkg/)
cmd/             — entry point (main.go)
config/          — config loading
db/migrations/   — SQL migration files
pkg/             — shared utilities (apperror, response, pagination, validation)
graph/           — GraphQL (gqlgen)
sqlc/            — sqlc queries
```

## Skills

Skill nằm trong `.agents/skills/`:
- `roomos-go-patterns` — đọc TRƯỚC KHI viết bất kỳ file Go nào
- `roomos-go-module` — đọc khi thêm module mới
- `roomos-go-billing` — đọc khi sửa billing/
- `roomos-go-graphql` — đọc khi sửa graph/
- `roomos-go-swagger` — đọc khi thêm Swagger annotation
- `roomos-go-testing` — đọc khi viết test

## Tham khảo

- `CODING_GUIDE.md` — hướng dẫn code từng file (repository, dto, service, handler)
- `DEVELOPMENT.md` — setup và chạy local
- `CLAUDE.md` — quy ước bắt buộc

## Quy ước commit

Tuân thủ [COMMIT_CONVENTION.md](COMMIT_CONVENTION.md).
