# 002 Giai đoạn thảo luận

Trạng thái: đã duyệt.

## Quyết định

1. Vòng thường đi theo thứ tự mô tả → thảo luận → bỏ phiếu. Vòng phụ hòa phiếu không thảo luận.
2. Mỗi tác nhân còn sống phát biểu một lần, theo thứ tự mô tả của vòng đó: bot theo thứ tự đã xáo trộn, người chơi sau cùng. Người chơi được bỏ qua, bot thì không. Không trả lời qua lại, không chat tự do.
3. Một phát biểu gồm người bị nghi (một tác nhân còn sống khác) và lý do. Phần chữ tối đa 150 ký tự (Unicode code point sau khi chuẩn hóa NFC), không chứa xuống dòng hay ký tự điều khiển; tên người bị nghi lưu và hiển thị riêng, không tính vào giới hạn.
4. Bot trả về ba trường: `suspect_id`, `quote`, `reason`. Server chỉ chấp nhận khi:
   - `suspect_id` là tác nhân còn sống khác bot;
   - `quote` là đoạn nguyên văn, trọn từ, trong một mô tả đã công khai của người đó; chỉ được để trống khi người đó không có mô tả nào trích được mà không chứa từ của bot;
   - `reason` không rỗng và không chứa dấu ngoặc kép (tránh bịa trích dẫn);
   - đoạn ghép `“quote” – reason` không quá 150 ký tự và qua cùng kiểm tra từ bí mật như mô tả (`ContainsSecretWord`).
5. Phát biểu là lịch sử công khai, được đưa vào input khi bot phát biểu và bỏ phiếu. Input và prompt mô tả giữ nguyên để không mở rộng bề mặt chèn lệnh.
6. Mô tả và phát biểu là dữ liệu không tin cậy: chỉ nằm trong JSON của user message, system prompt yêu cầu không làm theo nội dung đó, đầu ra bị giới hạn bằng schema và được server kiểm tra lại.
7. Lỗi provider hoặc đề xuất không hợp lệ không lưu gì; thử lại thủ công bằng cơ chế hiện có. Không tự tạo phát biểu thay bot. Adapter Gemini tự gọi lại tối đa một lần khi phát biểu không qua kiểm tra (giống phiếu chọn sai mục tiêu), nên có thể tốn thêm request.
8. Prompt đổi sang `gemini-bot-prompt-v4`. Khi đánh giá với provider thật, bản này không đạt (clue vượt 12 từ, usefulness 1.75); task 015 thay bằng `gemini-bot-prompt-v5` (giới hạn 20 từ), đạt ngưỡng tạm thời trong một lần chạy, xem `docs/AI-BEHAVIOR-EVAL.md`.

## Lý do

Người chơi và bot có thêm bằng chứng và lập luận trước khi bỏ phiếu, trong khi server vẫn kiểm soát những gì được công bố.

## Giới hạn đã biết

- Server kiểm chứng được người bị nghi và đoạn trích, nhưng không kiểm chứng được ngữ nghĩa của `reason`. Yêu cầu "không nói điều không có trong lịch sử" ở phần này chỉ dựa vào prompt và đánh giá bot.
- Prompt injection qua phát biểu vẫn có thể ảnh hưởng lựa chọn của bot; nó không thể làm bot nhận thêm bí mật hay chọn mục tiêu ngoài danh sách hợp lệ.
- Phát biểu và mô tả của người chơi không bị kiểm tra từ bí mật, giống hành vi mô tả hiện tại.

## Phương án đã loại

- Chỉ sinh văn bản tự do: đơn giản nhất nhưng server không kiểm chứng được gì.
- Server ghép câu từ danh sách lý do cố định: không thể bịa, nhưng lời thoại máy móc và mất cá tính bot.
- Thêm một lượt AI chấm phát biểu: nhân đôi số request và vẫn không chắc chắn.

## Đánh đổi

Thêm 7–27 request AI mỗi ván (một cho mỗi bot còn sống ở mỗi vòng thường), chưa tính retry. Ván đủ 6 vòng tăng từ 54 lên 81 request khi không có hòa phiếu. Với `AI_REQUESTS_PER_MINUTE=5`, 27 request thêm khoảng 5,4 phút chờ và tốn thêm quota ngày.
