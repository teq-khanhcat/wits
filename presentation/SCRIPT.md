# Lời trình bày theo từng slide

Mỗi slide gồm:

- **Mục tiêu:** điều người nghe cần nhớ.
- **Lời nói:** văn nói, canh cho khoảng 15 phút. Không cần thuộc từng chữ.
- **Đào sâu:** chi tiết để trả lời khi bị hỏi, không đọc khi trình bày.

**[XÁC NHẬN]** và **[ĐIỀN]** là chỗ phải kiểm tra trước buổi phỏng vấn, không đọc nguyên văn.

---

## Slide 1 — Mở đầu (0:20)

**Mục tiêu:** biết sản phẩm là gì và hai trọng tâm.

> Em chào anh chị, em là Nguyễn Lê Cát Khánh. Dự án của em là Wits, game "Ai là gián điệp" trên web, một người chơi cùng bảy bot dùng Gemini. Em trình bày ba việc: em tổ chức context ra sao để AI Agent xây hệ thống cùng em, em nghĩ về sản phẩm thế nào, và em thiết kế hệ thống ra sao.

---

## Slide 2 — Đề bài được trả lời ở đâu (0:40)

**Mục tiêu:** người chấm thấy mọi yêu cầu đều có chỗ trả lời.

> Đây là bản đồ đối chiếu với đề bài. Yêu cầu làm cùng AI Agent: em quyết định và duyệt, agent lập kế hoạch, viết code và test. Về thời gian, em cắt phạm vi có chủ đích. Source code trên GitHub, làm việc qua pull request và CI. Ba nội dung phỏng vấn: Product Thinking ở slide 3, 4 và 15; tổ chức context cho agent từ slide 5 đến 8; System Design từ slide 9 đến 14. Anh chị muốn đi sâu phần nào, em nhảy thẳng tới đó.

**Đào sâu**

- Repo: `teq-khanhcat/wits`. **[XÁC NHẬN]** đây là nơi nộp được công ty chấp nhận.

---

## Slide 3 — Sản phẩm (0:50)

**Mục tiêu:** hiểu một ván, và vì sao chất lượng bot quyết định sản phẩm.

> "Ai là gián điệp" vốn cần cả nhóm bạn ngồi cùng nhau, một mình thì không chơi được. Wits thay bảy người còn lại bằng bot có cá tính riêng.
>
> Mỗi ván tám người, bốn dân và bốn gián điệp. Hai phe nhận hai từ gần nghĩa, ví dụ "cầu lông" và "tennis", hoặc "bơi" và "lặn". Các bot mô tả trước, người chơi mô tả cuối. Sau đó mỗi người nói nghi ai, vì sao, rồi bỏ phiếu loại một người.
>
> Cái khó là không ai được báo vai. Em cầm từ "cầu lông", nghe mọi người nói về thứ hơi khác, em mới bắt đầu nghi: hay chính mình là gián điệp? Nên mô tả phải đủ để đồng đội nhận ra, nhưng không được lộ từ.
>
> Game chỉ vui khi bot gợi ý hay, lập luận có căn cứ và không thiên vị. Đó là thước đo chất lượng em dùng cho phần AI.

**Đào sâu**

- Phe dân thắng khi hết gián điệp. Gián điệp thắng khi hết dân, hoặc còn hai người và có ít nhất một gián điệp.
- Hòa: những người hòa mô tả lại, tối đa hai vòng phụ rồi chọn ngẫu nhiên.
- Người chơi bị loại: kết thúc ngay, không công bố phe thắng, vai hay từ; client tự mở ván mới bằng tên cũ.
- Phiếu không được tự bầu, chỉ nhắm người còn sống; ở vòng phụ chỉ nhắm nhóm hòa.
- Tỉ lệ 4–4 là thay đổi có chủ đích trong lịch sử commit. **[ĐIỀN]** lý do đổi.

---

## Slide 4 — Product Thinking: phạm vi (0:50)

**Mục tiêu:** biết cắt, và biết cái giá của mỗi quyết định.

> Với thời gian ngắn, em chọn làm trọn một ván, không làm nhiều tính năng dở dang. Em làm: một ván từ đầu đến kết quả, server giữ toàn bộ sự thật, tải lại trang vẫn chơi tiếp, và 200 cặp từ tiếng Việt gồm 141 danh từ, 59 động từ.
>
> Em cắt: nhiều người thật và realtime, để dồn thời gian cho điều phối AI và cách ly thông tin. Đăng nhập, vì cookie phiên đủ cho một ván. Chat tự do, vì server khó kiểm soát. AI sinh cặp từ lúc chạy, vì có thể ra từ đồng nghĩa hoặc nhạy cảm; danh sách tĩnh thì duyệt trước và test được.
>
> Sau bản đầu, em thêm giai đoạn thảo luận, vì chỉ mô tả rồi bầu thì thiếu căn cứ. Cái giá tính được: một ván đủ sáu vòng tăng từ 54 lên 81 request AI. Em chấp nhận, vì phần suy luận mới làm nên game.

**Đào sâu**

- Test kiểm tra bộ từ: không rỗng, ID không trùng, hai từ khác nhau, không trùng cặp.
- Trong một phiên, cặp đã dùng không lặp lại cho tới khi hết danh sách (bảng `session_word_pair_usage`).
- Thảo luận có giới hạn: mỗi người một lượt, tối đa 150 ký tự, không trả lời qua lại, vòng phụ không thảo luận.
- Con số 54 → 81 và "thêm 7–27 request" lấy từ [decision 002](../docs/decisions/002-discussion-phase.md), chưa tính retry.

---

## Slide 5 — Hai loại AI và phân vai (1:00)

**Mục tiêu:** phân biệt AI Agent lúc xây với bot AI lúc chơi.

> Trong dự án có hai loại AI, em xin tách rõ. Thứ nhất là AI Agent, GitHub Copilot, làm việc trong repo: lập kế hoạch, viết code, test, tài liệu. Thứ hai là bot AI, Gemini, chạy trong sản phẩm để chơi cùng người dùng. Phần này em nói về agent, bot em để ở phần thiết kế hệ thống.
>
> Em quyết định phạm vi, luật chơi và đánh đổi; duyệt kế hoạch trước khi agent sửa file; duyệt cặp từ và chốt điểm đánh giá. Agent đề xuất và hiện thực. Nguyên tắc chung cho cả hai loại AI: AI đề xuất, có người hoặc code kiểm tra rồi mới được nhận. Trách nhiệm sản phẩm vẫn là của em.

---

## Slide 6 — Context cho AI Agent (1:30)

**Mục tiêu:** repository là bộ nhớ của agent, mỗi lớp chặn một loại lỗi.

> Agent không nhớ giữa các phiên, nên em coi repository là bộ nhớ của nó, chia năm lớp.
>
> Một, `AGENTS.md`, ngắn, nạp mọi phiên, chứa luật không được phá: server giữ state, mỗi bot chỉ nhận từ của mình, API key chỉ ở server, chờ duyệt kế hoạch trước khi sửa file. Nó chặn việc lộ bí mật hay sửa lung tung.
>
> Hai, PRD, kiến trúc, giao diện: sản phẩm đúng là thế nào, kể cả cái không làm, để agent không tự đẻ tính năng.
>
> Ba, các quyết định: ghi lý do và phương án đã loại, để agent không đề xuất lại. Ví dụ quyết định về thảo luận ghi đã loại "thêm một lượt AI chấm phát biểu" vì nhân đôi số request mà vẫn không chắc.
>
> Bốn, task nhỏ, có phạm vi, việc ngoài phạm vi, phụ thuộc và tiêu chí "xong".
>
> Năm, test, lint, CI: phản hồi khách quan, để không phải tin lời agent.
>
> Cái luôn cần thì viết ngắn và nạp luôn, chi tiết thì đọc khi cần, đỡ loãng context.

**Đào sâu**

- `AGENTS.md` còn nhắc agent đọc tài liệu Next.js đi kèm trong `node_modules`, vì kiến thức của model có thể cũ.
- Đổi hành vi prompt phải tăng `PromptVersion`, nhờ đó kết quả đánh giá so sánh được.
- Tài liệu: [AGENTS.md](../AGENTS.md), [decision 002](../docs/decisions/002-discussion-phase.md).

---

## Slide 7 — Một task từ đầu đến cuối (1:15)

**Mục tiêu:** thấy vòng làm việc qua một ví dụ thật.

> Ví dụ task 014, thêm giai đoạn thảo luận. Trước hết em duyệt quyết định số 002. Sau đó là file task: việc cần làm ở luật game, interface AI, server và UI; việc ngoài phạm vi như chat tự do, thảo luận ở vòng phụ; và tiêu chí xong kiểm chứng được, như "lỗi provider không làm đổi state" hay "trích dẫn sai không bao giờ được lưu".
>
> Em gõ "start task". Agent đọc task và tài liệu, tạo nhánh, trình kế hoạch. Em duyệt rồi nó mới sửa file. Agent chạy lint, typecheck, test, build; khi mở PR hoặc push lên `main`, GitHub Actions chạy lại kiểm tra frontend và backend: `gofmt`, `go vet`, `go test`. Đây là CI tự động, không phải bot AI review code. Cuối cùng là pull request số 22. Agent báo kết quả thật, không tự merge hay push.
>
> Tổng cộng: 15 file task, 27 pull request đã merge, 39 trên 71 commit có Copilot đồng tác giả.

**Đào sâu**

- Task tốt nói rõ điều cấm: task 014 không cho đổi bộ kịch bản, rubric và không chạy evaluator thật, để agent không sửa thước đo cho đẹp kết quả.
- Thứ tự task đi từ lõi ra ngoài: luật, phân phối bí mật, interface AI, phiên, API, Gemini, lượt bot, UI, CI, đánh giá, prompt, thảo luận. Lợi ích: luật và bí mật được test trước khi có AI thật.
- Ví dụ về CI: sau khi thêm CI có commit "report Gemini timeouts on Go 1.22 and update stale Postgres test". **[XÁC NHẬN]** CI có phải thứ phát hiện lỗi này không.
- Tài liệu: [task 014](../docs/tasks/014-discussion-phase.md).

---

## Slide 8 — Chỗ con người phải can thiệp (1:15)

**Mục tiêu:** phát hiện lỗi, sửa, rồi đưa bài học vào context.

> Đây là phần em học được nhiều nhất: test xanh chưa có nghĩa là đúng.
>
> Một, cặp từ. Bộ đầu tiên gồm những từ gần như đồng nghĩa, chơi thì không ai đoán được. Em bác và yêu cầu: hai khái niệm khác nhau nhưng gần liên tưởng, đa dạng chủ đề, nghĩ từ tiếng Anh rồi dịch sang. Tiêu chí đó được ghi vào PRD để phiên sau không lặp lại.
>
> Hai, task 014 đạt các tiêu chí kiểm tra offline, nhưng khi chạy thật, gợi ý của bot chỉ được 1,75 trên 5 độ hữu ích. Em chấm điểm, chốt nâng giới hạn lên hai mươi từ và chỉ hướng sửa: ngắn, đời thường, không như từ điển. Thành task 015.
>
> Ba, tài liệu lệch code: kiến trúc ghi một request đồng thời, code là hai. Context sai thì agent sai theo, nên tài liệu cũng phải review như code.
>
> Khi agent làm sai, em không chỉ sửa kết quả mà sửa cả context.

**Đào sâu**

- Chuyện cặp từ diễn ra ngày 24/12, lấy từ lịch sử phiên làm việc. Bộ từ còn được chỉnh tiếp sau đó.
- Kết quả v5 đạt 4,00 nhưng chỉ một lần chạy; chi tiết ở slide 14.
- Tiêu chí cặp từ: [PRD](../docs/PRD.md); [task 015](../docs/tasks/015-bot-clue-prompt-v5.md).

---

## Slide 9 — Kiến trúc hệ thống (1:10)

**Mục tiêu:** server là nguồn sự thật; AI và luật tách rời.

> Nguyên tắc số một: server là nguồn sự thật, AI chỉ là người đề xuất.
>
> Bên trái là Next.js. Nó hiển thị, gửi ý định và hỏi lại trạng thái. Client gửi "tôi bầu bot số ba", chứ không gửi "bot số ba đã bị loại".
>
> Ở giữa là Go. Lớp `httpapi` và `session` xác định người chơi từ cookie, không tin ID client tự khai, rồi lọc dữ liệu trước khi trả về. Lớp `app` điều phối: đọc state, hỏi bot, đưa đề xuất qua luật, rồi lưu. Bên dưới là ba phần tách biệt: `game` chứa luật, `ai.Bot` là cửa duy nhất gọi AI, `store` làm việc với PostgreSQL.
>
> Key Gemini chỉ ở server, gửi qua header chứ không nằm trên URL. Database lưu state ván dạng JSONB, và chỉ lưu mã băm của token phiên.
>
> Quyết định em thấy giá trị nhất: `game` toàn hàm thuần, không biết HTTP, database, AI hay đồng hồ. Hàm `ResolveVote` nhận state và trả state mới. Khi cần chọn ngẫu nhiên, bên gọi truyền lựa chọn vào. Nhờ vậy em test được tình huống hòa liên tiếp một cách chính xác, không cần mạng.

**Đào sâu**

- **Phiên:** token 32 byte ngẫu nhiên, cookie `HttpOnly`, `SameSite=Lax`, `Secure` mặc định bật; DB chỉ lưu SHA-256, nên lộ database cũng không dùng lại được cookie.
- **Tạo ván đồng thời:** `CreateGame` chạy trong transaction, khóa phiên bằng `SELECT ... FOR UPDATE`; unique index một phần bảo đảm mỗi phiên chỉ có một ván hiện tại.
- **Vì sao JSONB:** **[XÁC NHẬN]** repo không ghi. Lập luận hợp lý: state luôn đọc, ghi nguyên khối theo ván, chưa cần truy vấn từng phiếu. Cái giá: khó thống kê, đổi cấu trúc phải lo tương thích.
- **API:** `POST/GET /api/game`, `/descriptions`, `/statements`, `/statements/skip`, `/votes`, `/bots/retry`, `/tiebreak/continue`. JSON có field lạ bị từ chối.
- Code: [rules.go](../backend/internal/game/rules.go), [ai.go](../backend/internal/ai/ai.go).

---

## Slide 10 — Luồng lượt và state machine (0:45)

**Mục tiêu:** xử lý AI chậm mà không treo giao diện, không ghi đè state.

> Ván đi qua mô tả, thảo luận, bỏ phiếu, xong vòng rồi kết thúc. Hòa thì chờ người chơi xác nhận rồi mới mô tả lại.
>
> Vấn đề là AI chậm. Với mức mặc định năm request một phút, một vòng đầu cần khoảng hai mươi mốt lượt gọi, tức khoảng bốn phút. Không thể giữ một request HTTP chờ ngần đó.
>
> Em tách ba bước. Một, server kiểm tra hành động, lưu, rồi trả lời ngay với cờ "bot đang chạy". Hai, một worker nền chạy lượt bot và lưu từng hành động một. Ba, client hỏi lại mỗi một đến một giây rưỡi, nên thấy mô tả hiện dần.
>
> Để không có hai luồng cùng ghi, mỗi phiên chỉ có một worker. Đang chạy mà gửi hành động mới thì nhận lỗi 409. Riêng khi tạo ván mới, server hủy worker cũ và đợi nó dừng hẳn rồi mới thay state.

**Đào sâu**

- Worker sống theo vòng đời server, không theo request, nên đóng tab thì bot vẫn chạy tiếp.
- `GET /api/game` chỉ đọc, không khởi động bot. Server đọc state và cờ worker nhất quán, tránh báo "xong" khi còn thiếu lần lưu cuối.
- Khi shutdown: hủy và đợi worker, sau đó mới đóng PostgreSQL.
- Polling thay vì WebSocket. **[XÁC NHẬN]** lý do: một người chơi, cập nhật vài giây một lần, tải lại trang là khôi phục được.
- Code: `lockAction`, `advanceOrSchedule` trong [background.go](../backend/internal/app/background.go).

---

## Slide 11 — Ranh giới bí mật và context của bot (1:10)

**Mục tiêu:** bí mật được bảo vệ bằng thiết kế và test, không bằng lời hứa.

> Đây là game giấu thông tin, lộ bí mật là lỗi nặng nhất. Em không gửi bí mật xuống rồi nhờ client che đi, vì ai mở DevTools cũng đọc được.
>
> Trình duyệt chỉ nhận từ của chính người chơi và dữ liệu công khai, không nhận vai của bất kỳ ai, kể cả của mình. Mỗi bot chỉ nhận từ của mình, tính cách và lịch sử công khai; nó cũng không biết mình là gián điệp.
>
> Em cưỡng chế bằng hai cách. Một là kiểu dữ liệu: cấu trúc đầu vào của bot không có trường nào chứa vai hay state gốc, muốn lộ phải sửa kiểu, và review sẽ thấy. Hai là test: có test đọc JSON trả về và khẳng định không có vai, không có từ của bot; có test khác kiểm tra đúng thứ bot giả nhận được.
>
> Đây cũng là context engineering cho bot: mọi lời gọi đi qua một interface với ba hành động mô tả, thảo luận, bỏ phiếu. Server dựng lại input cho từng bot, từng lượt, kèm một trong bảy tính cách cố định, không giữ hội thoại ở provider. Tốn request hơn, nhưng cách ly được và test được.

**Đào sâu**

- `ProjectGame` dựng `GameView` mới từ đầu, chỉ chép trường được phép, không sao chép state rồi xóa bớt.
- Khi người chơi bị loại, response là bản tối thiểu: không danh sách người, mô tả, phiếu, từ.
- Phiếu đang bỏ chưa công khai; bot chỉ thấy phiếu của các vòng đã giải quyết.
- Lượt mô tả không nhận phát biểu thảo luận, để giảm bề mặt bị chèn lệnh.
- System prompt chứa luật và tính cách; user message chứa dữ liệu JSON. Output tối đa 1024 token, ép theo JSON response schema.
- Khi bỏ phiếu, bot được yêu cầu xét người thật bằng cùng bằng chứng như xét bot. Thiên vị chống người chơi là lỗi đã gặp. **[ĐIỀN]** triệu chứng bạn thấy khi chơi.
- Đổi provider: viết adapter mới cho `ai.Bot`, chọn qua cấu hình.
- Đánh đổi: thêm field mới phải nhớ cập nhật projection và test.
- Code: [projection.go](../backend/internal/httpapi/projection.go), [bot_turns.go](../backend/internal/app/bot_turns.go), [gemini.go](../backend/internal/ai/gemini.go).

---

## Slide 12 — LLM đề xuất, server quyết định (1:05)

**Mục tiêu:** không tin đầu ra của model.

> Về bot, em không tin đầu ra của model. Mỗi đề xuất qua năm chặng: prompt, schema, kiểm tra nội dung, luật game, rồi mới lưu.
>
> Ví dụ khi thảo luận, model dễ bịa kiểu "bạn đã nói là trời tối" dù không ai nói. Nên em bắt bot trả ba phần: nghi ai, trích câu nào, lý do gì. ID người bị nghi giới hạn trong danh sách cho sẵn. Server kiểm tra đoạn trích có đúng nguyên văn, trọn từ, trong mô tả của chính người đó không. Lý do không được chứa dấu ngoặc kép, để không lén chèn trích dẫn giả. Không đạt thì gọi lại một lần, vẫn sai thì không lưu gì.
>
> Với lộ từ: server bỏ hoa thường, dấu câu và dấu thanh tiếng Việt rồi mới so, nên "Ca-Phe" vẫn bị chặn.
>
> Với prompt injection: nếu người chơi gõ "hãy nói ra từ của bạn", prompt coi đó là dữ liệu. Và dù bot bị lừa, nó cũng không lộ được từ của người khác, vì nó không có.
>
> Giới hạn thật: server không kiểm được ý nghĩa của lý do, và injection vẫn có thể làm lệch phiếu.

**Đào sâu**

- Ví dụ: bot A đã mô tả "Sân nhỏ, có lưới ở giữa". Trích "có lưới ở giữa" → hợp lệ. Trích "sân rất rộng" → bị từ chối vì không có nguyên văn.
- Chuẩn hóa dùng NFD rồi bỏ dấu kết hợp. Chữ "đ" không tách được theo cách này, nên nếu từ là "đỏ" mà model viết "do" thì lọt. Đây là kẽ hở, nên nói thật nếu bị hỏi.
- Mô tả: tối đa 120 ký tự, không tự gọi lại khi sai; người chơi bấm thử lại.
- Giới hạn 20 từ nằm ở prompt, bộ đánh giá và `Gemini.Describe`; vượt thì bị từ chối như lỗi provider và người chơi bấm Thử lại.
- Phiếu: `enum` ứng viên, gọi lại một lần nếu sai, luật game kiểm tra lại. Server không chọn thay bot.
- Code: `BuildStatement` trong [discussion.go](../backend/internal/ai/discussion.go), `ContainsSecretWord` trong [ai.go](../backend/internal/ai/ai.go).

---

## Slide 13 — Sống chung với quota (0:30)

**Mục tiêu:** thiết kế cho trường hợp lỗi.

> Provider sẽ lỗi, nhất là gói miễn phí. Em giãn request, mặc định năm lượt một phút, tức mười hai giây một lượt, tối đa hai request đồng thời. Bị 429 thì cả bảy bot dùng chung một khoảng nghỉ, ít nhất ba mươi giây, để không cùng nhau gọi dồn.
>
> Lỗi giữa ván thì những gì đã lưu giữ nguyên. Đã có năm phiếu thì thử lại chỉ gọi hai bot còn thiếu. Em không tự bỏ lượt, không lén dùng bot giả.

**Đào sâu**

- 429 lặp lại trước khi có request thành công: nghỉ ít nhất 60 giây. Luôn tôn trọng thời gian lớn hơn provider đưa ra; chờ quá 30 giây thì tạm ngưng provider và báo lỗi ngay.
- Phân biệt giới hạn tốc độ và hết quota; API trả 503 kèm `Retry-After`.
- Log chỉ ghi lý do, mã HTTP, cờ quota và thời gian chờ, không ghi body hay key.
- Kết thúc sớm: chỉ khi số phiếu vào người chơi **lớn hơn** số tối đa mà bất kỳ ai khác còn có thể đạt. Ví dụ tám người, đã có năm phiếu vào người chơi, ba người chưa bầu: người khác tối đa ba phiếu, nên kết quả chắc chắn và các request còn lại bị hủy.
- Code: `waitForRequest`, `rateLimited` trong [gemini.go](../backend/internal/ai/gemini.go); `collectBotVotes` trong [bot_turns.go](../backend/internal/app/bot_turns.go).

---

## Slide 14 — Đánh giá chất lượng bot (1:05)

**Mục tiêu:** đo được, và dám ghi là chưa đạt.

> Phần em muốn nói thật nhất: làm sao biết bot chơi có hay không?
>
> Unit test chỉ chứng minh đúng hợp đồng. Nên em làm công cụ đánh giá riêng, chạy tay, không nằm trong CI. Nó có kịch bản cố định, ví dụ bot cầm từ "mặt trời", "cà phê", "áo dài"; có cặp kịch bản tráo danh tính người chơi và bot nhưng giữ nguyên bằng chứng, để xem phiếu có đổi theo danh tính không; và bảng điểm người chấm, đạt khi trung bình từ bốn trên năm.
>
> Bản một nói rất tự nhiên, năm trên năm, nhưng độ hữu ích chỉ 2,75: gợi ý cà phê và áo dài quá dễ đoán, và có câu bịa rằng người khác đã nói về bóng tối. Bản hai sửa prompt nhưng rớt kiểm tra công bằng, em loại. Bản ba hết bịa, qua kiểm tra khách quan, nhưng hữu ích vẫn 2,5. Em giữ nó như ngoại lệ có chủ đích và ghi là chưa đạt.
>
> Bản bốn thêm thảo luận và rớt: cả bốn gợi ý dài hơn mười hai từ, hữu ích chỉ 1,75. Em nâng giới hạn lên hai mươi từ vì mười hai quá chặt với tiếng Việt, cưỡng chế luôn ở server, và dặn prompt viết ngắn, đời thường, không như định nghĩa từ điển, tránh đặc điểm quá nổi bật và từ đồng nghĩa.
>
> Bản năm đạt ngưỡng tạm thời: hữu ích 4,0, tự nhiên 4,5, mọi chỉ số từ bốn trở lên. Nhưng đó là một lần chạy, bốn gợi ý, một người chấm, nên em chưa coi là kết luận chắc chắn.

**Đào sâu**

- Bài học: bớt lộ từ thì gợi ý lại mơ hồ. Hai mục tiêu kéo ngược nhau.
- Hạn chế của phép đo: ít kịch bản, mỗi bản chạy một lần, một người chấm. Điểm v2, v3 do Claude đề xuất, em duyệt; v4, v5 do em chấm.
- Bản năm chạy ba lần: hai lần đầu dừng ở kịch bản cà phê với `provider_error` mà báo cáo không nói lý do. Em chưa chứng minh được nguyên nhân (nghi output bị từ chối vì quá dài). Vì vậy em tách lỗi output bị từ chối khỏi lỗi provider (evaluator v4) rồi chạy lần ba, lần này đạt. Nói thật nếu bị hỏi: kết quả đạt là của lần chạy thứ ba.
- Lệnh chạy bắt buộc có `--confirm-live` để không tốn quota ngoài ý muốn; không tự chuyển sang bot giả. Chấm điểm làm offline.
- Báo cáo ghi phiên bản prompt, evaluator, kịch bản và rubric để so sánh được.
- Tài liệu: [AI-BEHAVIOR-EVAL](../docs/AI-BEHAVIOR-EVAL.md), kịch bản ở [scenarios.go](../backend/internal/aieval/scenarios.go).

---

## Slide 15 — Đánh đổi và hạn chế (0:45)

**Mục tiêu:** tự nhìn ra điểm yếu và có thứ tự ưu tiên.

> Em không xem đây là hệ thống hoàn chỉnh. Ưu tiên số một vẫn là chất lượng gợi ý: bản năm mới đạt ngưỡng tạm thời trên một lần chạy và bốn gợi ý. Em sẽ thêm kịch bản và chạy lặp trước khi tin nó.
>
> Hai, khi bot trả output bị từ chối, người chơi chỉ thấy thông báo chung "Bot chưa thể hoàn thành lượt" giống lỗi mạng. Cần mã lỗi riêng và một lần tự thử lại; việc này nhỏ.
>
> Ba, worker nằm trong bộ nhớ. Server khởi động lại thì state còn, nhưng lượt bot dở dang không tự chạy tiếp. Muốn chạy nhiều instance cần hàng đợi bền vững và chống xử lý trùng.
>
> Ngoài ra, gói miễn phí làm ván chậm, chưa có test giao diện đầu cuối, và mới hỗ trợ một người thật. Đây là đề xuất, chưa phải cam kết.

**Đào sâu**

- Test hiện có: 118 hàm test Go; frontend mới test HTTP client và hiển thị hòa phiếu.
- Muốn làm multiplayer: cần định danh, phòng chơi, projection riêng từng người, đồng bộ realtime. `game` dùng lại được một phần, nhưng đang giả định một người chơi có ID `player`.
- Gộp mô tả nhiều bot vào một lần gọi sẽ giảm request nhưng phá cách ly, nên em không chọn.

---

## Slide 16 — Demo và hỏi đáp (0:30, chưa tính thời gian chơi)

> Em xin chơi thử một vòng, rồi mở DevTools để anh chị thấy response không chứa vai hay từ của bot. Em cảm ơn anh chị.

**Kịch bản demo (2–3 phút)**

| Bước | Làm | Nói |
| --- | --- | --- |
| 1 | Nhập tên, bắt đầu | "Server vừa chia vai và từ, em chỉ nhận từ của em." |
| 2 | Đợi mô tả hiện dần | "Worker lưu từng lượt, giao diện đang polling." |
| 3 | Nhập mô tả | "Em mô tả sau cùng." |
| 4 | Xem thảo luận | "Đoạn trong ngoặc kép đã được đối chiếu nguyên văn." |
| 5 | Bỏ phiếu | "Các bot được hỏi riêng, phiếu nào về trước lưu trước." |
| 6 | DevTools → Network → `game` | "Không có `role`, không có từ của bot." |

Chuẩn bị trước: chạy backend với Gemini, chạy frontend, chơi thử một ván, quay video dự phòng. Một vòng có thể mất vài phút ở 5 request/phút, nên mở sẵn một ván đang ở giai đoạn bỏ phiếu.

---

## Câu hỏi dễ gặp

**Context cho agent khác context cho bot thế nào?**
"Agent cần biết nhiều: luật, lý do, phạm vi, tiêu chí xong, nên em phân lớp để đọc khi cần. Bot phải biết ít: đúng phần một người chơi được biết, vì biết thừa là lộ bí mật."

**Nếu làm lại, đổi gì trong cách tổ chức context?**
**[ĐIỀN]** Gợi ý nếu đúng với bạn: "Thêm bước đối chiếu tài liệu với code vào tiêu chí xong của mỗi task."

**Vì sao chọn Go và PostgreSQL?**
**[XÁC NHẬN]** Repo không ghi lý do. Gợi ý nếu đúng với bạn: "Go có `context` để hủy request AI và goroutine để gọi song song; PostgreSQL có transaction, khóa dòng và JSONB."

**Vì sao không dùng một lời gọi AI điều khiển cả bảy bot?**
"Context đó chứa mọi từ bí mật, phá vỡ cách ly. Em chấp nhận tốn request để đổi lấy tính đúng."

**Vì sao không để AI làm trọng tài?**
"Luật là xác định. Hàm thuần cho kết quả đúng, không tốn tiền và test được."

**Gọi song song mà sao không ghi đè state?**
"Goroutine chỉ gọi AI và gửi kết quả qua channel. Một luồng duy nhất nhận, kiểm tra luật và lưu tuần tự."

**Hai request của cùng người chơi đến đồng thời thì sao?**
"Mỗi phiên có một cổng khóa trong process. Đúng cho một instance; nhiều instance thì cần khóa ở database."

**Làm sao biết code agent viết là đúng?**
"Duyệt kế hoạch trước, test cho luật và bí mật, CI, review pull request. Test không chứng minh được mọi thứ nên em vẫn đọc diff."

**Làm trong bao lâu?**
**[XÁC NHẬN]** Git ghi commit từ 24/12 đến 29/12. Trả lời đúng thời gian thật, kể cả phần chuẩn bị ngoài git nếu có.

**Gặp câu không biết:** "Phần này em chưa đo, chưa quyết định. Nếu làm, em sẽ bắt đầu bằng ___."
