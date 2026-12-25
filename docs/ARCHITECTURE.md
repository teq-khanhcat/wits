# Kiến trúc đề xuất

## 1. Mục đích và nguyên tắc

Tài liệu này chuyển các yêu cầu trong [PRD](./PRD.md) thành ranh giới kỹ thuật để triển khai MVP. Đây là cấu trúc định hướng; chỉ tạo thư mục hoặc module khi có tính năng tương ứng, không dựng trước các tầng rỗng.

Các nguyên tắc bắt buộc:

1. **Server là nguồn sự thật:** trạng thái ván, bí mật, xác thực hành động, phân xử và xác định thắng thua chỉ được quyết định ở server.
2. **Góc nhìn theo tác nhân:** client chỉ nhận từ bí mật của người chơi hiện tại và dữ liệu công khai, không nhận vai trò của bất kỳ tác nhân nào trước khi ván kết thúc. Mỗi bot chỉ nhận từ của chính nó cùng thông tin công khai, không nhận vai trò được server gán.
3. **Luật game thuần:** quy tắc trong `backend/internal/game` là hàm thuần, không truy cập mạng, thời gian, môi trường, framework hay trạng thái toàn cục; có unit test Go.
4. **AI thay thế được:** Go use case gọi AI qua interface chung trong `backend/internal/ai`; bản giả phục vụ kiểm thử không cần nhà cung cấp bên ngoài.
5. **Bí mật phía server:** API key và lời gọi provider chỉ thuộc mã server.
6. **Ranh giới rõ:** Next.js/TypeScript chỉ trình bày và gửi ý định; Go API điều phối; module game tính luật; module AI tạo hành động cho bot.
7. **Backend đã chọn:** Go `net/http` cung cấp JSON HTTP API; PostgreSQL lưu trạng thái có thẩm quyền. Dùng `pgx` truy cập PostgreSQL và `goose` quản lý migration.

## 2. Phân lớp

### Giao diện Next.js

- Trang và component hiển thị trạng thái hiện tại, mô tả, hành động bỏ phiếu và kết quả.
- Frontend gọi Go JSON HTTP API để gửi ý định và nhận projection; không cài đặt luật game hay truy cập PostgreSQL.
- Client không gửi trạng thái mới, kết quả bỏ phiếu đã tính hoặc thông tin vai/từ của tác nhân khác; trước khi ván kết thúc, client cũng không được nhận vai trò của chính người chơi.
- Dữ liệu truyền sang component client phải là góc nhìn đã được server lọc. Không truyền đối tượng trạng thái nội bộ rồi trông chờ component ẩn các trường nhạy cảm.

### Go HTTP API

- Go `net/http` handlers xác thực đầu vào, xác định tác nhân từ session context do server kiểm soát, gọi use case tương ứng và trả JSON projection.
- Dùng `pgx` cho truy vấn PostgreSQL và `goose` cho schema migrations.
- Không để handler/UI tự cài đặt luật lượt chơi, hòa phiếu hoặc điều kiện thắng.
- Trả lỗi rõ ràng cho đầu vào sai, hành động sai giai đoạn và lỗi phụ thuộc ngoài; không đổi lỗi thành phản hồi thành công.
- Không cache phản hồi riêng tư của ván theo cách có thể làm lộ góc nhìn giữa người dùng hoặc giữa các ván.

### Điều phối ván

- Go use case điều phối đọc trạng thái gốc từ PostgreSQL, gọi hàm game để kiểm tra/chuyển trạng thái, gọi bot khi cần và lưu kết quả.
- PostgreSQL là nơi lưu trạng thái có thẩm quyền; truy vấn và cập nhật dữ liệu chỉ diễn ra phía Go server. Dùng transaction khi một hành động cần cập nhật nguyên tử nhiều phần trạng thái.
- Phiên ẩn danh do server cấp qua cookie `HttpOnly`; server xác định người chơi hiện tại từ phiên đó.
- Trạng thái được giữ ở server để khôi phục ván khi tải lại/mất kết nối trong cùng phiên; không yêu cầu khôi phục sau khi phiên kết thúc hoặc server khởi động lại.
- Tạo projection riêng cho client và cho mỗi bot. Projection là biên bảo mật, không phải chỉ là kiểu tiện lợi cho UI.

### Luật game: `backend/internal/game`

- Chứa kiểu miền, chuyển trạng thái, xử lý phiếu và tính kết quả.
- Dùng hàm thuần Go: nhận đủ dữ liệu qua tham số, trả kết quả mới/error và không sửa dữ liệu đầu vào.
- Không sinh số ngẫu nhiên trực tiếp trong hàm thuần. Nếu luật cần lựa chọn ngẫu nhiên, nhận nguồn lựa chọn như đầu vào để caller server cung cấp và test có thể kiểm soát.
- Chọn cặp từ từ danh sách tĩnh đã kiểm tra; tránh lặp cặp trong phiên khi còn cặp chưa dùng. Không gọi AI hoặc dịch vụ ngoài để sinh cặp từ lúc chạy.
- Mỗi vòng thường, xáo trộn thứ tự mô tả của các bot còn sống và để người chơi mô tả sau khi tất cả bot đã xong; giữ luật phá hòa đã chốt trong PRD. Ở lượt phụ, chỉ nhóm đang hòa được làm mục tiêu bỏ phiếu; những người còn lại mới đủ điều kiện bỏ phiếu. Nếu vẫn hòa sau lượt mô tả thứ ba, dùng lựa chọn ngẫu nhiên do caller cung cấp.
- Không import HTTP handlers, AI provider, database hoặc package phụ thuộc môi trường.
- Chỉ thêm luật đã được PRD quyết định. Những câu hỏi mở không được giải quyết ngầm trong code.

### Tích hợp AI: `backend/internal/ai`

- Định nghĩa interface ở một nơi và dùng interface đó cho mọi provider/bản giả.
- Input của bot chỉ gồm từ bí mật của chính bot và lịch sử công khai cần thiết cho hành động hiện tại; không truyền vai trò được server gán hoặc toàn bộ trạng thái ván.
- Output của AI là một đề xuất (ví dụ mô tả hoặc lựa chọn hành động); server xác thực trước khi chấp nhận vào trạng thái game.
- Khi bỏ phiếu, bot đánh giá người chơi như mọi ứng viên khác dựa trên cùng bằng chứng công khai; không loại người chơi khỏi danh sách mục tiêu hoặc bảo vệ/nhắm mục tiêu họ chỉ vì danh tính.
- Mock/fake trả về kết quả có thể kiểm soát để unit/integration test chạy độc lập, không gọi mạng và không cần API key.
- Provider thật chỉ được gọi từ server. Gemini giới hạn hai request đồng thời và thử lại tối đa một lần sau lỗi mạng tạm thời, HTTP 429 hoặc 5xx; chỉ thử lại theo `Retry-After` nếu thời gian chờ không quá 30 giây. Lỗi provider vẫn được báo rõ và cho phép người dùng thử lại thủ công. Server chỉ log loại lỗi và HTTP status an toàn, không log request/response body. Không tự bỏ lượt, kết thúc ván hoặc tạo output thành công giả. MVP không có timeout lượt.
- Khi vote, response schema của Gemini giới hạn `target_id` bằng `enum` các ứng viên hợp lệ. Nếu mục tiêu trả về vẫn không hợp lệ, gọi lại một lần rồi mới báo lỗi; server không tự chọn thay bot.
- Bot cần giữ phong cách lời thoại và hướng suy nghĩ nhất quán trong suốt ván; không cần phối hợp phiếu với bot khác để phá hòa.
- `NewBotFromEnv` chọn provider theo `AI_PROVIDER`: mặc định `fake`, chỉ dùng Gemini khi đặt `AI_PROVIDER=gemini`. Khi chọn Gemini, `AI_API_KEY` là bắt buộc; `AI_MODEL` mặc định là `gemini-3.5-flash-lite`, còn `AI_BASE_URL` là tùy chọn. Key được gửi qua header `x-goog-api-key`, không đặt trong URL.
- Các tên biến cấu hình là `AI_PROVIDER`, `AI_API_KEY`, `AI_MODEL` và `AI_BASE_URL`. Go không tự đọc `.env`; khi chạy local, tạo `.env` với các biến này rồi nạp vào shell trước lệnh chạy backend:

  ```sh
  set -a
  . ./.env
  set +a
  ```

  Chạy `cd backend && go run ./cmd/api` trong cùng shell sau đó. Executable gọi `ai.NewBotFromEnv()` lúc khởi tạo để báo lỗi cấu hình Gemini thiếu key ngay khi khởi động; cùng provider này được dùng để điều phối các lượt bot.

### Khởi chạy Go API

- `backend/cmd/api` kết nối PostgreSQL qua `DATABASE_URL` bắt buộc, kiểm tra kết nối và áp dụng migration hiện có trước khi khởi chạy HTTP server.
- `API_ADDR` mặc định là `127.0.0.1:8080`. `SESSION_COOKIE_SECURE` mặc định là `true`; local HTTP cần đặt `false`, còn môi trường HTTPS giữ `true`.
- HTTP game routes đi qua session middleware và handlers hiện có. `GET /healthz` trả `204` mà không tạo phiên hoặc lộ cấu hình; Ctrl+C/SIGTERM thực hiện graceful shutdown.
- Startup khởi tạo provider và service điều phối lượt bot. HTTP API hiện chưa có endpoint tạo ván, nên executable chưa phải luồng chơi MVP hoàn chỉnh.

## 3. Cấu trúc thư mục định hướng

```text
app/
  ...                         # Next.js frontend
src/
  ...                         # UI Next.js/TypeScript; không chứa luật có thẩm quyền
backend/
  cmd/api/                    # Điểm khởi chạy Go API
  internal/
    httpapi/                  # net/http handlers và DTO
    app/                      # Use case/điều phối ván
    game/                     # Kiểu miền và luật thuần Go
    ai/                       # Interface, fake và adapter AI phía server
    store/postgres/           # Truy vấn pgx và lưu trữ
  migrations/                 # Migration PostgreSQL do goose quản lý
```

Đây là ranh giới logic định hướng, không yêu cầu tạo trước thư mục rỗng. Có thể điều chỉnh tên package theo scaffold Go thực tế, nhưng không gộp luật game thuần vào handler hoặc component.

## 4. Mô hình dữ liệu và projection

Nên biểu diễn tách biệt dữ liệu gốc và dữ liệu được phép công khai:

- **Trạng thái gốc của ván (server-only):** mã ván, giai đoạn/vòng, tác nhân, vai và từ riêng từng tác nhân, mô tả, phiếu, người bị loại và kết quả.
- **Góc nhìn người chơi:** thông tin công khai, từ bí mật của người chơi hiện tại và hành động hiện có; không bao gồm vai trò của bất kỳ tác nhân nào trước khi ván kết thúc.
- **Góc nhìn bot:** thông tin công khai, từ bí mật của bot được gọi và ngữ cảnh tối thiểu cho hành động hiện tại; không bao gồm vai trò được server gán.
- **Projection kết quả:** khi ván kết thúc, công bố kết quả cùng vai và từ bí mật của tất cả tác nhân; trước đó projection client không chứa vai/từ riêng của bot.

Không sử dụng một DTO có mọi bí mật rồi dựa vào client để không đọc trường. Ưu tiên các kiểu phân biệt rõ trạng thái server-only và projection. Projection được dựng ở server từ trạng thái gốc sau khi xác định danh tính tác nhân.

## 5. Hợp đồng hành động

Hợp đồng JSON HTTP giữa Next.js và Go API tuân theo các quy tắc sau:

1. Client gửi mã/định danh mục tiêu và nội dung hành động cần thiết, không gửi vai trò, từ bí mật, danh sách phiếu, người thắng hoặc trạng thái game mới.
2. Server xác định người gửi từ ngữ cảnh phiên/ván do server kiểm soát; không tin ID tác nhân tự khai trong payload nếu ID đó có thể cấp quyền truy cập thông tin riêng.
3. Server kiểm tra schema, giai đoạn hiện tại, lượt và tính hợp lệ theo luật trước khi cập nhật.
4. Sau cập nhật, server chỉ trả projection phù hợp với người gọi.
5. Lỗi dùng dạng phân biệt (đầu vào không hợp lệ, xung đột trạng thái, lỗi phụ thuộc) để UI có thể xử lý; không kèm bí mật trong thông báo lỗi.

Transport là JSON qua HTTP từ Next.js tới Go API. API dùng `POST /api/game` với `{ "playerName": "..." }` để bắt đầu ván, `GET /api/game` để trả góc nhìn hiện tại, `POST /api/game/descriptions` với `{ "description": "..." }` để gửi mô tả, `POST /api/game/votes` với `{ "targetId": "..." }` để bỏ phiếu, `POST /api/game/bots/retry` để thử lại lượt bot đang chờ sau lỗi và `POST /api/game/tiebreak/continue` để xác nhận bắt đầu vòng phụ. Khi hòa, server lưu trạng thái chờ xác nhận và không chạy lượt bot vòng phụ cho tới khi nhận hành động tiếp tục. Projection công khai cờ `availableActions.canRetryBotTurn` và `availableActions.canContinueTieBreak` để client khôi phục các hành động sau khi tải lại trang. Server lấy người chơi từ phiên, không nhận actor ID trong payload. Phiên ẩn danh do server cấp qua cookie `HttpOnly` và phải khôi phục được ván trong cùng phiên. Lỗi trả JSON gồm `error.code` và `error.message`; lỗi không được kèm bí mật của ván. Lỗi provider/đề xuất bot trả lỗi có thể xử lý và không lưu đề xuất thất bại.

## 6. Biên bảo mật và quyền riêng tư

- Module chứa provider, API key, trạng thái gốc và projection cần chạy phía server; không import các module này vào client bundle.
- Đọc API key từ cấu hình môi trường phía server; không dùng biến môi trường public cho bí mật.
- Không đưa prompt, từ riêng của bot hoặc vai trò của bất kỳ tác nhân nào vào props, HTML đã render, phản hồi API, log hay công cụ analytics hướng client trước khi ván kết thúc.
- Trước khi gửi prompt, tạo bot projection tối thiểu thay vì serialize trạng thái gốc.
- Không coi việc ẩn UI là kiểm soát truy cập; server phải lọc response và kiểm tra mỗi hành động.
- Lỗi provider phải được báo/ghi nhận rõ ở server mà không ghi nội dung bí mật; không trả một hành động thành công giả.

## 7. Kiểm thử

### Unit test `backend/internal/game`

- Chạy bằng Go trong `backend/internal/game`; kiểm tra chuyển trạng thái hợp lệ và từ chối hành động sai giai đoạn.
- Bỏ phiếu có một người đạt cao nhất và trường hợp hòa cao nhất.
- Bỏ phiếu hòa, giới hạn mục tiêu của phiếu phụ vào nhóm hòa hiện tại, các lượt mô tả/bỏ phiếu phá hòa và lựa chọn ngẫu nhiên nếu vẫn hòa sau lần mô tả thứ ba.
- Phe dân thắng khi không còn gián điệp.
- Phe gián điệp thắng khi không còn dân hoặc chỉ còn hai tác nhân và có ít nhất một gián điệp.
- Kiểm tra dữ liệu cặp từ: danh sách không rỗng, ID duy nhất, từ khác nhau và không có cặp trùng.
- Hàm không sửa dữ liệu đầu vào và cho cùng kết quả với cùng đầu vào.

### Kiểm thử server/use case

- Người chơi chỉ nhận từ bí mật của mình; projection không tiết lộ vai trò được server gán trước khi ván kết thúc.
- Bot chỉ được cung cấp từ bí mật của chính bot và dữ liệu công khai, không được cung cấp vai trò được server gán.
- Payload không hợp lệ hoặc hành động ở sai giai đoạn không làm thay đổi trạng thái.
- Projection client không chứa vai trò của bất kỳ tác nhân nào hoặc từ bí mật của bot trước khi ván kết thúc; projection kết quả công bố vai và từ của tất cả tác nhân.
- Lỗi AI được truyền theo nhánh lỗi rõ ràng, không thành công giả.
- Tải lại/mất kết nối trong cùng phiên khôi phục trạng thái server.

### Kiểm thử giao diện

- UI hiển thị đúng giai đoạn, lỗi có thể khắc phục và kết quả từ projection server.
- Không cần kiểm thử lại luật thuần bằng cách lặp các trường hợp luật trong component test.

Dùng `go test` cho backend và các runner frontend hiện có cho Next.js; không thêm framework kiểm thử chỉ để phù hợp với tài liệu.

## 8. Quyết định và chi tiết triển khai

Các luật sản phẩm cho MVP được chốt trong [PRD mục 4](./PRD.md#4-luật-chơi-đã-xác-nhận); các phần được hoãn ngoài MVP được liệt kê trong [PRD mục 10](./PRD.md#10-nội-dung-hoãn-ngoài-mvp). Không để các quyết định triển khai bên dưới làm thay đổi luật đã chốt:

- Backend dùng Go `net/http`, PostgreSQL, `pgx` và `goose`; trạng thái cần khôi phục trong cùng phiên ẩn danh nhưng không cần khôi phục sau khi phiên kết thúc hoặc server restart.
- Chọn nhà cung cấp/model AI, cấu trúc prompt và cách tạo các hình tượng bot; vẫn phải giới hạn input theo bot projection và giữ hành vi nhất quán.
- Soạn 200 cặp khái niệm tiếng Anh có liên hệ rồi dịch tự nhiên sang tiếng Việt trong `backend/internal/game/word-pairs.json`; hiện gồm 141 danh từ và 59 động từ/cụm động từ. Hai từ trong mỗi cặp cùng loại từ, khác nghĩa nhưng liên hệ về ngữ cảnh; bản nháp phải được chủ sản phẩm duyệt trước khi commit.
- Dùng nguồn ngẫu nhiên có thể kiểm thử; luật game thuần phải nhận lựa chọn ngẫu nhiên qua tham số thay vì tự truy cập trạng thái toàn cục.
