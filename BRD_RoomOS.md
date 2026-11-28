# TÀI LIỆU ĐẶC TẢ NGHIỆP VỤ — HỆ THỐNG QUẢN LÝ PHÒNG TRỌ (MVP)

**Module lõi:** Quản lý dịch vụ & hóa đơn — ghi chỉ số điện nước hàng tháng, tự động tính tiền, phát hành hóa đơn.
**Role:** 01 role duy nhất — Chủ trọ (Landlord).
**Phiên bản:** 1.0 | **Trạng thái:** Bản nháp để review

---

## 0. THAY ĐỔI PHẠM VI & GIẢ ĐỊNH

### 0.1. Thay đổi so với yêu cầu ban đầu

| Thay đổi | Lý do |
|---|---|
| **Bỏ module "Chi" (chi phí chủ trọ)** ra khỏi MVP | Yêu cầu mới chỉ nêu "Quản lý dịch vụ và hóa đơn". Chi phí là bảng dữ liệu riêng, luồng riêng, chỉ gặp phần Thu ở báo cáo lãi/lỗ. Đưa sang Phase 2. |
| **Bỏ trạng thái hóa đơn "Đang chờ xác nhận" (Pending)** | Trạng thái này chỉ có nghĩa khi khách thuê có tài khoản để tự báo đã chuyển khoản. Hệ thống chỉ có 1 role nên không có ai để báo. |
| **Bỏ chức năng gửi thông báo trong app** | Không có role khách thuê. Việc gửi hóa đơn làm thủ công bên ngoài (chụp màn hình / xuất PDF / gửi Zalo). |
| **Giữ nguyên module Phòng và thêm module Hợp đồng** | Hóa đơn bắt buộc phải biết: phòng nào, giá bao nhiêu, ai ở, từ ngày nào. Đây là dữ liệu nền, không phải module tùy chọn. |

### 0.2. Bảng giả định

Tất cả giả định dưới đây là do tôi tự chọn để tài liệu code được ngay. Mỗi dòng đều sửa được. Nếu bạn đổi một dòng, tôi ghi rõ phần nào của tài liệu bị ảnh hưởng.

| Mã | Giả định | Ảnh hưởng nếu đổi |
|---|---|---|
| GD-01 | Một khu nhà trọ duy nhất. Nhưng mọi bảng vẫn có cột `property_id` để sau này thêm khu mới. | Nhỏ. Đã phòng sẵn. |
| GD-02 | Một hợp đồng = một phòng = một khách đại diện. Không có mô hình ở ghép mỗi người một hợp đồng. | Lớn. Đổi thì phải làm lại toàn bộ cách chia tiền. |
| GD-03 | **(ĐÃ SỬA)** Lưu đầy đủ thông tin **mọi người ở trong phòng**, mỗi người có ngày vào và ngày ra riêng. Đủ trường dữ liệu để khai báo tạm trú. Người đại diện ký hợp đồng là một vai trò trong danh sách này. | Đã áp dụng. Xem mục 2.2 và mục 13. |
| GD-04 | Kỳ hóa đơn là tháng dương lịch, chung cho cả nhà. Chốt chỉ số cuối tháng, phát hành hóa đơn đầu tháng sau. | Lớn. Nếu mỗi phòng một chu kỳ riêng thì bảng Kỳ hóa đơn phải gắn vào hợp đồng thay vì gắn vào nhà. |
| GD-05 | Tiền phòng **thu sau**, cùng kỳ với điện nước. Một hóa đơn = một kỳ duy nhất. | Lớn. Nếu tiền phòng thu trước thì một hóa đơn chứa hai kỳ khác nhau — mô hình phức tạp hơn nhiều. |
| GD-06 | Khách vào/ra giữa tháng: tiền phòng chia theo số ngày thực ở. | Trung bình. |
| GD-07 | Đơn giá điện là một mức phẳng (flat rate), không bậc thang. | Trung bình. Bậc thang cần thêm bảng cấu hình bậc. |
| GD-08 | Đơn giá cấu hình ở cấp nhà. Từng hợp đồng có thể ghi đè (override) giá riêng. | Nhỏ. |
| GD-09 | Nước: mỗi phòng chọn một trong hai cách — theo đồng hồ riêng, hoặc theo đầu người. | Nhỏ. |
| GD-10 | Cho phép thanh toán một phần (partial payment). | Trung bình. Bỏ đi thì đơn giản hơn nhưng sai thực tế. |
| GD-11 | Nợ kỳ trước **không** tự cộng sang hóa đơn kỳ sau. Mỗi hóa đơn độc lập. Màn hình tổng quan hiển thị tổng nợ. | Trung bình. |
| GD-12 | Không tính phí trả chậm ở MVP. | Nhỏ. |
| GD-13 | Số người dùng để tính tiền: hệ thống **tự đếm** số nhân khẩu đang ở tại ngày chốt kỳ, nhưng chủ trọ **ghi đè được**. Không chia theo ngày. | Nhỏ. Xem giải thích ở mục 13.3. |
| GD-14 | Không xóa cứng hóa đơn. Chỉ hủy (void) và tạo lại. | Nhỏ. |

---

## 1. TỔNG QUAN

### 1.1. Mục tiêu
Chủ trọ mỗi tháng làm được 4 việc trong hệ thống:
1. Nhập chỉ số điện nước mới cho từng phòng.
2. Hệ thống tự tính ra số tiền phải thu.
3. Phát hành hóa đơn.
4. Ghi nhận khi khách trả tiền, và biết ai còn nợ.

### 1.2. Trong phạm vi MVP
- Quản lý phòng (CRUD đơn giản)
- Quản lý khách thuê và hợp đồng
- **Quản lý nhân khẩu:** lưu đầy đủ mọi người đang ở trong từng phòng, đủ dữ liệu để khai báo tạm trú
- **Xuất danh sách nhân khẩu** ra file để nộp cho công an phường
- Cấu hình dịch vụ và đơn giá
- Ghi chỉ số điện nước theo kỳ
- Tính tiền tự động và phát hành hóa đơn
- Ghi nhận thanh toán
- Thanh lý hợp đồng và xử lý tiền cọc
- Màn hình tổng quan: doanh thu kỳ, công nợ

### 1.3. Ngoài phạm vi MVP
- Role khách thuê, app cho khách
- Quản lý chi phí và báo cáo lãi/lỗ
- Gửi thông báo tự động (Zalo/SMS/email)
- Thanh toán online, đối soát ngân hàng tự động
- Quản lý tài sản trong phòng
- Nhiều khu nhà trọ (đã chuẩn bị cấu trúc dữ liệu, chưa làm giao diện)
- **Nộp hồ sơ tạm trú tự động lên cổng dịch vụ công.** Hệ thống chỉ lưu dữ liệu và xuất file. Việc khai báo vẫn làm thủ công qua VNeID hoặc nộp trực tiếp tại công an phường. Xem giải thích ở mục 13.4.

---

## 2. MÔ HÌNH DỮ LIỆU

### 2.1. Danh sách thực thể

| Thực thể | Vai trò |
|---|---|
| Property | Khu nhà trọ. MVP chỉ có 1 bản ghi. |
| Room | Phòng vật lý. |
| Person | Một con người. Dùng chung cho cả người ký hợp đồng lẫn người ở cùng. |
| ContractOccupant | Một người ở trong một hợp đồng, trong một khoảng thời gian. |
| Contract | Hợp đồng thuê. **Đây là trung tâm của hệ thống.** |
| ServiceItem | Danh mục dịch vụ (internet, rác, xe...). |
| ContractService | Dịch vụ nào áp cho hợp đồng nào, giá bao nhiêu. |
| BillingPeriod | Kỳ hóa đơn (tháng). |
| MeterReading | Chỉ số công tơ của một phòng trong một kỳ. |
| Invoice | Hóa đơn. |
| InvoiceLineItem | Dòng chi tiết trong hóa đơn. |
| Payment | Lần trả tiền. |

### 2.2. Chi tiết thuộc tính

#### Property
- `id`
- `name` — tên khu trọ
- `address`
- `electric_unit_price` — đơn giá điện mặc định (VNĐ/kWh)
- `water_unit_price_meter` — đơn giá nước theo đồng hồ (VNĐ/m³)
- `water_unit_price_person` — đơn giá nước theo đầu người (VNĐ/người/tháng)

#### Room
- `id`, `property_id`
- `room_number` — bắt buộc, duy nhất trong cùng `property_id`
- `floor`
- `room_type` — Phòng đơn / Phòng đôi / Studio / Gác lửng
- `base_rent_price` — giá niêm yết (VNĐ/tháng)
- `area` — m²
- `max_occupants` — số người tối đa
- `rental_status` — `AVAILABLE` | `OCCUPIED`
- `is_under_maintenance` — cờ true/false, **tách riêng khỏi rental_status**
- `note`

> **Lý do tách `is_under_maintenance` ra khỏi trạng thái:** một phòng có thể vừa đang có khách ở, vừa đang sửa máy nước nóng. Nếu gộp vào một enum thì không mô tả được tình huống này.

#### Person
Lưu thông tin một con người. **Không gắn với phòng nào.** Một người có thể đổi phòng, đổi hợp đồng, quay lại sau vài năm — vẫn dùng chung một bản ghi Person.

Nhóm trường bắt buộc (đủ để tính tiền và liên lạc):
- `id`, `property_id`
- `full_name` — họ và tên đầy đủ
- `date_of_birth`
- `gender` — `MALE` | `FEMALE` | `OTHER`
- `id_card_number` — số CCCD
- `phone`

Nhóm trường phục vụ khai báo tạm trú (cho phép để trống lúc đầu, điền bổ sung sau):
- `id_card_issue_date` — ngày cấp CCCD
- `id_card_issue_place` — nơi cấp
- `permanent_address` — nơi thường trú, ghi đầy đủ đến cấp xã/phường
- `hometown` — quê quán
- `nationality` — quốc tịch, mặc định "Việt Nam"
- `ethnicity` — dân tộc
- `occupation` — nghề nghiệp
- `workplace` — nơi làm việc
- `id_card_front_image`, `id_card_back_image` — ảnh chụp CCCD hai mặt

Trường khác:
- `note`
- Ràng buộc duy nhất: `id_card_number` trong cùng `property_id` (cho phép rỗng)

> **Vì sao tách Person ra khỏi Contract:** nếu lưu người ở ngay trong hợp đồng, thì một người chuyển từ P.101 sang P.205 sẽ bị nhập lại từ đầu, tạo hai bản ghi trùng CCCD. Khi cần tra "người này đã ở đây bao lâu" thì không tra được.

#### ContractOccupant
Nối một Person với một Contract, kèm khoảng thời gian.

- `id`, `contract_id`, `person_id`
- `role` — `REPRESENTATIVE` (người ký hợp đồng) | `MEMBER` (người ở cùng)
- `relationship_to_representative` — quan hệ với người đại diện: Vợ/Chồng, Con, Anh/Chị/Em, Bạn cùng phòng, Khác. Người đại diện thì để rỗng.
- `move_in_date` — ngày bắt đầu ở
- `move_out_date` — ngày rời đi, để rỗng nghĩa là **đang ở**
- `is_counted_for_billing` — true/false. Mặc định true. Dùng cho trường hợp trẻ nhỏ không tính tiền nước.
- `temp_residence_status` — `NOT_DECLARED` | `DECLARED` | `EXPIRED`
- `temp_residence_from`, `temp_residence_to` — thời hạn tạm trú đã đăng ký
- `temp_residence_note`
- Ràng buộc: một `person_id` chỉ có tối đa 01 bản ghi đang mở (`move_out_date` rỗng) trong toàn hệ thống

> **Vì sao phải có `move_in_date` và `move_out_date` cho từng người:** người ở cùng thay đổi giữa kỳ hợp đồng rất thường xuyên. Bạn cùng phòng dọn đi tháng 5, người mới vào tháng 6, nhưng hợp đồng vẫn của cùng một người đại diện. Nếu chỉ lưu danh sách phẳng không có ngày tháng, thì:
> 1. Không tính đúng được tiền nước theo đầu người của từng tháng.
> 2. Không trả lời được câu hỏi của công an phường: "tháng 5 ai ở trong phòng này?"

#### Contract
- `id`, `property_id`, `room_id`
- `contract_code` — mã hợp đồng, tự sinh
- `start_date` — ngày bắt đầu ở
- `actual_end_date` — ngày kết thúc thực tế, NULL khi hợp đồng còn chạy
- `rent_price` — **giá thuê chốt tại hợp đồng.** Copy từ `Room.base_rent_price` lúc tạo, sau đó độc lập.
- `deposit_amount` — tiền cọc
- `billing_occupant_count_override` — cho phép rỗng. Rỗng thì hệ thống tự đếm từ danh sách nhân khẩu. Xem mục 13.3.
- `water_billing_mode` — `BY_METER` | `BY_PERSON`
- `electric_unit_price_override` — cho phép rỗng, rỗng thì lấy của Property
- `water_unit_price_override` — cho phép rỗng
- `status` — `ACTIVE` | `ENDED`

> **Contract không còn cột `tenant_id`.** Người đại diện được lấy từ bảng ContractOccupant, dòng có `role = REPRESENTATIVE`. Lý do: nếu vừa lưu `tenant_id` ở Contract vừa lưu dòng đại diện ở ContractOccupant, hai chỗ này sẽ lệch nhau khi đổi người đại diện. Một dữ liệu chỉ nên có một nguồn duy nhất.

> **Vì sao `rent_price` phải nằm ở Contract, không phải chỉ ở Room:** khi chủ trọ tăng giá niêm yết của phòng, khách đang thuê phải giữ giá cũ. Nếu hóa đơn đọc giá trực tiếp từ Room thì mọi hợp đồng cũ sẽ bị đổi giá.

#### ServiceItem
- `id`, `property_id`
- `name` — ví dụ: Internet, Phí rác, Gửi xe
- `default_price`
- `charge_type` — `FIXED` (cố định mỗi tháng) | `PER_PERSON` | `PER_QUANTITY` (ví dụ mỗi xe)
- `is_active`

#### ContractService
- `id`, `contract_id`, `service_item_id`
- `unit_price` — giá chốt cho hợp đồng này
- `quantity` — số lượng, ví dụ 2 xe máy
- `effective_from` — ngày bắt đầu có hiệu lực, bắt buộc
- `effective_to` — ngày kết thúc hiệu lực, NULL nghĩa là đang áp dụng

> Dùng date range thay vì `is_active` để lưu được lịch sử thay đổi giá/số lượng. Đổi giá hoặc số lượng trong tháng: đóng bản cũ (`effective_to = đầu tháng sau`), tạo bản mới (`effective_from = đầu tháng sau`). Khoảng hiệu lực `[effective_from, effective_to)`, NULL cuối = chưa kết thúc.

#### BillingPeriod
- `id`, `property_id`
- `month`, `year`
- `period_label` — ví dụ "Tháng 03/2026"
- `closing_date` — ngày chốt chỉ số
- `status` — `OPEN` | `CLOSED`
- Ràng buộc duy nhất: (`property_id`, `month`, `year`)

#### MeterReading
- `id`, `room_id`, `contract_id`, `billing_period_id`
- `utility_type` — `ELECTRIC` | `WATER`
- `previous_index` — chỉ số cũ, hệ thống tự điền
- `current_index` — chỉ số mới, chủ trọ nhập
- `is_opening_reading` — true nếu đây là chỉ số khởi điểm lúc ký hợp đồng
- `meter_was_replaced` — true nếu vừa thay công tơ mới
- `index_before_replacement` — chỉ số cuối cùng của công tơ cũ (chỉ dùng khi `meter_was_replaced` = true)
- `consumption` — kết quả tính, lưu lại
- `reading_date`
- `note`
- Ràng buộc duy nhất: (`room_id`, `billing_period_id`, `utility_type`)

#### Invoice
- `id`, `contract_id`, `room_id`, `billing_period_id`
- `invoice_code`
- `issue_date`, `due_date`
- `period_from`, `period_to` — khoảng thời gian tính tiền phòng
- `subtotal` — tổng các dòng chi tiết
- `total_amount` — số tiền phải trả cuối cùng
- `paid_amount` — tổng đã trả, tính từ bảng Payment
- `remaining_amount` — `total_amount - paid_amount`
- `status` — `DRAFT` | `ISSUED` | `PARTIAL` | `PAID` | `VOID`
- `is_final_invoice` — true nếu đây là hóa đơn thanh lý
- `void_reason`
- Ràng buộc duy nhất: (`contract_id`, `billing_period_id`) — chỉ tính hóa đơn chưa bị hủy. Ràng buộc này chặn phát hành trùng.

#### InvoiceLineItem
- `id`, `invoice_id`
- `line_type` — xem bảng bên dưới
- `description` — mô tả hiển thị trên hóa đơn
- `quantity`
- `unit` — kWh / m³ / người / tháng / cái
- `unit_price` — **đơn giá đóng băng tại thời điểm phát hành**
- `amount` — `quantity × unit_price`
- `sort_order`

Các giá trị `line_type`:

| line_type | Ý nghĩa | Dấu |
|---|---|---|
| `RENT` | Tiền phòng | + |
| `ELECTRIC` | Tiền điện | + |
| `WATER_METER` | Tiền nước theo đồng hồ | + |
| `WATER_PERSON` | Tiền nước theo đầu người | + |
| `SERVICE` | Dịch vụ khác | + |
| `DAMAGE` | Bồi thường hư hỏng | + |
| `DEPOSIT_APPLY` | Trừ tiền cọc vào hóa đơn | − |
| `DISCOUNT` | Giảm giá | − |
| `ADJUSTMENT` | Điều chỉnh thủ công | +/− |

> **Vì sao phải có bảng dòng chi tiết thay vì một công thức cứng:** công thức cứng `Tổng = Phòng + Điện + Nước + Dịch vụ` không chứa được tiền cọc, giảm giá, bồi thường, hay điều chỉnh. Bảng dòng chi tiết chứa được tất cả, và cho phép in hóa đơn rõ ràng để khách kiểm tra.

#### Payment
- `id`, `invoice_id`
- `amount`
- `payment_method` — `CASH` | `BANK_TRANSFER`
- `paid_at`
- `note`
- `created_at`

---

## 3. MÁY TRẠNG THÁI

### 3.1. Phòng

```
AVAILABLE  ──(tạo hợp đồng)──▶  OCCUPIED
OCCUPIED   ──(thanh lý hợp đồng)──▶  AVAILABLE
```

Cờ `is_under_maintenance` bật/tắt độc lập, không phụ thuộc trạng thái trên.

### 3.2. Hợp đồng

```
ACTIVE  ──(thanh lý)──▶  ENDED
```

Hợp đồng ở trạng thái `ENDED` không thể sửa, không thể tạo hóa đơn mới.

### 3.3. Hóa đơn

```
DRAFT ──(phát hành)──▶ ISSUED ──(trả một phần)──▶ PARTIAL ──(trả đủ)──▶ PAID
                          │                          │
                          └────(trả đủ ngay)─────────┴──▶ PAID

DRAFT  ──(xóa)──▶  (biến mất hoàn toàn)
ISSUED / PARTIAL  ──(hủy)──▶  VOID
PAID  ──▶  không hủy được
```

Quy tắc chuyển trạng thái theo tiền:
- `paid_amount = 0` → `ISSUED`
- `0 < paid_amount < total_amount` → `PARTIAL`
- `paid_amount >= total_amount` → `PAID`

Trạng thái tự động cập nhật mỗi khi thêm hoặc xóa một bản ghi Payment. Chủ trọ không sửa trạng thái bằng tay.

> **Vì sao có `DRAFT`:** chủ trọ cần xem lại số tiền trước khi gửi cho khách. Phát hành thẳng rồi mới phát hiện gõ nhầm chỉ số là tình huống rất hay xảy ra.

---

## 4. CẤU HÌNH DỊCH VỤ & ĐƠN GIÁ

### 4.1. Thứ tự ưu tiên khi lấy đơn giá

Khi tính tiền, hệ thống tìm đơn giá theo thứ tự:
1. Giá ghi đè trên hợp đồng (`Contract.electric_unit_price_override`)
2. Nếu rỗng → giá mặc định của khu nhà (`Property.electric_unit_price`)

Nguyên tắc tương tự cho nước và cho từng dịch vụ.

### 4.2. Quy tắc đóng băng giá

Khi hóa đơn chuyển từ `DRAFT` sang `ISSUED`, toàn bộ đơn giá được **sao chép** vào từng dòng `InvoiceLineItem`. Sau đó hóa đơn không đọc lại bảng cấu hình nữa.

Kết quả: chủ trọ tăng giá điện tháng 4, hóa đơn tháng 3 giữ nguyên số tiền cũ.

---

## 5. LUỒNG NGHIỆP VỤ

### F-01. Thêm phòng mới
1. Chủ trọ mở màn hình Quản lý phòng, bấm "Thêm phòng".
2. Nhập: số phòng, tầng, loại phòng, giá thuê cơ bản, diện tích, số người tối đa.
3. Hệ thống kiểm tra: số phòng không rỗng, không trùng trong cùng khu; giá và diện tích > 0.
4. Lưu. Phòng có `rental_status = AVAILABLE`, `is_under_maintenance = false`.

### F-02. Sửa thông tin phòng
1. Chọn phòng, sửa thông tin.
2. Nếu sửa `base_rent_price`: hệ thống hiện cảnh báo "Giá mới chỉ áp dụng cho hợp đồng ký sau. Hợp đồng đang chạy giữ nguyên giá cũ."
3. Lưu.

### F-03. Bật/tắt trạng thái bảo trì
1. Chọn phòng, bật cờ bảo trì, nhập ghi chú.
2. Không có ràng buộc chặn. Phòng đang có khách vẫn bật bảo trì được.
3. Phòng đang bảo trì mà `AVAILABLE` thì bị ẩn khỏi danh sách "phòng sẵn cho thuê".

### F-04. Tạo hợp đồng (gán khách vào phòng)
1. Chọn một phòng có `rental_status = AVAILABLE`.
2. Nhập **người đại diện**: họ tên, ngày sinh, giới tính, số CCCD, số điện thoại. (Hoặc chọn người đã có trong hệ thống bằng cách tìm theo CCCD hoặc số điện thoại.)
3. Nhập thông tin hợp đồng:
   - Ngày bắt đầu
   - Ngày kết thúc dự kiến (có thể để rỗng)
   - Giá thuê — mặc định lấy từ phòng, sửa được
   - Tiền cọc
   - Cách tính nước: theo đồng hồ hay theo đầu người
3b. **Nhập những người ở cùng** (nếu có). Mỗi người: họ tên, ngày sinh, giới tính, CCCD, quan hệ với người đại diện. Bước này **bỏ qua được**, bổ sung sau ở luồng F-04b.
4. **Nhập chỉ số khởi điểm:** chỉ số điện và chỉ số nước tại ngày vào ở.
5. Chọn các dịch vụ áp dụng (internet, rác, xe...) và số lượng.
6. Bấm "Tạo hợp đồng". Hệ thống thực hiện:
   - Tạo bản ghi Contract với `status = ACTIVE`
   - Tạo bản ghi Person cho từng người chưa có trong hệ thống
   - Tạo bản ghi ContractOccupant cho từng người, `move_in_date` = ngày bắt đầu hợp đồng, `temp_residence_status = NOT_DECLARED`
   - Tạo 2 bản ghi MeterReading với `is_opening_reading = true`
   - Tạo các bản ghi ContractService
   - Đổi `Room.rental_status` sang `OCCUPIED`

> **Bước 4 là bước bắt buộc.** Không có chỉ số khởi điểm thì hóa đơn tháng đầu tiên không có "số cũ" để trừ.

### F-04b. Quản lý nhân khẩu trong phòng
Luồng này chạy bất cứ lúc nào trong đời hợp đồng, không chỉ lúc ký.

**Thêm người mới vào phòng:**
1. Mở chi tiết hợp đồng, tab "Nhân khẩu", bấm "Thêm người".
2. Hệ thống hỏi CCCD hoặc số điện thoại trước. Nếu người này đã từng ở đây, hệ thống hiện ra để chọn lại, không phải gõ lại.
3. Nhập họ tên, ngày sinh, giới tính, quan hệ với người đại diện, ngày bắt đầu ở.
4. Chọn có tính vào số người thu tiền nước hay không (`is_counted_for_billing`).
5. Lưu. Hệ thống tạo ContractOccupant với `move_out_date` rỗng.

**Ghi nhận người rời đi:**
1. Trong tab "Nhân khẩu", bấm "Đánh dấu đã rời đi" ở dòng của người đó.
2. Nhập ngày rời đi.
3. Hệ thống điền `move_out_date`. **Không xóa bản ghi.** Lịch sử phải giữ lại để tra cứu về sau.

**Đổi người đại diện:**
1. Chọn một người đang ở, bấm "Đặt làm người đại diện".
2. Hệ thống đổi `role` của người cũ thành `MEMBER` và của người mới thành `REPRESENTATIVE`.
3. Ghi lại thời điểm thay đổi vào `note`.

**Cập nhật trạng thái tạm trú:**
1. Sau khi chủ trọ khai báo xong bên ngoài hệ thống, quay lại đánh dấu `temp_residence_status = DECLARED`.
2. Nhập thời hạn tạm trú từ ngày nào đến ngày nào.
3. Hệ thống tự chuyển sang `EXPIRED` khi quá `temp_residence_to`.

### F-04c. Xuất danh sách nhân khẩu
1. Chủ trọ chọn "Xuất danh sách nhân khẩu".
2. Chọn phạm vi: toàn khu, hoặc một phòng cụ thể.
3. Chọn mốc thời gian: những người đang ở **tại ngày** nào.
4. Hệ thống xuất file Excel gồm các cột: số phòng, họ tên, ngày sinh, giới tính, số CCCD, ngày cấp, nơi cấp, quê quán, nơi thường trú, nghề nghiệp, số điện thoại, quan hệ với chủ hộ, ngày bắt đầu ở, trạng thái tạm trú.
5. Chủ trọ tự dùng file này để khai báo hoặc nộp cho công an phường.

### F-05. Mở kỳ hóa đơn
1. Chủ trọ bấm "Mở kỳ mới", chọn tháng/năm.
2. Hệ thống kiểm tra kỳ đó chưa tồn tại.
3. Tạo BillingPeriod với `status = OPEN`.
4. Hệ thống sinh sẵn danh sách các phòng cần ghi chỉ số = tất cả phòng có hợp đồng `ACTIVE` trong kỳ.

### F-06. Ghi chỉ số điện nước (luồng chính)
1. Chủ trọ mở kỳ đang `OPEN`, thấy danh sách phòng dạng bảng nhập nhanh.
2. Mỗi dòng hiển thị: số phòng, tên khách, chỉ số điện cũ, ô nhập chỉ số điện mới, chỉ số nước cũ, ô nhập chỉ số nước mới.
   - Chỉ số cũ = `current_index` của bản ghi MeterReading gần nhất của phòng đó, cùng loại.
   - Phòng tính nước theo đầu người: ô nhập nước bị khóa, hiển thị số người thay vào đó.
3. Chủ trọ nhập lần lượt. Hệ thống tính và hiện ngay mức tiêu thụ + thành tiền tạm tính.
4. Nếu chỉ số mới < chỉ số cũ: hệ thống chặn và hỏi "Có phải bạn vừa thay công tơ mới?"
   - Nếu đúng: mở thêm ô nhập `index_before_replacement`.
   - Nếu không: buộc nhập lại.
5. Bấm "Lưu chỉ số". Có thể lưu từng phần, quay lại nhập tiếp sau.

### F-07. Tạo hóa đơn nháp
1. Sau khi nhập đủ chỉ số, chủ trọ bấm "Tạo hóa đơn cho kỳ này".
2. Hệ thống tạo Invoice `DRAFT` cho từng hợp đồng `ACTIVE`, kèm đầy đủ dòng chi tiết (xem mục 6).
3. Chủ trọ xem lại từng hóa đơn. Trong trạng thái `DRAFT` được phép:
   - Sửa chỉ số (hệ thống tính lại hóa đơn)
   - Thêm dòng `ADJUSTMENT` hoặc `DISCOUNT` thủ công
   - Xóa hóa đơn nháp

### F-08. Phát hành hóa đơn
1. Chủ trọ bấm "Phát hành" cho một hóa đơn, hoặc "Phát hành tất cả".
2. Hệ thống:
   - Đóng băng toàn bộ đơn giá vào dòng chi tiết
   - Đặt `issue_date` = hôm nay, `due_date` theo cấu hình (mặc định: ngày 5 tháng sau)
   - Đổi `status` sang `ISSUED`
3. Khi mọi hóa đơn trong kỳ đã phát hành, chủ trọ bấm "Chốt kỳ" → `BillingPeriod.status = CLOSED`. Sau đó chỉ số trong kỳ bị khóa.

### F-09. Xuất và gửi hóa đơn
1. Chủ trọ chọn hóa đơn, bấm "Xuất".
2. Hệ thống sinh file (PDF hoặc ảnh) chứa: thông tin phòng, khách, kỳ, bảng dòng chi tiết, tổng tiền, hạn trả, thông tin chuyển khoản.
3. Chủ trọ tự gửi cho khách bằng Zalo hoặc in ra.

### F-10. Ghi nhận thanh toán
1. Chủ trọ mở hóa đơn, bấm "Ghi nhận thanh toán".
2. Nhập: số tiền, hình thức (tiền mặt / chuyển khoản), ngày trả, ghi chú.
3. Hệ thống tạo bản ghi Payment, cộng dồn `paid_amount`, cập nhật `status` theo quy tắc ở mục 3.3.
4. Cho phép ghi nhiều lần cho cùng một hóa đơn.
5. Cho phép xóa một bản ghi Payment nếu ghi nhầm. Trạng thái tự tính lại.

### F-11. Hủy hóa đơn đã phát hành
1. Chủ trọ bấm "Hủy hóa đơn", nhập lý do bắt buộc.
2. Hệ thống chặn nếu `status = PAID`.
3. Nếu đã có thanh toán một phần: hiện cảnh báo, yêu cầu xóa hết bản ghi Payment trước.
4. Đổi `status` sang `VOID`. Hóa đơn vẫn nằm trong hệ thống, không xóa.
5. Sau khi hủy, chủ trọ tạo hóa đơn mới cho cùng kỳ được (vì ràng buộc duy nhất bỏ qua hóa đơn `VOID`).

### F-12. Thanh lý hợp đồng
1. Chủ trọ chọn hợp đồng `ACTIVE`, bấm "Thanh lý".
2. Nhập ngày kết thúc thực tế.
3. Nhập chỉ số điện nước cuối cùng tại ngày đó.
4. Nhập các khoản bồi thường hư hỏng (nếu có).
5. Hệ thống tạo **hóa đơn thanh lý** (`is_final_invoice = true`) gồm:
   - Tiền phòng chia theo số ngày ở trong tháng cuối
   - Tiền điện nước từ kỳ trước đến ngày kết thúc
   - Dịch vụ, chia theo ngày nếu cần
   - Dòng `DAMAGE` nếu có
   - Dòng `DEPOSIT_APPLY` = − số tiền cọc
6. Kết quả có thể ra số dương (khách còn phải trả) hoặc số âm (chủ trọ phải hoàn cọc).
7. Chủ trọ ghi nhận thanh toán hoặc ghi nhận hoàn cọc.
8. Khi hóa đơn thanh lý ở trạng thái `PAID`:
   - `Contract.status` → `ENDED`
   - `Room.rental_status` → `AVAILABLE`

### F-13. Màn hình tổng quan
Hiển thị:
- Tổng số phòng / đang thuê / đang trống / đang bảo trì
- Doanh thu kỳ hiện tại: đã phát hành / đã thu / còn nợ
- Danh sách hóa đơn quá hạn, sắp xếp theo số tiền nợ giảm dần
- Danh sách phòng chưa ghi chỉ số trong kỳ đang mở

---

## 6. CÔNG THỨC TÍNH TIỀN

### 6.1. Tổng hóa đơn

```
total_amount = TỔNG(amount của tất cả InvoiceLineItem thuộc hóa đơn)
```

Không có công thức cứng nào khác. Mọi khoản tiền đều là một dòng chi tiết.

### 6.2. Tiền phòng (`RENT`)

Trường hợp ở trọn tháng:
```
quantity   = 1
unit       = "tháng"
unit_price = Contract.rent_price
amount     = Contract.rent_price
```

Trường hợp ở không trọn tháng (vào hoặc ra giữa tháng):
```
so_ngay_o       = period_to − period_from + 1
so_ngay_trong_thang = số ngày thực tế của tháng đó (28/29/30/31)

quantity   = so_ngay_o
unit       = "ngày"
unit_price = Contract.rent_price / so_ngay_trong_thang   (làm tròn đến đồng)
amount     = quantity × unit_price
```

### 6.3. Tiền điện (`ELECTRIC`)

Trường hợp thường:
```
consumption = current_index − previous_index
```

Trường hợp vừa thay công tơ (`meter_was_replaced = true`):
```
consumption = (index_before_replacement − previous_index) + current_index
```

Thành tiền:
```
quantity   = consumption
unit       = "kWh"
unit_price = Contract.electric_unit_price_override ?? Property.electric_unit_price
amount     = quantity × unit_price
```

### 6.4. Tiền nước

Nếu `Contract.water_billing_mode = BY_METER` → dòng `WATER_METER`:
```
quantity   = consumption (m³), tính giống điện
unit       = "m³"
unit_price = giá nước theo đồng hồ
amount     = quantity × unit_price
```

Nếu `Contract.water_billing_mode = BY_PERSON` → dòng `WATER_PERSON`:
```
so_nguoi_tu_dem = ĐẾM các ContractOccupant thỏa cả 3 điều kiện:
                    - is_counted_for_billing = true
                    - move_in_date  <= ngày chốt kỳ
                    - move_out_date rỗng HOẶC move_out_date >= ngày chốt kỳ

quantity   = Contract.billing_occupant_count_override ?? so_nguoi_tu_dem
unit       = "người"
unit_price = giá nước theo đầu người
amount     = quantity × unit_price
```

Cách đếm này cũng áp dụng cho mọi dịch vụ có `charge_type = PER_PERSON` ở mục 6.5.

### 6.5. Dịch vụ khác (`SERVICE`)

Với mỗi ContractService đang `is_active`:

| charge_type | quantity | amount |
|---|---|---|
| `FIXED` | 1 | `unit_price` |
| `PER_PERSON` | số người tính theo công thức ở mục 6.4 | `quantity × unit_price` |
| `PER_QUANTITY` | `ContractService.quantity` | `quantity × unit_price` |

### 6.6. Ví dụ tính đầy đủ

**Bối cảnh:** Phòng P.201, kỳ tháng 03/2026, khách ở trọn tháng.
- Giá thuê hợp đồng: 3.000.000 đ/tháng
- Điện: chỉ số cũ 1.250, chỉ số mới 1.395, đơn giá 3.500 đ/kWh
- Nước: theo đồng hồ, cũ 82, mới 89, đơn giá 15.000 đ/m³
- Internet: cố định 100.000 đ
- Gửi xe: 2 xe × 80.000 đ
- Số người ở: 2

**Hóa đơn:**

| # | Khoản mục | Số lượng | Đơn vị | Đơn giá | Thành tiền |
|---|---|---|---|---|---|
| 1 | Tiền phòng tháng 03/2026 | 1 | tháng | 3.000.000 | 3.000.000 |
| 2 | Tiền điện (1.250 → 1.395) | 145 | kWh | 3.500 | 507.500 |
| 3 | Tiền nước (82 → 89) | 7 | m³ | 15.000 | 105.000 |
| 4 | Internet | 1 | tháng | 100.000 | 100.000 |
| 5 | Gửi xe | 2 | xe | 80.000 | 160.000 |
| | **TỔNG CỘNG** | | | | **3.872.500** |

**Ví dụ hóa đơn thanh lý** — khách trả phòng ngày 12/04/2026, cọc 3.000.000 đ, làm vỡ kính 200.000 đ:

| # | Khoản mục | Số lượng | Đơn vị | Đơn giá | Thành tiền |
|---|---|---|---|---|---|
| 1 | Tiền phòng 01/04 → 12/04 | 12 | ngày | 100.000 | 1.200.000 |
| 2 | Tiền điện (1.395 → 1.440) | 45 | kWh | 3.500 | 157.500 |
| 3 | Tiền nước (89 → 92) | 3 | m³ | 15.000 | 45.000 |
| 4 | Internet | 1 | tháng | 100.000 | 100.000 |
| 5 | Bồi thường vỡ kính | 1 | cái | 200.000 | 200.000 |
| 6 | Trừ tiền cọc | 1 | | −3.000.000 | −3.000.000 |
| | **TỔNG CỘNG** | | | | **−1.297.500** |

Số âm nghĩa là chủ trọ phải hoàn lại khách 1.297.500 đ.

---

## 7. BUSINESS RULES

Mỗi luật dưới đây cho ra một kết quả xác định. Không có luật nào ghi "tùy chính sách".

### Nhóm Phòng
| Mã | Luật | Hành vi |
|---|---|---|
| BR-RM-01 | Số phòng phải duy nhất trong cùng khu nhà | **Chặn** |
| BR-RM-02 | Không xóa phòng đã từng có hợp đồng | **Chặn.** Chỉ cho phép đánh dấu ngừng sử dụng |
| BR-RM-03 | Đổi `base_rent_price` không ảnh hưởng hợp đồng đang chạy | **Cảnh báo** rồi cho qua |
| BR-RM-04 | Bật cờ bảo trì không bị chặn bởi bất kỳ điều kiện nào | **Cho qua** |

> Luật BR-RM-02 của bản cũ ("không chuyển sang bảo trì nếu còn hóa đơn chưa trả") đã bị bỏ. Lý do: khách nợ tiền không phải lý do để cấm sửa chữa phòng. Hai việc này không liên quan nhau.

### Nhóm Hợp đồng
| Mã | Luật | Hành vi |
|---|---|---|
| BR-CT-01 | Chỉ tạo hợp đồng cho phòng `AVAILABLE` | **Chặn** |
| BR-CT-02 | Một phòng chỉ có tối đa 01 hợp đồng `ACTIVE` tại một thời điểm | **Chặn** |
| BR-CT-03 | Bắt buộc nhập chỉ số điện nước khởi điểm khi tạo hợp đồng | **Chặn** |
| BR-CT-04 | Số người đang ở không vượt `Room.max_occupants` | **Cảnh báo** rồi cho qua |
| BR-CT-07 | Mỗi hợp đồng `ACTIVE` phải có đúng 01 người `REPRESENTATIVE` đang ở | **Chặn** |
| BR-CT-05 | Không sửa hợp đồng `ENDED` | **Chặn** |
| BR-CT-06 | Không thanh lý hợp đồng khi còn hóa đơn `ISSUED` hoặc `PARTIAL` chưa xử lý | **Cảnh báo** và hiển thị danh sách hóa đơn nợ, cho phép chủ trọ vẫn tiếp tục |

### Nhóm Nhân khẩu
| Mã | Luật | Hành vi |
|---|---|---|
| BR-OC-01 | Một người không được đang ở hai phòng cùng lúc | **Chặn.** Hệ thống báo người này đang ở phòng nào |
| BR-OC-02 | `move_in_date` không được trước `Contract.start_date` | **Chặn** |
| BR-OC-03 | `move_out_date` phải sau `move_in_date` | **Chặn** |
| BR-OC-04 | Không xóa cứng bản ghi nhân khẩu | **Chặn.** Chỉ đánh dấu đã rời đi |
| BR-OC-05 | Không đánh dấu rời đi cho người đại diện khi hợp đồng còn `ACTIVE` | **Chặn.** Phải đổi người đại diện trước |
| BR-OC-06 | CCCD trùng với người đã có trong hệ thống | **Cảnh báo** và gợi ý chọn lại người cũ thay vì tạo mới |
| BR-OC-07 | Khi thanh lý hợp đồng, mọi nhân khẩu chưa có `move_out_date` được tự điền bằng ngày kết thúc hợp đồng | **Tự động** |
| BR-OC-08 | Sửa danh sách nhân khẩu của kỳ đã `CLOSED` không làm thay đổi hóa đơn đã phát hành | **Tự động.** Đơn giá và số lượng đã đóng băng trong dòng chi tiết |

### Nhóm Chỉ số
| Mã | Luật | Hành vi |
|---|---|---|
| BR-MT-01 | `current_index >= previous_index` | **Chặn**, trừ khi bật `meter_was_replaced` |
| BR-MT-02 | Chỉ số phải là số nguyên không âm | **Chặn** |
| BR-MT-03 | Một phòng chỉ có 01 bản ghi chỉ số mỗi loại trong mỗi kỳ | **Chặn** |
| BR-MT-04 | Không sửa chỉ số của kỳ đã `CLOSED` | **Chặn.** Phải mở lại kỳ trước |
| BR-MT-05 | Mức tiêu thụ cao hơn 300% trung bình 3 kỳ gần nhất | **Cảnh báo** rồi cho qua |
| BR-MT-06 | Sửa chỉ số của kỳ N làm sai "số cũ" của kỳ N+1 | **Chặn** nếu kỳ N+1 đã tồn tại chỉ số |

> BR-MT-06 là luật quan trọng nhất trong nhóm này. Chỉ số các kỳ nối nhau thành chuỗi. Sửa một mắt xích ở giữa gây sai dây chuyền cho tất cả các kỳ sau.

### Nhóm Hóa đơn
| Mã | Luật | Hành vi |
|---|---|---|
| BR-IV-01 | Mỗi hợp đồng chỉ có 01 hóa đơn không bị hủy trong mỗi kỳ | **Chặn** |
| BR-IV-02 | Không phát hành hóa đơn nếu thiếu chỉ số điện hoặc nước | **Chặn** |
| BR-IV-03 | Không sửa dòng chi tiết của hóa đơn đã `ISSUED` trở lên | **Chặn.** Phải hủy và tạo lại |
| BR-IV-04 | Không hủy hóa đơn `PAID` | **Chặn** |
| BR-IV-05 | Không hủy hóa đơn còn bản ghi Payment | **Chặn.** Phải xóa Payment trước |
| BR-IV-06 | `paid_amount` không vượt `total_amount` | **Cảnh báo** rồi cho qua, ghi phần dư vào ghi chú |
| BR-IV-07 | Không tạo hóa đơn cho hợp đồng `ENDED` | **Chặn** |
| BR-IV-08 | `due_date` phải sau `issue_date` | **Chặn** |

---

## 8. QUY TẮC KIỂM TRA DỮ LIỆU (VALIDATION)

| Trường | Quy tắc |
|---|---|
| `room_number` | Bắt buộc, tối đa 20 ký tự, duy nhất trong khu |
| `base_rent_price`, `rent_price` | Số nguyên > 0 |
| `area` | Số thực > 0 |
| `max_occupants` | Số nguyên >= 1 |
| `billing_occupant_count_override` | Cho phép rỗng. Nếu có, số nguyên >= 0 |
| `Person.full_name` | Bắt buộc, tối đa 100 ký tự |
| `Person.date_of_birth` | Bắt buộc, phải là ngày quá khứ |
| `Person.gender` | Bắt buộc |
| `phone` | Bắt buộc với người đại diện. Người ở cùng cho phép rỗng. 10 chữ số, bắt đầu bằng 0 |
| `id_card_number` | 12 chữ số (CCCD). Bắt buộc với người từ 14 tuổi trở lên. Cho phép rỗng với trẻ dưới 14 tuổi |
| `id_card_issue_date` | Nếu có, phải là ngày quá khứ |
| `move_in_date` | Bắt buộc |
| `temp_residence_to` | Nếu có, phải sau `temp_residence_from` |
| `start_date` | Bắt buộc |
| `actual_end_date` | Nếu có, phải sau hoặc bằng `start_date` |
| `deposit_amount` | Số nguyên >= 0 |
| Mọi đơn giá | Số nguyên >= 0 |
| `current_index`, `previous_index` | Số nguyên >= 0 |
| `Payment.amount` | Số nguyên > 0 |

**Quy tắc làm tròn:** mọi số tiền làm tròn đến đơn vị đồng, làm tròn xuống (floor). Áp dụng ở từng dòng chi tiết, không áp dụng ở tổng. Cách này giữ đúng nguyên tắc "tổng bằng cộng các dòng".

---

## 9. CÁC TÌNH HUỐNG BIÊN (EDGE CASES)

| Tình huống | Cách xử lý |
|---|---|
| Khách vào ở giữa tháng | Tiền phòng chia theo ngày (mục 6.2). Điện nước tính từ chỉ số khởi điểm. |
| Khách trả phòng giữa tháng | Luồng F-12, hóa đơn thanh lý. |
| Chủ trọ quên ghi chỉ số một tháng | Kỳ sau vẫn ghi được. Mức tiêu thụ sẽ gộp 2 tháng. Hệ thống cảnh báo theo BR-MT-05. Chủ trọ có thể thêm dòng `ADJUSTMENT` để chia lại. |
| Thay công tơ mới, chỉ số về 0 | Bật `meter_was_replaced`, nhập chỉ số cuối của công tơ cũ. Công thức ở mục 6.3. |
| Chỉ số mới nhỏ hơn chỉ số cũ mà không thay công tơ | Chặn. Đây gần như luôn là lỗi gõ nhầm. |
| Phòng trống cả tháng | Không tạo hóa đơn. Vẫn hiện trong danh sách với ghi chú "Phòng trống". |
| Số người ở thay đổi giữa tháng | Hệ thống đếm số người đang ở tại ngày chốt kỳ (GD-13, công thức mục 6.4). Chủ trọ tự thêm dòng `ADJUSTMENT` nếu muốn chia chính xác theo ngày. |
| Người ở cùng dọn đi, người mới vào, hợp đồng không đổi | Đánh dấu `move_out_date` cho người cũ, thêm bản ghi mới cho người mới. Hợp đồng giữ nguyên. Số người thu tiền tự cập nhật từ kỳ sau. |
| Trẻ nhỏ, người già không tính tiền nước | Đặt `is_counted_for_billing = false` cho người đó. Người đó vẫn nằm trong danh sách nhân khẩu để khai báo tạm trú. |
| Người ở cùng chưa có CCCD (trẻ dưới 14 tuổi) | Cho phép để trống CCCD. Vẫn lưu họ tên, ngày sinh, quan hệ. |
| Người thuê không muốn cung cấp CCCD | Vẫn tạo được bản ghi với CCCD rỗng. Hệ thống hiện cảnh báo "thiếu dữ liệu khai báo tạm trú" trên màn hình tổng quan. |
| Khách ở ngắn ngày, không đăng ký tạm trú | Vẫn tạo bản ghi nhân khẩu với `temp_residence_status = NOT_DECLARED`. Hệ thống không tự phán xét đúng sai pháp lý. |
| Một người đã từng ở, nay quay lại | Tìm theo CCCD, chọn lại bản ghi Person cũ. Tạo ContractOccupant mới. Lịch sử hai lần ở đều giữ lại. |
| Người đại diện dọn đi nhưng người khác ở tiếp | Đổi người đại diện trước (F-04b), rồi mới đánh dấu người cũ rời đi. Hợp đồng cũ vẫn dùng được, hoặc chủ trọ chọn thanh lý và ký hợp đồng mới — tùy thỏa thuận. |
| Khách trả dư tiền | Ghi nhận đủ số tiền thật. Trạng thái thành `PAID`. Phần dư ghi vào ghi chú, xử lý thủ công. |
| Khách trả thiếu nhiều kỳ | Mỗi hóa đơn giữ trạng thái riêng. Màn hình tổng quan cộng dồn tổng nợ theo hợp đồng. |
| Khách đi mà còn nợ | Hóa đơn cũ giữ nguyên trạng thái `PARTIAL` hoặc `ISSUED`. Hợp đồng vẫn thanh lý được (BR-CT-06 chỉ cảnh báo). Khoản nợ vẫn tra cứu được theo tên khách. |
| Cọc lớn hơn tiền phải trả | Hóa đơn thanh lý ra số âm. Chủ trọ ghi nhận hoàn cọc. |
| Gõ nhầm chỉ số, phát hiện sau khi đã phát hành | Nếu chưa có thanh toán: hủy hóa đơn (F-11), sửa chỉ số, tạo lại. Nếu đã có thanh toán: xóa Payment trước. |

---

## 10. DANH SÁCH MÀN HÌNH CẦN LÀM

| Mã | Màn hình | Ưu tiên |
|---|---|---|
| S-01 | Tổng quan (dashboard) | Cao |
| S-02 | Danh sách phòng + thêm/sửa phòng | Cao |
| S-03 | Chi tiết phòng (thông tin + hợp đồng hiện tại + lịch sử hóa đơn) | Trung bình |
| S-04 | Tạo hợp đồng | Cao |
| S-05 | Chi tiết hợp đồng | Trung bình |
| S-06 | **Nhập chỉ số hàng loạt theo kỳ** | **Cao nhất** |
| S-07 | Danh sách hóa đơn theo kỳ | Cao |
| S-08 | Chi tiết hóa đơn (xem, sửa dòng, phát hành, ghi thanh toán) | Cao |
| S-09 | Xuất hóa đơn ra file | Trung bình |
| S-10 | Thanh lý hợp đồng | Cao |
| S-11 | Cấu hình đơn giá và danh mục dịch vụ | Cao |
| S-12 | Danh sách toàn bộ người từng ở (tra cứu theo tên, CCCD, số điện thoại) | Thấp |
| S-13 | **Tab Nhân khẩu trong chi tiết hợp đồng** — thêm người, đánh dấu rời đi, đổi đại diện, cập nhật trạng thái tạm trú | Cao |
| S-14 | Xuất danh sách nhân khẩu ra Excel | Trung bình |

**S-06 là màn hình quyết định sản phẩm này có dùng được không.** Chủ trọ dùng nó mỗi tháng, gõ liên tục 20–50 dòng. Nếu màn hình này chậm hoặc khó thao tác trên điện thoại, cả hệ thống mất giá trị. Ưu tiên: bảng nhập nhanh, chuyển ô bằng phím Tab hoặc Enter, tự lưu từng dòng.

---

## 11. LỘ TRÌNH SAU MVP

| Phase | Nội dung |
|---|---|
| Phase 2 | Module Chi phí + báo cáo lãi/lỗ theo tháng và theo phòng |
| Phase 2 | Nhắc nợ tự động qua Zalo OA hoặc email |
| Phase 2 | Sinh sẵn tờ khai tạm trú theo mẫu (điền dữ liệu vào biểu mẫu, xuất PDF để in và ký) |
| Phase 2 | Nhắc hạn tạm trú sắp hết, nhắc nhân khẩu chưa khai báo |
| Phase 3 | Quét ảnh CCCD tự điền thông tin (OCR) — giảm mạnh công gõ tay |
| Phase 3 | Role Khách thuê: xem hóa đơn, báo đã chuyển khoản (lúc này mới thêm trạng thái `PENDING`) |
| Phase 3 | Nhiều khu nhà trọ (giao diện; cấu trúc dữ liệu đã sẵn sàng) |
| Phase 4 | Nhiều chủ trọ dùng chung hệ thống (multi-tenant SaaS) |
| Phase 4 | Đối soát ngân hàng tự động, thanh toán online |

**Chuẩn bị cho Phase 4 ngay từ bây giờ:** thêm cột `owner_id` vào bảng `Property`. Thêm cột này lúc chưa có dữ liệu gần như không tốn công. Thêm sau khi đã chạy thật thì phải sửa mọi câu truy vấn và di chuyển dữ liệu.

---

## 12. CÂU HỎI CÒN MỞ

Sáu câu dưới đây tôi không tự quyết được vì phụ thuộc cách bạn đang vận hành thật.

1. **Điện tính giá phẳng hay bậc thang?** Tôi đang giả định giá phẳng (GD-07). Nếu bạn thu theo bậc thang giống EVN, cần thêm bảng cấu hình bậc và công thức tính khác hẳn.
2. **Tiền phòng thu trước hay thu sau?** Tôi giả định thu sau (GD-05). Nếu thu trước, một hóa đơn sẽ chứa hai kỳ khác nhau — tiền phòng của tháng tới, tiền điện của tháng vừa rồi. Mô hình dữ liệu phải đổi.
3. **Ngày chốt chỉ số của bạn là ngày nào?** Ảnh hưởng đến cách tính ngày trong hóa đơn thanh lý.
4. **Có phòng nào cho ở ghép, mỗi người một hợp đồng riêng không?** Nếu có, GD-02 sai và mô hình phải đổi lớn.
5. **Quy mô thật: bao nhiêu phòng?** Dưới 30 phòng thì làm web đơn giản là đủ. Trên 100 phòng thì màn hình S-06 cần thiết kế khác.
6. **Bạn muốn chạy trên điện thoại hay máy tính?** Chủ trọ thường cầm điện thoại đi ghi chỉ số. Nếu vậy S-06 phải thiết kế cho màn hình dọc, không phải bảng ngang.

7. **Trường dữ liệu tạm trú của bạn cần đến đâu?** Tôi chọn bộ trường theo mẫu tờ khai thay đổi thông tin cư trú (CT01). Bộ trường này có thể đã đổi. Bạn nên kiểm tra lại mẫu hiện hành ở công an phường nơi bạn quản lý.
8. **Bạn muốn bắt buộc nhập CCCD của mọi người ngay lúc tạo hợp đồng không?** Tôi chọn **không bắt buộc**. Lý do ở mục 13.2.

Trả lời được câu 1 và 2 là tôi chốt được toàn bộ mô hình dữ liệu để chuyển sang ERD.

---

## 13. GHI CHÚ VỀ QUẢN LÝ NHÂN KHẨU

### 13.1. Đây không phải thay đổi nhỏ
Yêu cầu "lưu toàn bộ người ở" đổi hình dạng của mô hình dữ liệu, không chỉ thêm một bảng.

Trước: `Contract` có 1 khách và 1 con số `occupant_count`. Quan hệ một-một.
Sau: `Contract` có nhiều người, mỗi người có khoảng thời gian riêng. Quan hệ nhiều-nhiều có thuộc tính thời gian.

Hệ quả kéo theo: số người thu tiền nước không còn là một con số cố định. Nó là **kết quả của một phép đếm phụ thuộc vào ngày**. Đây là lý do mục 6.4 phải viết lại.

### 13.2. Đừng bắt buộc nhập CCCD lúc tạo hợp đồng
Đây là chỗ dễ làm hỏng sản phẩm.

Tính thử: 30 phòng × 3 người = 90 người. Mỗi người khoảng 10 trường. Tức là 900 lần gõ, chưa kể chụp ảnh CCCD. Nếu hệ thống chặn không cho tạo hợp đồng khi thiếu dữ liệu, chủ trọ sẽ bỏ hệ thống ngay ngày đầu.

Cách tôi chọn:
- **Bắt buộc** với người đại diện: họ tên, ngày sinh, giới tính, CCCD, số điện thoại.
- **Không bắt buộc** với người ở cùng: chỉ cần họ tên và ngày sinh là tạo được.
- Màn hình tổng quan hiện một dòng nhắc: "Còn 12 người thiếu dữ liệu khai báo tạm trú". Bấm vào là tới danh sách cần điền.

Nguyên tắc: **nhắc, đừng chặn.** Dữ liệu tạm trú là việc quan trọng nhưng không gấp. Việc gấp là ghi chỉ số và thu tiền.

### 13.3. Vì sao số người thu tiền cần cho phép ghi đè
Số người theo pháp lý và số người theo thỏa thuận thu tiền là hai con số khác nhau.

Ví dụ thật: phòng có 3 người trong danh sách nhân khẩu. Nhưng một người đi làm xa, chỉ về cuối tuần. Chủ trọ và khách thỏa thuận thu tiền nước 2 người rưỡi, hoặc thu 2 người.

Nếu hệ thống chỉ đếm tự động và không cho sửa, chủ trọ sẽ phải làm sai lệch danh sách nhân khẩu để ra đúng số tiền. Khi đó dữ liệu tạm trú hỏng.

Cách xử lý: hai con số tách nhau.
- Danh sách nhân khẩu = sự thật pháp lý.
- `billing_occupant_count_override` = thỏa thuận thu tiền, để rỗng thì dùng số đếm tự động.
- Cờ `is_counted_for_billing` xử lý trường hợp cố định (trẻ nhỏ).

### 13.4. Hệ thống không tự khai báo tạm trú được
[Likely, cần bạn kiểm chứng lại] Việc khai báo tạm trú hiện làm qua VNeID hoặc cổng dịch vụ công về cư trú, hoặc nộp trực tiếp tại công an cấp xã/phường. Tôi không biết có API công khai nào cho ứng dụng tư nhân gọi vào để nộp hồ sơ thay người dùng.

Kết luận cho MVP: hệ thống **chỉ lưu và xuất dữ liệu**. Không hứa với người dùng rằng nó "đăng ký tạm trú". Nói đúng chức năng: "chuẩn bị sẵn dữ liệu để bạn khai báo".

Nếu sau này bạn tìm được đường tích hợp chính thức, mô hình dữ liệu hiện tại đã đủ trường để nối vào.

### 13.5. Dữ liệu CCCD là dữ liệu nhạy cảm
Bạn đang lưu số CCCD và ảnh CCCD của hàng chục người. [Certain] Đây là dữ liệu cá nhân được bảo vệ theo Nghị định 13/2023/NĐ-CP về bảo vệ dữ liệu cá nhân.

Ba việc tối thiểu cần làm ngay từ MVP, không đợi Phase sau:
1. Ảnh CCCD lưu ở kho riêng, không truy cập được bằng đường dẫn công khai. Dùng đường dẫn có hạn sử dụng (signed URL).
2. Bật mã hóa cho ổ lưu trữ và bật HTTPS.
3. Ghi nhật ký ai xem, ai sửa dữ liệu cá nhân (audit log).

Việc này rẻ lúc mới bắt đầu. Sửa sau khi đã có dữ liệu thật thì tốn công gấp nhiều lần.