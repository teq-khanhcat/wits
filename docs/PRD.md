# Wits - Ai là gián điệp

## 1. Tổng quan

Wits là trò chơi suy luận xã hội một người chơi cùng bảy bot (tám tác nhân mỗi ván). Người chơi và các bot lần lượt mô tả từ bí mật được phát cho mình, sau đó bỏ phiếu để tìm gián điệp. Một người là gián điệp và nhận một từ gần nghĩa với từ của phe còn lại.

Tài liệu này mô tả phạm vi MVP và các hành vi đã được xác nhận. Những chi tiết chưa có quyết định sản phẩm được liệt kê riêng ở mục [Câu hỏi cần quyết định](#10-câu-hỏi-cần-quyết-định); không được tự suy diễn chúng thành luật bắt buộc khi triển khai.

## 2. Mục tiêu và ngoài phạm vi

### Mục tiêu MVP

- Bắt đầu một ván có một người chơi và bảy bot.
- Phân vai và từ bí mật; một người là gián điệp, người này nhận từ gần nghĩa với từ của phe còn lại.
- Cho phép người chơi và bot lần lượt mô tả từ của mình.
- Cho phép bỏ phiếu loại một người sau phần mô tả.
- Hiển thị kết quả ván và xác định phe thắng theo luật bên dưới.
- Giữ trạng thái ván có thẩm quyền ở server; chỉ gửi cho từng tác nhân thông tin mà họ được phép biết.
- Dùng Next.js/TypeScript cho giao diện, Go cho backend và PostgreSQL để lưu trạng thái có thẩm quyền.

### Ngoài phạm vi MVP

- Nhiều người thật trong cùng một ván hoặc chơi trực tuyến/realtime.
- Đăng nhập, tài khoản người dùng và quản lý danh tính lâu dài.
- Voice, chat tự do giữa người chơi và bot, hoặc các chế độ chơi khác.

## 3. Thuật ngữ

| Thuật ngữ | Ý nghĩa |
| --- | --- |
| Tác nhân | Người chơi hoặc một bot tham gia ván. |
| Phe thường | Những người không phải gián điệp. |
| Gián điệp | Tác nhân nhận từ gần nghĩa thay vì từ của phe thường. |
| Từ bí mật | Từ được gán riêng cho một tác nhân theo vai trò của họ. |
| Thông tin công khai | Trạng thái và diễn biến được phép chia sẻ chung, ví dụ danh sách người chơi còn trong ván và các mô tả đã gửi. |
| Góc nhìn | Tập thông tin server trả cho một tác nhân cụ thể; không bao gồm bí mật của tác nhân khác. |

## 4. Luật chơi đã xác nhận

1. Mỗi ván MVP có một người chơi thật và bảy bot.
2. Có một gián điệp; gián điệp nhận từ gần nghĩa với từ phe thường nhận.
3. Người chơi và bot lần lượt đưa ra mô tả.
4. Sau phần mô tả, các tác nhân bỏ phiếu.
5. Nếu số phiếu cao nhất bị hòa, không ai bị loại.
6. Phe thường thắng khi loại được gián điệp.
7. Gián điệp thắng khi số người còn trong ván còn hai.

Các chi tiết như thứ tự lượt, cách chọn người bỏ phiếu, xử lý phiếu không hợp lệ và cách chọn cặp từ chưa được xác định; xem mục 10.

## 5. Luồng ván

Luồng nghiệp vụ tổng quát:

1. **Khởi tạo:** tạo ván với người chơi và bảy bot.
2. **Phân phối thông tin:** server gán vai và từ bí mật cho từng tác nhân. Mỗi tác nhân chỉ được nhận từ và vai của chính mình cùng thông tin công khai.
3. **Mô tả:** các tác nhân lần lượt mô tả; mô tả đã được gửi trở thành thông tin công khai.
4. **Bỏ phiếu:** sau khi hoàn tất mô tả, các tác nhân bỏ phiếu.
5. **Giải quyết vòng:** nếu có một người nhận số phiếu cao nhất duy nhất thì người đó bị loại; nếu hòa ở số phiếu cao nhất thì không ai bị loại.
6. **Kiểm tra kết thúc:** phe thường thắng nếu người bị loại là gián điệp; nếu không, gián điệp thắng khi còn hai người. Nếu chưa đạt điều kiện kết thúc, bắt đầu vòng mô tả tiếp theo.
7. **Kết quả:** hiển thị trạng thái kết thúc và thông tin ván phù hợp với màn hình kết quả.

Server là nguồn sự thật cho trạng thái và kết quả. Client không tự quyết định loại người, vai trò, số phiếu hợp lệ hoặc bên thắng.

## 6. Trạng thái và quy tắc chuyển tiếp

Tên trạng thái dưới đây mô tả các giai đoạn nghiệp vụ, không bắt buộc là tên enum hay tên API:

| Giai đoạn | Hành vi được phép | Điều kiện chuyển tiếp |
| --- | --- | --- |
| Chờ bắt đầu | Tạo ván và phân phối bí mật ở server. | Ván bắt đầu khi đủ tám tác nhân và việc phân phối hoàn tất. |
| Mô tả | Tác nhân đến lượt gửi mô tả; server công bố mô tả hợp lệ. | Chuyển sang bỏ phiếu khi phần mô tả của vòng hoàn tất. |
| Bỏ phiếu | Tác nhân gửi lựa chọn bỏ phiếu; server xác thực và ghi nhận. | Chuyển sang giải quyết khi phần bỏ phiếu hoàn tất. |
| Giải quyết | Server tính kết quả hòa/loại người và kiểm tra điều kiện thắng. | Kết thúc ván hoặc chuyển về mô tả ở vòng kế tiếp. |
| Kết thúc | Trả kết quả ván; không nhận thêm hành động trong ván. | Không có chuyển tiếp trong MVP. |

Chi tiết về thời gian chờ, bỏ lượt, khôi phục phiên và điều kiện chính xác để một phần mô tả/bỏ phiếu được xem là hoàn tất còn cần quyết định trước khi triển khai.

## 7. Yêu cầu chức năng

- **FR-1 — Tạo ván:** hệ thống tạo một ván gồm người chơi hiện tại và đúng bảy bot.
- **FR-2 — Gán bí mật:** server gán một vai gián điệp và các từ tương ứng. Không đưa bí mật của tác nhân khác vào góc nhìn client.
- **FR-3 — Trả góc nhìn:** mỗi phản hồi dành cho client chỉ gồm từ/vai của chính người chơi đó, dữ liệu công khai và các hành động hiện có.
- **FR-4 — Mô tả:** server chỉ chấp nhận hành động phù hợp với giai đoạn ván; mô tả được chấp nhận trở thành dữ liệu công khai.
- **FR-5 — Bỏ phiếu:** server kiểm tra hành động bỏ phiếu theo trạng thái ván và tính kết quả; client không gửi kết quả đã tính.
- **FR-6 — Hòa phiếu:** nếu có nhiều người cùng đạt số phiếu cao nhất, không ai bị loại.
- **FR-7 — Điều kiện thắng:** kết thúc với phe thường thắng khi gián điệp bị loại; nếu gián điệp vẫn còn và chỉ còn hai người thì gián điệp thắng.
- **FR-8 — Bot:** bot chỉ được cung cấp từ bí mật của chính nó và thông tin công khai cần cho hành động hiện tại.
- **FR-9 — Lỗi hành động:** hành động sai giai đoạn, không hợp lệ hoặc lặp lại phải được từ chối rõ ràng; không được biến lỗi thành phản hồi thành công.

## 8. Dữ liệu và quyền riêng tư

### Dữ liệu riêng tư

- Vai trò và từ bí mật của từng tác nhân.
- Thông tin điều khiển nội bộ cần để thực thi bot hoặc phân xử ván.

### Dữ liệu công khai

- Danh sách tác nhân và trạng thái còn trong ván.
- Mô tả đã gửi và diễn biến đã công bố.
- Giai đoạn hiện tại và trạng thái/kết quả mà luật cho phép công khai.

### Bất biến bảo mật

- Server giữ trạng thái gốc; client chỉ nhận góc nhìn đã lọc cho người chơi.
- Không gửi từ hoặc vai trò của bot cho client trước thời điểm sản phẩm quyết định công bố kết quả.
- Khi gọi AI, server chỉ gửi cho mỗi bot bí mật của chính bot đó cùng thông tin công khai; không gửi bí mật của người chơi hoặc bot khác.
- API key và cấu hình nhà cung cấp AI chỉ tồn tại phía server; không đặt trong mã client, phản hồi API, log chứa dữ liệu nhạy cảm hoặc biến môi trường có tiền tố công khai.
- Nội dung lỗi và log không được vô tình chứa bí mật của ván.

### Lựa chọn triển khai MVP

- Frontend dùng Next.js/TypeScript và giao tiếp với backend qua JSON HTTP API.
- Backend dùng Go `net/http`; luật game thuần và kiểm thử luật nằm trong backend.
- PostgreSQL lưu trạng thái ván có thẩm quyền; dùng `pgx` để truy cập và `goose` để quản lý migrations.

## 9. Tiêu chí nghiệm thu MVP

- Có thể bắt đầu một ván gồm đúng một người chơi và bảy bot (tám tác nhân).
- Người chơi nhận được thông tin riêng của mình; phản hồi cho client không chứa từ/vai riêng của bot.
- Bot được gọi qua cùng một interface AI; kiểm thử có thể thay thế implementation bằng mock mà không gọi nhà cung cấp bên ngoài.
- Không thể gửi hành động hợp lệ sai giai đoạn để làm thay đổi trạng thái ván.
- Mô tả được công bố đúng sau khi server chấp nhận.
- Bỏ phiếu cao nhất duy nhất loại đúng một người; hòa ở mức cao nhất không loại ai.
- Hai điều kiện thắng được đánh giá ở server theo luật đã xác nhận.
- Các luật thuần của game có unit test bao gồm trường hợp loại gián điệp, gián điệp còn hai người và hòa phiếu.
- Kiểm tra frontend (lint, typecheck, test, build) và backend (`gofmt`, `go vet`, `go test`) chạy đạt trước khi hoàn tất thay đổi triển khai phù hợp.

## 10. Câu hỏi cần quyết định

Các mục sau chưa được xác định trong tài liệu sản phẩm hiện có. Cần chốt trước khi hiện thực hóa hành vi tương ứng:

1. Từ và cặp từ gần nghĩa lấy từ bộ dữ liệu nào, được biên tập/kiểm duyệt ra sao, và xử lý khi không có cặp phù hợp thế nào?
2. Ai đi trước và thứ tự mô tả có cố định hay thay đổi theo vòng?
3. Người chơi có bỏ phiếu cho chính mình không? Bot và người chơi đều có bỏ phiếu không? Cách xử lý phiếu thiếu, trùng hoặc không hợp lệ là gì?
4. Có giới hạn số vòng hoặc điều kiện hòa/kết thúc bổ sung nào không? Nếu ván có hòa phiếu liên tục thì tiếp tục vô hạn hay áp dụng giới hạn?
5. Khi còn hai người, điều kiện gián điệp thắng được đánh giá trước hay sau khi xử lý việc loại gián điệp ở cùng vòng?
6. Vai và từ được công bố khi nào: chỉ trên màn hình kết quả, hay có thông tin nào được ẩn lâu hơn?
7. Bot được phép biết những mô tả/phiếu nào, và hành vi/tính cách của bot có yêu cầu sản phẩm cụ thể không?
8. Hành vi khi tải lại trang, mất kết nối hoặc AI provider lỗi là gì: tiếp tục, thử lại, cho bot bỏ lượt, hay kết thúc ván?
9. PostgreSQL được chọn để lưu trạng thái ván. Chính sách hết hạn ván bị bỏ dở và khôi phục phiên sau khi đóng trang/mất kết nối là gì?
