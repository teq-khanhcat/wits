# Kiến trúc đề xuất

## 1. Mục đích và nguyên tắc

Tài liệu này chuyển các yêu cầu trong [PRD](./PRD.md) thành ranh giới kỹ thuật để triển khai MVP. Đây là cấu trúc định hướng; chỉ tạo thư mục hoặc module khi có tính năng tương ứng, không dựng trước các tầng rỗng.

Các nguyên tắc bắt buộc:

1. **Server là nguồn sự thật:** trạng thái ván, bí mật, xác thực hành động, phân xử và xác định thắng thua chỉ được quyết định ở server.
2. **Góc nhìn theo tác nhân:** client chỉ nhận thông tin của người chơi hiện tại và dữ liệu công khai. Mỗi bot chỉ nhận từ của chính nó cùng thông tin công khai.
3. **Luật game thuần:** quy tắc trong `src/game` là hàm thuần, không truy cập mạng, thời gian, môi trường, framework hay trạng thái toàn cục; có unit test.
4. **AI thay thế được:** mã game gọi AI qua interface chung trong `src/ai`; bản giả phục vụ kiểm thử không cần nhà cung cấp bên ngoài.
5. **Bí mật phía server:** API key và lời gọi provider chỉ thuộc mã server.
6. **Ranh giới rõ:** UI trình bày và gửi ý định; lớp server điều phối; module game tính luật; module AI tạo hành động cho bot.

## 2. Phân lớp

### Giao diện Next.js

- Trang và component hiển thị trạng thái hiện tại, mô tả, hành động bỏ phiếu và kết quả.
- Client gửi ý định của người chơi, không gửi trạng thái mới, kết quả bỏ phiếu đã tính hoặc thông tin vai/từ của tác nhân khác.
- Dữ liệu truyền sang component client phải là góc nhìn đã được server lọc. Không truyền đối tượng trạng thái nội bộ rồi trông chờ component ẩn các trường nhạy cảm.

### Điểm vào server

- Server action hoặc Route Handler xác thực đầu vào, xác định tác nhân hiện tại, nạp ván, kiểm tra quyền và gọi use case tương ứng.
- Không để route/component tự cài đặt luật lượt chơi, hòa phiếu hoặc điều kiện thắng.
- Trả lỗi rõ ràng cho đầu vào sai, hành động sai giai đoạn và lỗi phụ thuộc ngoài; không đổi lỗi thành phản hồi thành công.
- Không cache phản hồi riêng tư của ván theo cách có thể làm lộ góc nhìn giữa người dùng hoặc giữa các ván.

### Điều phối ván

- Lớp server điều phối đọc trạng thái gốc, gọi hàm game để kiểm tra/chuyển trạng thái, gọi bot khi cần và lưu kết quả.
- Việc lưu trữ chưa được chốt. Chọn session store/database ở task riêng sau khi quyết định yêu cầu tồn tại của ván; không để quyết định đó ảnh hưởng tới luật thuần.
- Tạo projection riêng cho client và cho mỗi bot. Projection là biên bảo mật, không phải chỉ là kiểu tiện lợi cho UI.

### Luật game: `src/game`

- Chứa kiểu miền, chuyển trạng thái, xử lý phiếu và tính kết quả.
- Mọi hàm nhận đủ dữ liệu cần thiết qua tham số và trả kết quả mới; không sửa object đầu vào.
- Không sinh số ngẫu nhiên trực tiếp trong hàm thuần. Nếu luật cần lựa chọn ngẫu nhiên, nhận nguồn lựa chọn như đầu vào để caller server cung cấp và test có thể kiểm soát.
- Không import Next.js, SDK AI, database, `process.env` hoặc module server.
- Chỉ thêm luật đã được PRD quyết định. Những câu hỏi mở không được giải quyết ngầm trong code.

### Tích hợp AI: `src/ai`

- Định nghĩa interface ở một nơi và dùng interface đó cho mọi provider/bản giả.
- Input của bot là bí mật của chính bot, vai của chính bot nếu cần, cùng thông tin công khai cần thiết cho hành động hiện tại. Không truyền toàn bộ trạng thái ván.
- Output của AI là một đề xuất (ví dụ mô tả hoặc lựa chọn hành động); server xác thực trước khi chấp nhận vào trạng thái game.
- Mock/fake trả về kết quả có thể kiểm soát để unit/integration test chạy độc lập, không gọi mạng và không cần API key.
- Provider thật chỉ được gọi từ server. Timeout, retry, giới hạn và hành vi fallback phải được quyết định trước khi triển khai; không âm thầm tạo output giả khi provider lỗi.

## 3. Cấu trúc thư mục định hướng

```text
app/
  ...                         # Trang và điểm vào server của Next.js
src/
  game/
    ...                       # Kiểu miền và hàm luật thuần
    __tests__/
  ai/
    ...                       # Interface, mock và adapter server-side
  server/
    games/                    # Use case/điều phối ván
    projections/              # Góc nhìn client và góc nhìn bot
    ...                       # Lưu trữ và xác thực đầu vào khi cần
```

Đây là ranh giới logic, không phải yêu cầu tạo ngay mọi thư mục. Có thể điều chỉnh tên file theo scaffold Next.js thực tế, nhưng không gộp luật game thuần vào component hoặc route handler.

## 4. Mô hình dữ liệu và projection

Nên biểu diễn tách biệt dữ liệu gốc và dữ liệu được phép công khai:

- **Trạng thái gốc của ván (server-only):** mã ván, giai đoạn/vòng, tác nhân, vai và từ riêng từng tác nhân, mô tả, phiếu, người bị loại và kết quả.
- **Góc nhìn người chơi:** thông tin công khai, vai/từ của người chơi hiện tại và hành động hiện có.
- **Góc nhìn bot:** thông tin công khai, vai/từ của bot được gọi và ngữ cảnh tối thiểu cho hành động hiện tại.
- **Projection kết quả:** kết quả và các bí mật chỉ được công bố nếu PRD chốt thời điểm công bố.

Không sử dụng một DTO có mọi bí mật rồi dựa vào client để không đọc trường. Ưu tiên các kiểu phân biệt rõ trạng thái server-only và projection. Projection được dựng ở server từ trạng thái gốc sau khi xác định danh tính tác nhân.

## 5. Hợp đồng hành động

Hợp đồng giao tiếp nên tuân theo các quy tắc sau, dù dùng Server Actions hay Route Handlers:

1. Client gửi mã/định danh mục tiêu và nội dung hành động cần thiết, không gửi vai trò, từ bí mật, danh sách phiếu, người thắng hoặc trạng thái game mới.
2. Server xác định người gửi từ ngữ cảnh phiên/ván do server kiểm soát; không tin ID tác nhân tự khai trong payload nếu ID đó có thể cấp quyền truy cập thông tin riêng.
3. Server kiểm tra schema, giai đoạn hiện tại, lượt và tính hợp lệ theo luật trước khi cập nhật.
4. Sau cập nhật, server chỉ trả projection phù hợp với người gọi.
5. Lỗi dùng dạng phân biệt (đầu vào không hợp lệ, xung đột trạng thái, lỗi phụ thuộc) để UI có thể xử lý; không kèm bí mật trong thông báo lỗi.

Chi tiết endpoint, phiên đăng nhập và persistence chưa được quyết định trong PRD nên chưa khóa vào đường dẫn hay định dạng transport cụ thể.

## 6. Biên bảo mật và quyền riêng tư

- Module chứa provider, API key, trạng thái gốc và projection cần chạy phía server; không import các module này vào client bundle.
- Đọc API key từ cấu hình môi trường phía server; không dùng biến môi trường public cho bí mật.
- Không đưa prompt, từ riêng hoặc vai bot vào props, HTML đã render, phản hồi API, log hay công cụ analytics hướng client.
- Trước khi gửi prompt, tạo bot projection tối thiểu thay vì serialize trạng thái gốc.
- Không coi việc ẩn UI là kiểm soát truy cập; server phải lọc response và kiểm tra mỗi hành động.
- Lỗi provider phải được báo/ghi nhận rõ ở server mà không ghi nội dung bí mật; không trả một hành động thành công giả.

## 7. Kiểm thử

### Unit test `src/game`

- Chuyển trạng thái hợp lệ và từ chối hành động sai giai đoạn.
- Bỏ phiếu có một người đạt cao nhất và trường hợp hòa cao nhất.
- Phe thường thắng khi loại gián điệp.
- Gián điệp thắng khi còn hai người, theo đúng thứ tự phân xử sau khi các câu hỏi mở liên quan được chốt.
- Hàm không sửa dữ liệu đầu vào và cho cùng kết quả với cùng đầu vào.

### Kiểm thử server/use case

- Người chơi chỉ nhận bí mật của mình.
- Bot chỉ được cung cấp bí mật của chính bot và dữ liệu công khai.
- Payload không hợp lệ hoặc hành động ở sai giai đoạn không làm thay đổi trạng thái.
- Projection client không chứa từ/vai bot trước thời điểm công bố được chốt.
- Lỗi AI được truyền theo nhánh lỗi rõ ràng, không thành công giả.

### Kiểm thử giao diện

- UI hiển thị đúng giai đoạn, lỗi có thể khắc phục và kết quả từ projection server.
- Không cần kiểm thử lại luật thuần bằng cách lặp các trường hợp luật trong component test.

Dùng runner và công cụ đã có trong dự án khi scaffold được thêm; không chọn hoặc cài thêm framework kiểm thử chỉ để phù hợp với tài liệu này.

## 8. Quyết định còn mở

Các câu hỏi sản phẩm ở [PRD mục 10](./PRD.md#10-câu-hỏi-cần-quyết-định) ảnh hưởng trực tiếp đến hành vi server, schema và kiểm thử. Chốt chúng trước khi cài đặt các phần tương ứng. Đặc biệt, cần quyết định persistence, danh tính/phiên, provider AI, xử lý lỗi provider và cách công bố bí mật sau ván trước khi triển khai production.
