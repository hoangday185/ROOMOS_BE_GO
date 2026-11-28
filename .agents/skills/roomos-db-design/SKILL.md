---
name: roomos-db-design
description: Continue RoomOS database design discussions, review or edit apps/api/db.dbml, and maintain decision handoffs across sessions. Use for discussing schema and business rules one issue at a time; implementation and migrations use roomos-database.
---

# RoomOS — trao đổi thiết kế DB và bàn giao

Các đường dẫn bên dưới tính từ gốc repo. Quyết định nghiệp vụ nằm trong DBML; skill này giữ quy trình làm việc, không chép lại danh sách quyết định để tránh hai nguồn lệch nhau.

## Tiếp nhận phiên làm việc

- Đọc [AGENTS.md](../../../AGENTS.md), [hướng dẫn API](../../../apps/api/AGENTS.md), rồi phần bàn giao đầu [db.dbml](../../../apps/api/db.dbml) và các bảng liên quan trước khi đề xuất hoặc hỏi nghiệp vụ.
- Nhận diện các quyết định `Dxx`, vấn đề `Uxx`, phương án đã bỏ và trạng thái triển khai. Một `Uxx` có thể đã giải quyết hoặc chỉ còn một phần; không mặc định mọi mục trong danh sách này đều còn mở.
- Khi người dùng nói “tiếp”, tiếp tục điểm còn mở trong bàn giao hoặc vấn đề họ chỉ định. Nêu ngắn gọn đang tiếp tục phần nào, không yêu cầu kể lại các quyết định đã lưu.
- Xem `git status` trước khi sửa để nhận biết thay đổi có sẵn. Chỉ đối chiếu implementation, shared contracts, engine và migration khi cần xác minh hiện trạng hoặc đánh giá tác động của vấn đề đang bàn.

## Trao đổi từng vấn đề

- Mỗi lượt xử lý một vấn đề hoặc một phần chưa chốt của vấn đề lớn: bảng/trường liên quan → vấn đề và ví dụ cụ thể → phương án cùng ưu/nhược → đề xuất → một câu hỏi cần chốt.
- Đọc quyết định liên quan trước khi đưa phương án. Không hỏi lại điều đã chốt, khôi phục phương án đã bị bỏ hoặc mở rộng quy tắc sang nghiệp vụ khác chỉ vì có vẻ tương tự.
- Khi người dùng mô tả flow, phản ánh đúng flow đó. Phân biệt điều họ đã xác nhận với lựa chọn triển khai do mình đề xuất; không biến mọi cột mới hoặc biện pháp kỹ thuật thành quyết định nghiệp vụ đã duyệt.
- Câu hỏi giải thích hoặc xác nhận lời giải thích không tự là chốt cho một đề xuất khác trước đó. Gắn câu trả lời ngắn với đúng câu hỏi đang được trả lời; chỉ hỏi lại nếu sự mơ hồ ảnh hưởng thiết kế.
- Trong phạm vi trao đổi này, đợi chốt nghiệp vụ trước khi chuyển sang vấn đề khác. Nếu người dùng đã chỉ định kết quả rõ ràng thì ghi nhận và thực hiện, không xin xác nhận thêm.
- Nếu viện dẫn quy định pháp luật hoặc biểu giá, kiểm tra nguồn chính thức phù hợp thời điểm và trường hợp áp dụng. Ví dụ giả định và mong muốn tuân thủ không phải kết luận pháp lý đã xác minh.

## Ghi nhận ngay sau khi chốt

Việc đồng bộ DBML sau quyết định đã được xác nhận là một phần của trao đổi; thực hiện trước khi hỏi vấn đề kế tiếp, không đợi người dùng nhắc “note lại”.

- Cập nhật hoặc thêm `Dxx`, giữ ổn định mã đã có. Ghi rõ phạm vi và ngoại lệ; phương án bị thay thế phải chỉ tới quyết định mới, không để ghi chú cũ mâu thuẫn.
- Đồng bộ bảng/cột, quan hệ, index và `Note` liên quan trong thiết kế đích. Không chỉ thêm comment bàn giao trong khi cấu trúc vẫn thể hiện phương án đã bỏ. Chỉ giữ phần cũ nếu có lý do và trạng thái chuyển đổi được ghi rõ.
- Cập nhật `Uxx`: phần đã giải quyết, phần còn mở và liên kết tới quyết định tương ứng. Không đánh dấu toàn bộ vấn đề lớn đã xong khi mới chốt một phần.
- Cập nhật điểm bắt đầu phiên sau và trạng thái triển khai khi có thay đổi. Phân biệt **đã chốt nghiệp vụ**, **đã thể hiện trong DBML**, **đã triển khai code/migration**, **đã kiểm DB thực tế**.
- Ghi rủi ro, đề xuất kỹ thuật và câu hỏi chưa trả lời đúng trạng thái. Không thêm bảng hay công thức nghiệp vụ mới chỉ để giải quyết rủi ro chưa được thảo luận.

## Ranh giới thiết kế và triển khai

DBML là thiết kế đích, không chứng minh schema đang chạy. Code/migration cũ có thể khác quyết định mới; nêu khác biệt, không dùng code cũ để tự đổi lại quyết định đã chốt.

Trao đổi thiết kế chỉ sửa DBML và tài liệu được yêu cầu. Không tự sửa entity, API, shared, engine, tạo/chạy migration hay kết nối DB chỉ vì vừa chốt thiết kế. Khi người dùng yêu cầu triển khai, dùng [roomos-database](../roomos-database/SKILL.md) và các skill backend/billing phù hợp; quyết định đã chốt không cần xin chốt lại.

## Rà soát và bàn giao

- Đối chiếu các kết luận của cuộc trao đổi với cả phần bàn giao lẫn cấu trúc DBML. Tìm tên trường, lựa chọn và ghi chú cũ để phát hiện mâu thuẫn; không chỉ kiểm tra quyết định mới có xuất hiện.
- Với thay đổi tài liệu, kiểm tra định dạng bằng `git diff --check -- apps/api/db.dbml` và kiểm tra bảng/trường đích của FK bị tác động. Nếu có parser DBML sẵn trong repo thì dùng khi cần; không xem kiểm tra văn bản là đã kiểm PostgreSQL.
- Khi kết thúc hoặc được yêu cầu bàn giao, lưu điểm tiếp tục, các phần còn mở, thay đổi thực tế và kiểm tra đã/chưa chạy. Báo ngắn gọn file đã cập nhật; không đòi phiên sau dựa vào lịch sử chat chưa được lưu.
