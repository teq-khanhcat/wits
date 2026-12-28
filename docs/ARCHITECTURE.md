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

- Trang và component hiển thị trạng thái hiện tại, mô tả, phát biểu, hành động bỏ phiếu và kết quả. Nội dung người chơi/bot nhập chỉ được hiển thị dạng văn bản.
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
- Vote bot được xử lý ngay khi từng phản hồi đến. Nếu số phiếu đã nhận bảo đảm người chơi chính là người duy nhất có số phiếu cao nhất, server kết thúc ván và hủy context của các request bot còn lại thay vì đợi chúng hoàn thành.
- Executable dùng `NewBackgroundGameSession`: hành động hợp lệ được lưu rồi trả ngay trạng thái có `botTurn.running`; bot chạy bằng context vòng đời server, không phụ thuộc kết nối HTTP. Mỗi phiên chỉ có một worker; từ chối hành động/thử lại trong lúc worker chạy. Tạo ván mới phải hủy và đợi worker cũ dừng trước khi thay trạng thái. Khi shutdown, hủy và đợi worker trước khi đóng PostgreSQL. Constructor đồng bộ hiện có được giữ cho kiểm thử/use case.
- Worker lưu từng hành động bot hợp lệ; client polling `GET /api/game` để thấy mô tả mới và trạng thái hoàn tất. Snapshot đọc trạng thái cùng cờ worker nhất quán để không báo đã xong với dữ liệu trước lần lưu cuối. Lỗi chạy nền được log an toàn một lần và trả trong `botTurn.error`, không biến thành hành động AI thành công. Worker/lỗi là trạng thái trong bộ nhớ của một process; MVP chưa hỗ trợ nhiều replica dùng chung worker hoặc tự khôi phục worker sau restart.
- Phiên ẩn danh do server cấp qua cookie `HttpOnly`; server xác định người chơi hiện tại từ phiên đó.
- Trạng thái được giữ ở server để khôi phục ván khi tải lại/mất kết nối trong cùng phiên; không yêu cầu khôi phục sau khi phiên kết thúc hoặc server khởi động lại.
- Tạo projection riêng cho client và cho mỗi bot. Projection là biên bảo mật, không phải chỉ là kiểu tiện lợi cho UI.

### Luật game: `backend/internal/game`

- Chứa kiểu miền, chuyển trạng thái, xử lý phiếu và tính kết quả.
- Dùng hàm thuần Go: nhận đủ dữ liệu qua tham số, trả kết quả mới/error và không sửa dữ liệu đầu vào.
- Không sinh số ngẫu nhiên trực tiếp trong hàm thuần. Nếu luật cần lựa chọn ngẫu nhiên, nhận nguồn lựa chọn như đầu vào để caller server cung cấp và test có thể kiểm soát.
- Chọn cặp từ từ danh sách tĩnh đã kiểm tra; tránh lặp cặp trong phiên khi còn cặp chưa dùng. Không gọi AI hoặc dịch vụ ngoài để sinh cặp từ lúc chạy.
- Mỗi vòng thường, xáo trộn thứ tự mô tả của các bot còn sống và để người chơi mô tả sau khi tất cả bot đã xong; giữ luật phá hòa đã chốt trong PRD. Ở lượt phụ, chỉ nhóm đang hòa được làm mục tiêu bỏ phiếu; những người còn lại mới đủ điều kiện bỏ phiếu. Nếu vẫn hòa sau lượt mô tả thứ ba, dùng lựa chọn ngẫu nhiên do caller cung cấp.
- Vòng thường chuyển `describing` → `discussing` → `voting`; vòng phụ chuyển thẳng `describing` → `voting`. Phát biểu dùng lại thứ tự mô tả của vòng (người chơi sau cùng); chỉ `player` được bỏ qua. Luật kiểm tra lượt, người bị nghi và giới hạn 150 code point; chuẩn hóa NFC diễn ra ở use case trước khi gọi luật.
- Khi tác nhân chính `player` bị loại, kết thúc ván ngay mà không gán phe thắng; các điều kiện thắng bình thường chỉ áp dụng khi một tác nhân khác bị loại.
- Không import HTTP handlers, AI provider, database hoặc package phụ thuộc môi trường.
- Chỉ thêm luật đã được PRD quyết định. Những câu hỏi mở không được giải quyết ngầm trong code.

### Tích hợp AI: `backend/internal/ai`

- Định nghĩa interface ở một nơi và dùng interface đó cho mọi provider/bản giả.
- Input của bot chỉ gồm từ bí mật của chính bot và lịch sử công khai cần thiết cho hành động hiện tại; không truyền vai trò được server gán hoặc toàn bộ trạng thái ván.
- Output của AI là một đề xuất (ví dụ mô tả hoặc lựa chọn hành động); server xác thực trước khi chấp nhận vào trạng thái game.
- Thảo luận thêm một lời gọi vào interface chung, trả `suspect_id` (schema `enum`), `quote`, `reason`. Use case kiểm tra cho mọi provider, kể cả bản giả, theo [quyết định 002](./decisions/002-discussion-phase.md): người bị nghi hợp lệ, đoạn trích nguyên văn từ mô tả của người đó, lý do không chứa ngoặc kép, độ dài và `ContainsSecretWord`. Chỉ lưu phát biểu đã đạt, từng cái một.
- Phát biểu nằm trong input phát biểu và vote, không nằm trong input mô tả. Mô tả và phát biểu chỉ đi trong JSON của user message và system prompt coi chúng là dữ liệu, không phải chỉ dẫn.
- Bản giả hỗ trợ kịch bản phát biểu và ghi lại input để test cách ly bí mật; `AI_PROVIDER=fake` khi chạy thật vẫn không có kịch bản.
- Khi bỏ phiếu, bot đánh giá người chơi như mọi ứng viên khác dựa trên cùng bằng chứng công khai; không loại người chơi khỏi danh sách mục tiêu hoặc bảo vệ/nhắm mục tiêu họ chỉ vì danh tính.
- Mock/fake trả về kết quả có thể kiểm soát để unit/integration test chạy độc lập, không gọi mạng và không cần API key.
- Provider thật chỉ được gọi từ server. Gemini dùng một request đồng thời và giãn mọi request, kể cả retry, qua bộ giới hạn RPM chung của provider. `AI_REQUESTS_PER_MINUTE` mặc định 5 (số nguyên 1–1000), khoảng cách là `60s/RPM + 1ms`; đây là mức thử ban đầu cho free tier, không phải quota đã được xác nhận. Cần chỉnh thấp hơn nếu quota model/project thấp hơn và tính cả ứng dụng khác dùng chung project. Thử lại tối đa một lần sau lỗi mạng tạm thời, HTTP 429 hoặc 5xx; lỗi mạng có jitter nhỏ, retry vẫn chịu giới hạn RPM. Lỗi provider vẫn được báo rõ và cho phép người dùng thử lại thủ công; lỗi AI tự nó không kết thúc ván, trừ khi các phiếu hợp lệ đã nhận vốn bảo đảm người chơi chính bị loại. Không tự bỏ lượt hoặc tạo output thành công giả. MVP không có timeout lượt.
- Khi vote, response schema của Gemini giới hạn `target_id` bằng `enum` các ứng viên hợp lệ. Nếu mục tiêu trả về vẫn không hợp lệ, gọi lại một lần rồi mới báo lỗi; server không tự chọn thay bot.
- Với HTTP 429, đọc tối đa 64 KiB dữ liệu lỗi để nhận diện `google.rpc.QuotaFailure` và `google.rpc.RetryInfo`; không giữ hay log message, quota ID, project ID hoặc body thô. Chỉ log loại lỗi an toàn, HTTP status, cờ vượt quota và thời gian chờ. Cooldown dùng chung giữa mọi bot và retry thủ công: ít nhất 30 giây ở lần 429 đầu, 60 giây nếu 429 lặp lại trước một HTTP thành công, và luôn tôn trọng thời gian lớn hơn do Gemini cung cấp. Khi thời gian chờ vượt 30 giây, tạm ngưng provider và trả lỗi an toàn cho các request còn trong hàng đợi, không gửi thêm lên Gemini; thử lại thủ công trong khoảng nghỉ cũng không gọi upstream. Chỉ retry tự động nếu thời gian chờ không quá 30 giây. Lỗi API trực tiếp giữ HTTP 503, mã `bot_rate_limited`/`bot_quota_exceeded`, thông báo và header `Retry-After` làm tròn lên theo giây; lỗi worker xuất hiện trong `botTurn.error` với cùng mã/thông báo. QuotaFailure không đủ để xác định quota theo phút, ngày hay quota bằng 0; không tự đổi model/provider hoặc tăng số lần retry.
- Prompt bỏ các trường lịch sử/nhóm hòa rỗng và lượt phá hòa bằng 0, không cắt lịch sử công khai cần cho suy luận. Giới hạn `maxOutputTokens` là 1024; output vẫn phải qua kiểm tra JSON, mô tả và mục tiêu vote hiện có. Pacing giảm burst/RPM nhưng không bảo đảm tránh hết TPM/quota ngày; hết quota ngày hoặc quota bằng 0 vẫn cần chờ/kiểm tra quota, không có fallback fake.
- Bot cần giữ phong cách lời thoại và hướng suy nghĩ nhất quán trong suốt ván; không cần phối hợp phiếu với bot khác để phá hòa.
- `NewBotFromEnv` chọn provider theo `AI_PROVIDER`: mặc định `fake`, chỉ dùng Gemini khi đặt `AI_PROVIDER=gemini`. Khi chọn Gemini, `AI_API_KEY` là bắt buộc; `AI_MODEL` mặc định là `gemini-3.5-flash-lite`, còn `AI_BASE_URL` là tùy chọn. Key được gửi qua header `x-goog-api-key`, không đặt trong URL.
- Các tên biến cấu hình là `AI_PROVIDER`, `AI_API_KEY`, `AI_MODEL`, `AI_BASE_URL` và `AI_REQUESTS_PER_MINUTE`. Giữ free tier/model hiện tại; có thể bắt đầu với `AI_REQUESTS_PER_MINUTE=5` rồi điều chỉnh theo quota thực tế. Go không tự đọc `.env`; khi chạy local, tạo `.env` với các biến này rồi nạp vào shell trước lệnh chạy backend:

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
- Startup khởi tạo provider và service điều phối bot chạy nền cho các HTTP game routes; hành động HTTP không chờ bot hoàn thành.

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

- **Trạng thái gốc của ván (server-only):** mã ván, giai đoạn/vòng, tác nhân, vai và từ riêng từng tác nhân, mô tả, phát biểu, phiếu, người bị loại và kết quả.
- **Góc nhìn người chơi:** thông tin công khai, từ bí mật của người chơi hiện tại và hành động hiện có; không bao gồm vai trò của bất kỳ tác nhân nào trước khi ván kết thúc.
- **Góc nhìn bot:** thông tin công khai, từ bí mật của bot được gọi và ngữ cảnh tối thiểu cho hành động hiện tại; không bao gồm vai trò được server gán.
- **Projection kết quả:** khi ván kết thúc bình thường, công bố kết quả cùng vai và từ bí mật của tất cả tác nhân. Nếu người chơi chính bị loại, chỉ trả trạng thái tối thiểu không có vai, từ bí mật, lịch sử vote hay trường `winner`; UI thông báo ngắn và tự động bắt đầu ván mới.
- Projection giữ `playerName` (tên công khai của chính người chơi) kể cả khi bị loại, để reload đúng lúc kết thúc vẫn tự tạo ván mới bằng tên hiện tại mà không cần gửi danh sách tác nhân hoặc bí mật.

Không sử dụng một DTO có mọi bí mật rồi dựa vào client để không đọc trường. Ưu tiên các kiểu phân biệt rõ trạng thái server-only và projection. Projection được dựng ở server từ trạng thái gốc sau khi xác định danh tính tác nhân.

## 5. Hợp đồng hành động

Hợp đồng JSON HTTP giữa Next.js và Go API tuân theo các quy tắc sau:

1. Client gửi mã/định danh mục tiêu và nội dung hành động cần thiết, không gửi vai trò, từ bí mật, danh sách phiếu, người thắng hoặc trạng thái game mới.
2. Server xác định người gửi từ ngữ cảnh phiên/ván do server kiểm soát; không tin ID tác nhân tự khai trong payload nếu ID đó có thể cấp quyền truy cập thông tin riêng.
3. Server kiểm tra schema, giai đoạn hiện tại, lượt và tính hợp lệ theo luật trước khi cập nhật.
4. Sau cập nhật, server chỉ trả projection phù hợp với người gọi.
5. Lỗi dùng dạng phân biệt (đầu vào không hợp lệ, xung đột trạng thái, lỗi phụ thuộc) để UI có thể xử lý; không kèm bí mật trong thông báo lỗi.

Transport là JSON qua HTTP từ Next.js tới Go API. API dùng `POST /api/game` với `{ "playerName": "..." }` để bắt đầu ván, `GET /api/game` để trả góc nhìn hiện tại, `POST /api/game/descriptions` với `{ "description": "..." }` để gửi mô tả, `POST /api/game/statements` với `{ "suspectId": "...", "text": "..." }` để phát biểu, `POST /api/game/statements/skip` để bỏ qua (projection thêm `statements`, `availableActions.canDiscuss` và `availableActions.suspectTargets`), `POST /api/game/votes` với `{ "targetId": "..." }` để bỏ phiếu, `POST /api/game/bots/retry` để thử lại lượt bot đang chờ sau lỗi và `POST /api/game/tiebreak/continue` để xác nhận bắt đầu vòng phụ. Khi hòa, server lưu trạng thái chờ xác nhận và không chạy lượt bot vòng phụ cho tới khi nhận hành động tiếp tục. Projection công khai cờ `availableActions.canRetryBotTurn` và `availableActions.canContinueTieBreak` để client khôi phục các hành động sau khi tải lại trang. Server lấy người chơi từ phiên, không nhận actor ID trong payload. Phiên ẩn danh do server cấp qua cookie `HttpOnly` và phải khôi phục được ván trong cùng phiên. Lỗi trả JSON gồm `error.code` và `error.message`; lỗi không được kèm bí mật của ván. Lỗi provider/đề xuất bot trả lỗi có thể xử lý và không lưu đề xuất thất bại.

Trong executable chạy nền, phản hồi HTTP 200 xác nhận hành động đã lưu và trả projection hiện tại, không xác nhận rằng mọi bot đã xong. Projection ván chưa kết thúc có `botTurn: { running: boolean, error?: { code, message } }`. Khi worker chạy, các hành động của người chơi/thử lại đều vô hiệu; request lặp trả HTTP 409 `bot_turn_in_progress`. `GET` chỉ đọc snapshot, không khởi chạy bot hoặc gọi AI. Frontend polling mỗi khoảng 1–1,5 giây khi `running=true`, dừng khi hoàn tất/lỗi, hủy polling cũ khi đổi màn hình/gửi hành động/chuyển ván; timeout mỗi HTTP request là 20 giây, không phải timeout lượt bot. UI cập nhật từng mô tả đã lưu và báo việc chờ free tier có thể mất vài phút.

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
- Vòng thường đi qua thảo luận, vòng phụ không; đúng lượt, một lần mỗi tác nhân, giới hạn độ dài, người chơi bỏ qua.
- Bỏ phiếu có một người đạt cao nhất và trường hợp hòa cao nhất.
- Bỏ phiếu hòa, giới hạn mục tiêu của phiếu phụ vào nhóm hòa hiện tại, các lượt mô tả/bỏ phiếu phá hòa và lựa chọn ngẫu nhiên nếu vẫn hòa sau lần mô tả thứ ba.
- Phe dân thắng khi không còn gián điệp.
- Phe gián điệp thắng khi không còn dân hoặc chỉ còn hai tác nhân và có ít nhất một gián điệp.
- Khi phiếu đã nhận bảo đảm người chơi chính bị loại dù còn vote chưa về, kết thúc ngay, không có phe thắng; kiểm tra ngưỡng chắc chắn, phiếu chưa đủ và hủy request bot.
- Kiểm tra dữ liệu cặp từ: danh sách không rỗng, ID duy nhất, từ khác nhau và không có cặp trùng.
- Hàm không sửa dữ liệu đầu vào và cho cùng kết quả với cùng đầu vào.

### Kiểm thử server/use case

- Người chơi chỉ nhận từ bí mật của mình; projection không tiết lộ vai trò được server gán trước khi ván kết thúc.
- Bot chỉ được cung cấp từ bí mật của chính bot và dữ liệu công khai, không được cung cấp vai trò được server gán.
- Payload không hợp lệ hoặc hành động ở sai giai đoạn không làm thay đổi trạng thái.
- Projection client không chứa vai trò của bất kỳ tác nhân nào hoặc từ bí mật của bot trước khi ván kết thúc; projection kết quả công bố vai và từ của tất cả tác nhân.
- Projection khi người chơi chính bị loại chỉ chứa dữ liệu tối thiểu; UI thông báo và tự động bắt đầu ván mới.
- Lỗi AI được truyền theo nhánh lỗi rõ ràng, không thành công giả.
- Phát biểu bot sai người bị nghi, trích dẫn bịa hoặc lộ từ không được lưu; thử lại tiếp tục đúng bot đó và giữ các phát biểu trước; bản giả chạy trọn một vòng có thảo luận.
- Kiểm tra pacing áp dụng cho request và retry, hủy waiter không gọi upstream, cooldown được chia sẻ giữa bảy bot/thử lại thủ công và không tiếp tục dồn request khi Gemini yêu cầu nghỉ dài.
- Kiểm tra worker độc lập HTTP context, từ chối chạy trùng, giữ hành động đã thành công khi retry, hủy/đợi worker cũ trước ván mới, snapshot trạng thái/lỗi an toàn và kết thúc sớm vẫn hủy các vote còn chờ.
- Tải lại/mất kết nối trong cùng phiên khôi phục trạng thái server.

### Kiểm thử giao diện

- UI hiển thị đúng giai đoạn, lỗi có thể khắc phục và kết quả từ projection server.
- Khi người chơi chính bị loại, UI chỉ hiển thị thông báo ngắn rồi tự chuyển vào ván mới.
- Không cần kiểm thử lại luật thuần bằng cách lặp các trường hợp luật trong component test.

Dùng `go test` cho backend và các runner frontend hiện có cho Next.js; không thêm framework kiểm thử chỉ để phù hợp với tài liệu.

## 8. Quyết định và chi tiết triển khai

Các luật sản phẩm cho MVP được chốt trong [PRD mục 4](./PRD.md#4-luật-chơi-đã-xác-nhận); các phần được hoãn ngoài MVP được liệt kê trong [PRD mục 10](./PRD.md#10-nội-dung-hoãn-ngoài-mvp). Không để các quyết định triển khai bên dưới làm thay đổi luật đã chốt:

- Backend dùng Go `net/http`, PostgreSQL, `pgx` và `goose`; trạng thái cần khôi phục trong cùng phiên ẩn danh nhưng không cần khôi phục sau khi phiên kết thúc hoặc server restart.
- Chọn nhà cung cấp/model AI, cấu trúc prompt và cách tạo các hình tượng bot; vẫn phải giới hạn input theo bot projection và giữ hành vi nhất quán.
- Soạn 200 cặp khái niệm tiếng Anh có liên hệ rồi dịch tự nhiên sang tiếng Việt trong `backend/internal/game/word-pairs.json`; hiện gồm 141 danh từ và 59 động từ/cụm động từ. Hai từ trong mỗi cặp cùng loại từ, khác nghĩa nhưng liên hệ về ngữ cảnh; bản nháp phải được chủ sản phẩm duyệt trước khi commit.
- Dùng nguồn ngẫu nhiên có thể kiểm thử; luật game thuần phải nhận lựa chọn ngẫu nhiên qua tham số thay vì tự truy cập trạng thái toàn cục.
