# Wits - Ai là gián điệp

## 1. Tổng quan

Wits là trò chơi suy luận xã hội một người chơi cùng bảy bot (tám tác nhân mỗi ván), gồm bốn dân và bốn gián điệp. Các bot còn sống lần lượt mô tả từ bí mật được phát cho mình theo thứ tự ngẫu nhiên, sau đó người chơi mô tả, mỗi tác nhân phát biểu một lần về người mình nghi (ở vòng thường) rồi các tác nhân bỏ phiếu để tìm gián điệp. Gián điệp nhận một từ khác nghĩa nhưng có liên hệ về chủ đề/ngữ cảnh với từ của phe dân.

Tài liệu này mô tả phạm vi MVP và các hành vi đã được xác nhận. Mục 10 ghi rõ những nội dung được hoãn ngoài MVP; không được tự suy diễn chúng thành yêu cầu MVP.

## 2. Mục tiêu và ngoài phạm vi

### Mục tiêu MVP

- Bắt đầu một ván có một người chơi và bảy bot.
- Phân vai và từ bí mật cho bốn dân và bốn gián điệp; gián điệp nhận một từ khác nghĩa nhưng có liên hệ về chủ đề/ngữ cảnh với từ phe dân nhận.
- Cho phép người chơi và bot lần lượt mô tả từ của mình.
- Cho phép mỗi tác nhân phát biểu một lần giữa phần mô tả và bỏ phiếu ở vòng thường.
- Cho phép bỏ phiếu loại một người sau phần thảo luận.
- Hiển thị kết quả ván và xác định phe thắng theo luật bên dưới.
- Giữ trạng thái ván có thẩm quyền ở server; chỉ gửi cho từng tác nhân thông tin mà họ được phép biết.
- Dùng Next.js/TypeScript cho giao diện, Go cho backend và PostgreSQL để lưu trạng thái có thẩm quyền.

### Ngoài phạm vi MVP

- Nhiều người thật trong cùng một ván hoặc chơi trực tuyến/realtime.
- Đăng nhập, tài khoản người dùng và quản lý danh tính lâu dài.
- Voice, chat tự do giữa người chơi và bot, hoặc các chế độ chơi khác. Lượt phát biểu một lần ở luật 12 không phải chat tự do.

## 3. Thuật ngữ

| Thuật ngữ | Ý nghĩa |
| --- | --- |
| Tác nhân | Người chơi hoặc một bot tham gia ván. |
| Phe thường | Những người không phải gián điệp. |
| Gián điệp | Tác nhân nhận một từ khác nghĩa nhưng có liên hệ về chủ đề/ngữ cảnh thay vì từ của phe thường. |
| Từ bí mật | Từ được gán riêng cho một tác nhân theo vai trò của họ. |
| Thông tin công khai | Trạng thái và diễn biến được phép chia sẻ chung, ví dụ danh sách người chơi còn trong ván, các mô tả và phát biểu đã gửi. |
| Phát biểu | Lời nói một lần trong giai đoạn thảo luận, gồm người bị nghi và lý do. |
| Góc nhìn | Tập thông tin server trả cho một tác nhân cụ thể; không bao gồm bí mật của tác nhân khác. |

## 4. Luật chơi đã xác nhận

1. Mỗi ván MVP có một người chơi thật và bảy bot.
2. Mỗi ván có bốn dân và bốn gián điệp. Gián điệp nhận một từ khác nghĩa nhưng có liên hệ về chủ đề/ngữ cảnh với từ phe dân nhận.
3. Mỗi vòng, các bot còn sống mô tả từ của mình theo thứ tự được xáo trộn ngẫu nhiên trước; người chơi mô tả sau khi tất cả bot đã mô tả. Bot đã bị loại không tham gia.
4. Sau khi hoàn tất mô tả và thảo luận (luật 12), mỗi tác nhân còn sống bỏ một phiếu cho một tác nhân còn sống khác. Không được tự bỏ phiếu; phiếu thiếu hoặc không hợp lệ bị từ chối rõ ràng và không hoàn tất phần bỏ phiếu.
5. Nếu phiếu cao nhất bị hòa, hệ thống hiển thị thông báo giữa màn hình, nêu tên nhóm hòa và chờ người chơi xác nhận trước khi bắt đầu vòng phụ. Các tác nhân hòa mô tả thêm một lần; những tác nhân còn sống khác bỏ phiếu lại chỉ giữa nhóm đang hòa. Nếu lần bỏ phiếu lại vẫn hòa, hệ thống lại thông báo nhóm hòa mới và chờ xác nhận; các tác nhân hòa mới nhất mô tả lần thứ ba rồi những tác nhân còn sống khác bỏ phiếu thêm lần nữa, cũng chỉ giữa nhóm đang hòa. Nếu kết quả cuối vẫn hòa, server chọn ngẫu nhiên một trong những người hòa cao nhất để loại. Nếu không có người đủ điều kiện bỏ phiếu ở vòng phá hòa, server cũng chọn ngẫu nhiên trong nhóm hòa để ván không bị kẹt.
6. Mỗi lần giải quyết vòng chỉ loại đúng một tác nhân.
7. Khi các phiếu đã nhận đủ để chắc chắn người chơi chính là người duy nhất có số phiếu cao nhất (tính cả số phiếu tối đa mà những người chưa trả phiếu còn có thể bỏ), server kết thúc ván ngay, không chờ các bot còn lại, hủy request AI đang chạy và không xác định phe thắng. Các phiếu chưa được xử lý tại thời điểm kết thúc không được tính vào kết quả này. Nếu chưa thể chắc chắn người chơi chính bị loại, tiếp tục đợi đủ phiếu hợp lệ để phân xử bình thường. Khi loại một tác nhân khác, phe dân thắng nếu không còn gián điệp; phe gián điệp thắng khi không còn dân hoặc chỉ còn hai tác nhân và ít nhất một người là gián điệp.
8. Khi kết thúc bình thường, màn hình kết quả công bố vai trò và từ bí mật của tất cả tác nhân. Riêng khi người chơi chính bị loại, client chỉ nhận thông báo bị loại, không nhận vai trò/từ bí mật của bất kỳ ai; client tự động bắt đầu ván mới bằng tên hiện tại. Trước khi ván kết thúc, client không nhận vai trò của bất kỳ tác nhân nào hoặc từ bí mật của bot; người chơi chỉ nhận từ bí mật của chính mình.
9. Bot chỉ nhận từ bí mật của chính mình và thông tin công khai, không nhận vai trò được server gán cho mình; bot có thể dùng lịch sử mô tả, phát biểu và phiếu đã công khai. Lời thoại nên tự nhiên, có khác biệt về phong cách; quyết định của mỗi bot phải phù hợp với hình tượng và hướng suy nghĩ nhất quán trong suốt ván, không cần các bot cùng bỏ phiếu một người để phá hòa. Bot phải đánh giá người chơi như mọi ứng viên khác theo cùng bằng chứng công khai, không được bảo vệ hoặc nhắm mục tiêu người chơi chỉ vì danh tính của họ.
10. Nếu AI provider lỗi, server báo lỗi và cho phép người dùng thử lại thủ công. Hành động lỗi không làm thay đổi trạng thái thành công giả, không tự bỏ lượt và tự nó không kết thúc ván; ngoại lệ duy nhất là các phiếu hợp lệ đã nhận đủ để chắc chắn người chơi chính bị loại theo luật 7.
    Khi Gemini trả 429, thông báo phân biệt giới hạn request với vượt quota nếu provider cung cấp thông tin có cấu trúc, nêu thời gian cần chờ nếu có và hướng dẫn kiểm tra quota/billing khi lỗi kéo dài; không khuyến khích thử lại ngay liên tục. Không công khai nội dung lỗi thô hay dữ liệu riêng tư của provider.
    Khi dùng free tier, server giãn request/retry theo RPM cấu hình và dùng khoảng nghỉ chung giữa các bot khi gặp 429; không chuyển model/provider hay dùng bot giả để che lỗi. Bot chạy nền để thời gian chờ quota không làm treo request giao diện; client tự cập nhật tiến độ và chỉ cho thử lại khi tiến trình đã dừng. Giãn request có thể làm mỗi vòng mất vài phút và không bảo đảm khắc phục quota ngày hoặc quota bằng 0.
11. MVP không giới hạn thời gian lượt và không tự bỏ lượt vì hết giờ.
12. Ở vòng thường, sau phần mô tả và trước khi bỏ phiếu, mỗi tác nhân còn sống phát biểu đúng một lần: nghi ai và vì sao. Thứ tự giống thứ tự mô tả của vòng, người chơi sau cùng và được bỏ qua; bot không bỏ qua. Người bị nghi là một tác nhân còn sống khác. Phần lý do tối đa 150 ký tự, không tính tên người bị nghi. Không trả lời qua lại và không có thảo luận ở vòng phụ hòa phiếu.
    Phát biểu là lịch sử công khai mà bot dùng khi phát biểu và bỏ phiếu, được coi là dữ liệu không tin cậy, không bao giờ là chỉ dẫn. Bot chịu cùng kiểm tra từ bí mật như mô tả và không được nêu điều không có trong lịch sử công khai: đoạn trích phải lấy nguyên văn từ mô tả của người bị nghi, do server kiểm tra; phần lý do tự do chỉ được ràng buộc bằng chỉ dẫn cho bot vì server không kiểm chứng được ngữ nghĩa. Lỗi AI áp dụng luật 10, giữ các phát biểu đã lưu.

## 5. Luồng ván

Luồng nghiệp vụ tổng quát:

1. **Khởi tạo:** tạo ván với người chơi và bảy bot; cấp một định danh phiên ẩn danh do server tạo qua cookie `HttpOnly`.
2. **Chọn cặp từ:** chọn ngẫu nhiên một cặp từ từ danh sách tĩnh đã được biên tập trong `backend/internal/game/word-pairs.json`, rồi chọn ngẫu nhiên từ dành cho gián điệp. Tránh chọn lại cặp đã dùng trong phiên khi còn cặp chưa dùng; khi dùng hết danh sách, có thể bắt đầu lại từ đầu danh sách.
3. **Phân phối thông tin:** server gán đúng bốn vai dân và bốn vai gián điệp cùng từ bí mật cho từng tác nhân, nhưng không tiết lộ vai trò đã gán trong quá trình chơi. Người chơi và mỗi bot chỉ nhận từ bí mật của chính mình cùng thông tin công khai; vai trò chỉ được công bố trong kết quả của ván kết thúc bình thường.
4. **Mô tả:** mỗi vòng thường, server xáo trộn thứ tự các bot còn sống và để người chơi mô tả sau cùng; mô tả được chấp nhận trở thành thông tin công khai. Thứ tự mô tả phá hòa giữ theo luật ở mục 4.
5. **Thảo luận:** chỉ ở vòng thường, mỗi tác nhân còn sống phát biểu một lần theo luật 12; server công bố từng phát biểu hợp lệ. Vòng phụ hòa phiếu bỏ qua bước này.
6. **Bỏ phiếu:** sau khi hoàn tất mô tả và thảo luận, mỗi tác nhân còn sống bỏ một phiếu hợp lệ theo luật ở mục 4. Server xử lý phản hồi vote của bot khi từng phản hồi đến.
7. **Giải quyết vòng:** nếu phiếu đã nhận bảo đảm người chơi chính là người duy nhất có số phiếu cao nhất, kết thúc ngay và hủy các request bot còn chờ. Nếu chưa bảo đảm, chờ đủ phiếu rồi loại người duy nhất có số phiếu cao nhất; nếu hòa, thực hiện các lượt mô tả/bỏ phiếu phá hòa ở mục 4 và chọn ngẫu nhiên để kết thúc nếu vẫn hòa sau lần mô tả thứ ba.
8. **Kiểm tra kết thúc:** nếu người chơi chính bị loại, không gán phe thắng. Nếu loại tác nhân khác, phe dân thắng khi không còn gián điệp; phe gián điệp thắng nếu không còn dân hoặc chỉ còn hai tác nhân và có ít nhất một gián điệp. Nếu chưa đạt điều kiện kết thúc, bắt đầu vòng mô tả tiếp theo.
9. **Kết quả:** nếu ván kết thúc bình thường, công bố vai và từ bí mật của tất cả tác nhân. Nếu người chơi chính bị loại, chỉ thông báo bị loại và tự động bắt đầu ván mới bằng tên hiện tại.

Server là nguồn sự thật cho trạng thái và kết quả. Client không tự quyết định loại người, vai trò, số phiếu hợp lệ hoặc bên thắng.

Danh sách cặp từ là dữ liệu tĩnh gồm 200 cặp tiếng Việt theo chủ đề, hiện có 141 danh từ và 59 động từ/cụm động từ. Mỗi cặp có `id`, chủ đề, `partOfSpeech`, từ A và từ B; hai từ cùng loại từ và cùng nhóm liên tưởng nhưng chỉ hai khái niệm khác nhau, không phải từ đồng nghĩa hay biến thể chỉ khác âm thanh. Cặp từ được xây dựng từ các khái niệm tiếng Anh rồi dịch tự nhiên sang tiếng Việt; từ phải phổ biến, không nhạy cảm và đủ phân biệt để tạo suy luận. Bản nháp phải được chủ sản phẩm duyệt trước khi đưa vào commit. Dữ liệu phải được kiểm tra tự động: không rỗng, ID không trùng, hai từ trong cặp khác nhau và không có cặp trùng. Test/build phải thất bại nếu dữ liệu sai; lúc chạy, dữ liệu sai hoặc không thể chọn cặp phải tạo lỗi rõ ràng và không tạo ván. Việc lấy cặp từ nằm sau một interface để có thể bổ sung nguồn khác trong tương lai; MVP không sinh cặp từ bằng AI khi chạy.

Định danh phiên là ẩn danh, do server cấp và lưu trong cookie `HttpOnly`; không cần đăng nhập. Trạng thái được giữ ở server để tải lại trang hoặc mất kết nối trong cùng phiên có thể tiếp tục ván. MVP không đảm bảo khôi phục sau khi phiên kết thúc hoặc server khởi động lại. Không có giới hạn thời gian tự động cho lượt.

## 6. Trạng thái và quy tắc chuyển tiếp

Tên trạng thái dưới đây mô tả các giai đoạn nghiệp vụ, không bắt buộc là tên enum hay tên API:

| Giai đoạn | Hành vi được phép | Điều kiện chuyển tiếp |
| --- | --- | --- |
| Chờ bắt đầu | Tạo ván, kiểm tra dữ liệu cặp từ và phân phối bí mật ở server. | Ván bắt đầu khi đủ tám tác nhân và việc phân phối hoàn tất; lỗi dữ liệu được báo và không tạo ván. |
| Mô tả | Tác nhân đến lượt gửi mô tả; server công bố mô tả hợp lệ. Khi hòa phiếu, chỉ các tác nhân hòa cao nhất mô tả lại. | Vòng thường chuyển sang thảo luận, vòng phụ chuyển sang bỏ phiếu, khi phần mô tả hoàn tất. |
| Thảo luận | Tác nhân đến lượt gửi một phát biểu; người chơi có thể bỏ qua. | Chuyển sang bỏ phiếu sau khi người chơi phát biểu hoặc bỏ qua. |
| Bỏ phiếu | Tác nhân đủ điều kiện gửi một lựa chọn hợp lệ; server xác thực và ghi nhận. Bot có thể trả phiếu đồng thời. | Chuyển sang kết thúc ngay khi phiếu đã nhận bảo đảm người chơi chính là người duy nhất có số phiếu cao nhất; nếu không, chuyển sang giải quyết khi mọi phiếu cần thiết đã hợp lệ. |
| Chờ xác nhận vòng phụ | Hiển thị nhóm hòa và chờ người chơi xác nhận; chưa chạy lượt mô tả hoặc bỏ phiếu phụ. | Khi người chơi xác nhận, bắt đầu mô tả lại của nhóm hòa. |
| Giải quyết | Server tính kết quả, xử lý tối đa ba lượt bỏ phiếu theo mục 4 (chọn ngẫu nhiên nếu lượt cuối vẫn hòa), loại đúng một người và kiểm tra điều kiện kết thúc. | Kết thúc ván hoặc chuyển về mô tả ở vòng kế tiếp. |
| Kết thúc | Trả kết quả ván; không nhận thêm hành động trong ván. Nếu người chơi chính bị loại, client chỉ nhận thông báo và tự động tạo ván mới. | Kết thúc bình thường thì giữ màn hình kết quả; người chơi bị loại thì chuyển sang ván mới. |

Không có timeout tự động. Nếu một hành động bot lỗi, ván giữ nguyên ở trạng thái chờ hành động đó cho đến khi người dùng thử lại thành công.

## 7. Yêu cầu chức năng

- **FR-1 — Tạo ván:** hệ thống tạo một ván gồm người chơi hiện tại và đúng bảy bot.
- **FR-2 — Gán bí mật:** server chọn cặp từ và từ của gián điệp từ danh sách tĩnh đã kiểm tra, rồi gán đúng bốn vai dân và bốn vai gián điệp. Không đưa bí mật của tác nhân khác vào góc nhìn client.
- **FR-3 — Trả góc nhìn:** mỗi phản hồi dành cho client chỉ gồm từ bí mật của người chơi hiện tại, dữ liệu công khai và các hành động hiện có; không phản hồi nào tiết lộ vai trò của bất kỳ tác nhân nào trước khi ván kết thúc.
- **FR-4 — Mô tả:** server chỉ chấp nhận hành động phù hợp với giai đoạn ván; mô tả được chấp nhận trở thành dữ liệu công khai.
- **FR-13 — Thảo luận:** server chỉ nhận phát biểu hoặc bỏ qua đúng giai đoạn và đúng lượt theo luật 12; phát biểu của bot không đạt kiểm tra thì không được lưu hay công bố và có thể thử lại thủ công.
- **FR-5 — Bỏ phiếu:** server kiểm tra hành động bỏ phiếu theo trạng thái ván và tính kết quả; client không gửi kết quả đã tính.
- **FR-6 — Hòa phiếu:** xử lý tối đa ba lượt bỏ phiếu theo mục 4; ở lượt phụ chỉ người hòa mới nhất được làm mục tiêu bỏ phiếu. Sau lần mô tả thứ ba, nếu vẫn hòa thì server chọn ngẫu nhiên một người trong nhóm hòa cao nhất để loại.
- **FR-7 — Điều kiện kết thúc:** nếu phiếu đã nhận bảo đảm người chơi chính là người duy nhất có số phiếu cao nhất, kết thúc ngay, hủy request bot còn chờ và không xác định phe thắng; nếu chưa bảo đảm, đợi đủ phiếu. Khi loại tác nhân khác, phe dân thắng nếu không còn gián điệp, còn phe gián điệp thắng nếu không còn dân hoặc chỉ còn hai tác nhân và ít nhất một gián điệp.
- **FR-8 — Bot:** bot chỉ được cung cấp từ bí mật của chính nó và lịch sử công khai cần cho hành động hiện tại, không được cung cấp vai trò được server gán. Phong cách và chiến lược suy nghĩ của mỗi bot nhất quán trong ván; các bot không cần phối hợp phiếu để phá hòa.
- **FR-9 — Lỗi hành động:** hành động sai giai đoạn, không hợp lệ hoặc lặp lại phải được từ chối rõ ràng; không được biến lỗi thành phản hồi thành công.
- **FR-10 — Lỗi AI:** báo lỗi rõ ràng và cho phép thử lại thủ công; lỗi AI tự nó không cập nhật trạng thái thành công, tự bỏ lượt hoặc kết thúc ván. Nếu các phiếu hợp lệ đã nhận vẫn bảo đảm người chơi chính bị loại, áp dụng FR-7.
- **FR-11 — Phiên và khôi phục:** dùng phiên ẩn danh do server cấp qua cookie `HttpOnly`; tải lại/mất kết nối trong phiên hiện tại có thể tiếp tục ván từ trạng thái server.
- **FR-12 — Cặp từ:** dữ liệu danh sách không hợp lệ làm test/build thất bại; runtime báo lỗi và không tạo ván.

## 8. Dữ liệu và quyền riêng tư

### Dữ liệu riêng tư

- Vai trò và từ bí mật của từng tác nhân.
- Thông tin điều khiển nội bộ cần để thực thi bot hoặc phân xử ván.
- Định danh phiên ẩn danh và trạng thái gốc của ván.

### Dữ liệu công khai

- Danh sách tác nhân và trạng thái còn trong ván.
- Mô tả và phát biểu đã gửi, lịch sử phiếu đã công bố và diễn biến đã công bố.
- Giai đoạn hiện tại và trạng thái/kết quả mà luật cho phép công khai.

### Bất biến bảo mật

- Server giữ trạng thái gốc; client chỉ nhận góc nhìn đã lọc cho người chơi.
- Không gửi vai trò của bất kỳ tác nhân nào hoặc từ bí mật của bot cho client trước khi ván kết thúc; người chơi chỉ nhận từ bí mật của chính mình.
- Khi gọi AI, server chỉ gửi cho mỗi bot từ bí mật của chính bot đó cùng thông tin công khai; không gửi vai trò được gán hoặc bí mật của tác nhân khác.
- API key và cấu hình nhà cung cấp AI chỉ tồn tại phía server; không đặt trong mã client, phản hồi API, log chứa dữ liệu nhạy cảm hoặc biến môi trường có tiền tố công khai.
- Nội dung lỗi và log không được vô tình chứa bí mật của ván.

### Lựa chọn triển khai MVP

- Frontend dùng Next.js/TypeScript và giao tiếp với backend qua JSON HTTP API.
- Backend dùng Go `net/http`; luật game thuần và kiểm thử luật nằm trong backend.
- PostgreSQL lưu trạng thái ván có thẩm quyền; dùng `pgx` để truy cập và `goose` để quản lý migrations.

## 9. Tiêu chí nghiệm thu MVP

- Có thể bắt đầu một ván gồm đúng một người chơi và bảy bot (tám tác nhân), được chia thành bốn dân và bốn gián điệp.
- Người chơi nhận được từ bí mật của mình nhưng không nhận vai trò của bất kỳ tác nhân nào trước khi ván kết thúc; phản hồi client cũng không chứa từ bí mật của bot.
- Không thể tạo ván với danh sách cặp từ lỗi; danh sách hợp lệ có kiểm tra dữ liệu và không chọn lại cặp đã dùng trong phiên khi vẫn còn cặp chưa dùng.
- Bot được gọi qua cùng một interface AI; kiểm thử có thể thay thế implementation bằng mock mà không gọi nhà cung cấp bên ngoài.
- Không thể gửi hành động hợp lệ sai giai đoạn để làm thay đổi trạng thái ván.
- Mô tả được công bố đúng sau khi server chấp nhận.
- Vòng thường có thảo luận giữa mô tả và bỏ phiếu, người chơi phát biểu sau cùng hoặc bỏ qua; vòng phụ không có. Phát biểu quá 150 ký tự, trích dẫn không có trong lịch sử hoặc chứa từ bí mật của bot không được công bố; lỗi AI không đổi trạng thái và thử lại được.
- Bỏ phiếu cao nhất duy nhất loại đúng một người; hòa được phá theo số lượt mô tả/bỏ phiếu đã chốt và luôn loại đúng một người.
- Điều kiện thắng của phe dân (không còn gián điệp) và phe gián điệp (không còn dân hoặc còn hai tác nhân có gián điệp) được đánh giá ở server.
- Nếu phiếu đã nhận bảo đảm người chơi chính bị loại, server kết thúc mà không đợi bot còn lại, không gán phe thắng và không tiết lộ vai/từ; UI thông báo ngắn rồi tự động bắt đầu ván mới.
- Khi kết thúc bình thường, màn hình kết quả công bố vai và từ bí mật của tất cả tác nhân; trong ván chơi, client không nhận vai trò của bất kỳ tác nhân nào hoặc từ bí mật của bot.
- Reload hoặc mất kết nối trong cùng phiên khôi phục trạng thái server; AI lỗi được báo và có thể thử lại mà không làm tiến trạng thái.
- Các luật thuần của game có unit test bao gồm loại hết gián điệp, loại hết dân, còn hai tác nhân có gián điệp và hòa phiếu.
- Kiểm tra frontend (lint, typecheck, test, build) và backend (`gofmt`, `go vet`, `go test`) chạy đạt trước khi hoàn tất thay đổi triển khai phù hợp.

## 10. Nội dung hoãn ngoài MVP

Các mục sau không phải yêu cầu của MVP; không được hiểu chúng là luật đã chốt cho phiên bản hiện tại:

- Nhiều người thật trong cùng ván, chơi trực tuyến/realtime, tài khoản và danh tính lâu dài.
- Voice, chat tự do giữa người chơi và bot, hoặc chế độ chơi khác.
- Sinh cặp từ bằng AI khi chạy hoặc lấy cặp từ từ dịch vụ bên ngoài. MVP dùng dữ liệu tĩnh trong repo; danh sách khoảng 200 cặp cần được soạn và chủ sản phẩm duyệt trước khi commit.
- Khôi phục ván sau khi phiên kết thúc hoặc server khởi động lại; MVP dùng PostgreSQL và chỉ yêu cầu tiếp tục ván trong cùng phiên ẩn danh.
- Giới hạn thời gian lượt, tự bỏ lượt hoặc tự kết thúc ván vì hết giờ.
- Nhà cung cấp/model AI cụ thể và chi tiết triển khai prompt, cá tính; MVP chỉ yêu cầu lời thoại tự nhiên và hành vi nhất quán như mục 4.

Không còn câu hỏi sản phẩm nào trong danh sách ban đầu cần quyết định trước khi bắt đầu triển khai MVP. Các lựa chọn triển khai kỹ thuật vẫn phải tuân theo những quyết định sản phẩm đã ghi trong tài liệu này.
