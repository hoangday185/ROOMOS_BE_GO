# RoomOS API — Hướng dẫn chạy local

## Yêu cầu

| Tool | Phiên bản tối thiểu | Cài đặt |
|------|---------------------|---------|
| Go | 1.22+ | https://go.dev/dl |
| Docker Desktop | 4.x | https://www.docker.com/products/docker-desktop |
| golang-migrate CLI | latest | xem bên dưới |

### Cài golang-migrate

```bash
# macOS / Linux
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Windows (PowerShell)
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

> Sau khi cài, kiểm tra: `migrate -version`

---

## 1. Khởi động database và Redis

```bash
# Chạy PostgreSQL + Redis bằng Docker Compose
docker compose up -d

# Kiểm tra container đang chạy
docker compose ps
```

Kết quả mong đợi:

```
NAME               STATUS
roomos_postgres    running (healthy)
roomos_redis       running (healthy)
```

Dừng container (giữ dữ liệu):

```bash
docker compose stop
```

Xóa hoàn toàn (mất dữ liệu):

```bash
docker compose down -v
```

---

## 2. Cấu hình môi trường

Sao chép file `.env.example` thành `.env`:

```bash
cp .env.example .env
```

Nội dung mặc định khớp với `docker-compose.yaml`:

```env
POSTGRES_DSN=postgres://admin:password123@localhost:5432/roomos?sslmode=disable
JWT_SECRET=change_me_in_production
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=720h
PORT=8080
TELEGRAM_BOT_TOKEN=
```

> **Lưu ý:** `JWT_SECRET` cần đổi thành chuỗi ngẫu nhiên khi deploy lên môi trường thật.

---

## 3. Chạy migration database

Áp dụng toàn bộ migrations lên schema mới nhất:

```bash
make migrate-up
```

Hoặc chạy trực tiếp:

```bash
migrate -path db/migrations -database "postgres://admin:password123@localhost:5432/roomos?sslmode=disable" up
```

### Rollback 1 bước

```bash
make migrate-down
```

### Tạo migration mới

```bash
make migrate-create
# Nhập tên, ví dụ: add_invoice_notes
# → tạo ra db/migrations/000007_add_invoice_notes.up.sql
#               db/migrations/000007_add_invoice_notes.down.sql
```

### Danh sách migrations hiện có

| # | Tên | Mô tả |
|---|-----|-------|
| 000001 | init_schema | Schema cơ bản: properties, persons, rooms, contracts, invoices, payments |
| 000002 | add_accounts | Bảng accounts và refresh_tokens |
| 000003 | add_telegram_fields | Thêm trường Telegram vào accounts |
| 000004 | add_room_display_order | Thêm display_order cho rooms |
| 000005 | add_property_owner | Thêm owner_account_id và thông tin ngân hàng cho properties |
| 000006 | add_public_token | Thêm public_token cho invoices |

---

## 4. Chạy API server

```bash
make run
```

Hoặc:

```bash
go run cmd/api/main.go
```

Server khởi động tại `http://localhost:8080`.

---

## 5. Swagger UI

Truy cập tài liệu API tại:

```
http://localhost:8080/swagger/index.html
```

Cập nhật docs sau khi sửa annotation:

```bash
swag init -g cmd/api/main.go
```

Cài `swag` nếu chưa có:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

---

## 6. Build binary

```bash
make build
# → bin/api
```

---

## 7. Chạy tests

```bash
make test
# hoặc
go test ./... -count=1
```

---

## Tổng quan kiến trúc nhanh

```
cmd/api/main.go       — entrypoint, wire tất cả dependencies
internal/<module>/
  handler.go          — HTTP handler (Gin), bind request, gọi service
  service.go          — business logic, validation nghiệp vụ
  repo.go             — SQL queries (pgx raw)
  model.go            — struct DB row + response DTO
billing/              — engine tính tiền (pure functions, không import external)
pkg/
  apperror/           — error codes chuẩn
  response/           — JSON response wrapper
  middleware/         — JWT auth, logger
db/migrations/        — SQL migration files (golang-migrate)
```

---

## Kết nối Redis (thủ công)

Redis hiện chạy sẵn trên port `6379` nhưng chưa được dùng trong code. Khi cần dùng:

```bash
# Kiểm tra kết nối
docker exec -it roomos_redis redis-cli ping
# → PONG

# Mở redis-cli
docker exec -it roomos_redis redis-cli
```

Thêm biến môi trường vào `.env` khi tích hợp:

```env
REDIS_URL=redis://localhost:6379/0
```
