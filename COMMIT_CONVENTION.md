# Quy ước Commit — RoomOS Go Backend

> Áp dụng cho repo Go backend và tất cả agent AI làm việc trong repo này.

---

## Định dạng

```
<type>(<scope>): <mô tả ngắn>

[body — tùy chọn]

[footer — tùy chọn]
```

**Quy tắc dòng tiêu đề:**
- Tổng độ dài ≤ 72 ký tự
- `type` và `scope`: chữ thường, không dấu
- Mô tả ngắn: tiếng Anh, không viết hoa chữ đầu, không chấm cuối
- Không dùng dấu nháy, ngoặc, hay emoji trong tiêu đề

---

## Type

| Type | Dùng khi | Ví dụ |
|------|----------|-------|
| `feat` | Thêm tính năng mới | `feat(api): add GET /properties/:id/dashboard` |
| `fix` | Sửa bug | `fix(api): void invoice rejects ISSUED status (BR-IV-04)` |
| `refactor` | Tái cấu trúc | `refactor(api): merge CQRS handlers into service` |
| `perf` | Hiệu năng | `perf(api): add index on meter_readings(room_id)` |
| `test` | Test | `test(billing): cover water billing BY_METER with replacement` |
| `docs` | Tài liệu | `docs: add CODING_GUIDE handler section` |
| `chore` | Build, config, deps | `chore(cfg): upgrade pgx to v5.13` |
| `ci` | CI/CD | `ci: add Go build check on pull_request` |
| `style` | Format | `style: run gofmt on internal/` |
| `revert` | Hoàn tác | `revert: feat(api): add webhook endpoint` |

---

## Scope

| Scope | Ý nghĩa |
|-------|---------|
| `api` | Handler, service, repository Go |
| `db` | SQL migration files (db/migrations/) |
| `billing` | billing/ package — logic tính tiền |
| `graph` | GraphQL — graph/ và gqlgen |
| `auth` | Authentication, JWT middleware |
| `cfg` | config/, Makefile, go.mod, .env.example, sqlc.yaml |
| `infra` | docker-compose, CI/CD |

---

## Body và Footer

**Body:**
```
refactor(api): merge CQRS handlers into service

CQRS mang lại ít lợi ích ở quy mô này — mỗi module chỉ có 1 aggregate.
Giảm 17 file, handler giờ gọi trực tiếp service.
```

**Footer:**
```
feat(api)!: rename rentPrice to baseRentPrice in room response

BREAKING CHANGE: field `rentPrice` đổi thành `baseRentPrice` trong RoomResp.
Client cần cập nhật trước khi deploy version này.
```

---

## Quy ước theo stack

```bash
feat(api): add GET /api/properties/:id/dashboard
fix(api): void invoice rejects ISSUED status incorrectly (BR-IV-04)
chore(db): add display_order column to rooms
perf(api): add index on meter_readings(room_id, billing_period_id)
test(billing): cover water billing BY_METER with meter replacement
chore(cfg): upgrade pgx to v5.13
```

---

## Quy tắc cho Agent AI

**Bắt buộc:**
1. Format `type(scope): mô tả` — tiêu đề ≤ 72 ký tự, không chấm cuối
2. Thêm `Co-Authored-By` vào footer
3. Mỗi commit chỉ làm một việc
4. Không commit: `.env`, `*.exe`, `*.log`, `bin/`

**Footer:**
```
Co-Authored-By: Claude Sonnet 4.6 <noreply@anthropic.com>
```

---

## Quick Reference

```
feat(api):     tính năng mới (endpoint Go)
fix(api):      sửa bug Go
chore(db):     SQL migration
test(billing): test billing engine Go
chore(cfg):    config, Makefile, deps
graph:         GraphQL changes
ci:            pipeline
docs:          tài liệu
```
