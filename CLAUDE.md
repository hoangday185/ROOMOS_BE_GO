# QUY ƯỚC BẮT BUỘC — ROOMOS GO BACKEND

## Phân công agent

| Agent | Phạm vi |
|-------|---------|
| **Claude** (bạn) | Toàn bộ Go backend — handler, service, repository, billing, DB migration, schema |
| **GPT / Codex** | Hỗ trợ khi Claude yêu cầu — test, boilerplate |

## Ngôn ngữ
- Tên biến, hàm, bảng, cột: tiếng Anh.
- Thông báo lỗi cho người dùng: tiếng Việt.
- Comment nghiệp vụ: tiếng Việt. Comment kỹ thuật: tiếng Anh.

## Tiền tệ
- Mọi số tiền là SỐ NGUYÊN, đơn vị đồng. Không float. Không decimal.
- pgx: dùng `int64` hoặc `pgtype.Int8` cho cột tiền.
- Khi cộng dồn nhiều hóa đơn trong SQL: PHẢI CAST sang `bigint` trước khi SUM.
  Int thường tối đa 2,1 tỷ — doanh thu một năm vượt được con số đó.
- Làm tròn: `math.Floor()`, áp dụng ở TỪNG DÒNG hóa đơn, KHÔNG ở tổng.

## Ngày tháng
- Cột `date` trong Postgres trả về chuỗi `"YYYY-MM-DD"` → khai báo kiểu Go là `string`.
  KHÔNG dùng `time.Time` cho cột `date` thuần — sẽ bị lệch múi giờ.
- Cột `timestamptz` → dùng `pgtype.Timestamptz`, lưu UTC, hiển thị theo Asia/Ho_Chi_Minh.
- Struct DB dùng `pgtype.UUID` cho UUID, không dùng `string` cho UUID trong struct DB row.

## pgx patterns bắt buộc
- Dùng `pgxpool.Pool` — KHÔNG dùng `database/sql`.
- Transaction: `pool.Begin(ctx)` → `defer tx.Rollback(ctx)` → commit cuối.
- Single-row: `QueryRow` + `Scan`. Multi-row: `Query` + `for rows.Next()`.
- UUID trong query params phải ép kiểu: `$1::uuid`.
- Hàm repository chỉ trả `error` gốc; tầng service chuyển sang AppError.
- KHÔNG bỏ qua lỗi pgx — không dùng `_` cho error return.

## Cấu trúc module
Mỗi module trong `internal/<tên>/`:
- `repository.go` — struct DB row + SQL queries (dùng pgxpool trực tiếp)
- `dto.go` — request/response types + hàm toResp()
- `service.go` — business logic, validation nghiệp vụ
- `handler.go` — Gin HTTP handler, bind JSON, gọi service

Không dùng CQRS. Service nhận repository qua constructor injection.

## Billing engine
- Package `billing/` chứa pure functions — KHÔNG import package bên ngoài `pkg/`.
- Logic tính tiền CHỈ được viết trong `billing/`. Không viết công thức tiền ở handler hay service.

## Nguyên tắc nghiệp vụ không được vi phạm
1. Hóa đơn KHÔNG đọc đơn giá từ bảng cấu hình. Đơn giá snapshot vào InvoiceLineItem lúc phát hành.
2. Giá thuê lấy từ Contract.rent_price, không từ bảng Room.
3. Tổng hóa đơn = tổng các dòng line item. Không có công thức cứng.
4. Bản ghi nhân khẩu KHÔNG BAO GIỜ bị xóa. Chỉ điền move_out_date.
5. Trạng thái hóa đơn KHÔNG set bằng tay. Luôn tính lại từ tổng Payment.
6. Chỉ số công tơ liên tục giữa các kỳ — sửa kỳ giữa làm sai mọi kỳ sau.

## Skills
Skills nằm trong `.agents/skills/`:
- `roomos-go-patterns` — đọc TRƯỚC KHI viết bất kỳ file Go nào
- `roomos-go-module` — đọc khi thêm module mới
- `roomos-go-billing` — đọc khi sửa billing/
- `roomos-go-graphql` — đọc khi sửa graph/
- `roomos-go-swagger` — đọc khi thêm Swagger annotation
- `roomos-go-testing` — đọc khi viết test

Xem `CODING_GUIDE.md` cho hướng dẫn chi tiết từng file.

## Cấm
- Không dùng `interface{}` hay `any` ngoài handler layer (binding JSON Gin).
- Không viết logic tính tiền ngoài `billing/`.
- Không bỏ qua lỗi pgx.

## Quy ước commit

Mọi commit PHẢI tuân thủ [COMMIT_CONVENTION.md](COMMIT_CONVENTION.md).
