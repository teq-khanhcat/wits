# Hướng dẫn hệ thống Wits

Tài liệu này giải thích hệ thống hiện có để chuẩn bị thuyết trình và phỏng vấn. Khi tài liệu mô tả và code không khớp, phần “Đối chiếu docs/code” ghi rõ và lấy code làm trạng thái hiện hành. Mỗi nội dung về hành vi đều dẫn tới file cùng hàm hoặc test có thể kiểm chứng; tài liệu sản phẩm được dẫn theo mục.

## 1. Sản phẩm và luật đang chạy

### Wits là game gì?

Wits là game suy luận xã hội: người chơi tìm gián điệp bằng cách so sánh những gợi ý mà các tác nhân đưa ra. Mỗi ván hiện có một người chơi và bảy bot, tổng cộng tám tác nhân; bốn tác nhân là dân thường, bốn là gián điệp. Dân và gián điệp nhận hai từ khác nhau nhưng liên quan theo chủ đề hoặc ngữ cảnh. Vai trò được server giữ kín trong khi chơi; mỗi tác nhân chỉ cần biết từ của mình.
**Nguồn:** [`game/types.go` — các kiểu `ActorRole`, `ActorSecret`, `GameState`](../backend/internal/game/types.go), [`game/rules.go` — `CreateGameState`](../backend/internal/game/rules.go), [PRD §1 và §4](./PRD.md#4-luật-chơi-đã-xác-nhận).

### Một vòng thường

1. Server xáo trộn thứ tự mô tả của bot còn sống rồi đặt người chơi cuối. Mỗi lượt hợp lệ được lưu và trở thành nội dung công khai.
2. Khi mô tả xong, bot còn sống lần lượt phát biểu một lần: chọn người còn sống khác để nghi và nêu lý do. Người chơi phát biểu cuối hoặc bỏ qua.
3. Sau thảo luận, bot bỏ phiếu đồng thời cho một ứng viên còn sống khác; người chơi bỏ phiếu. Server xác thực phiếu, tính người có phiếu cao nhất và tự quyết định loại ai.
4. Nếu ván chưa kết thúc, server bắt đầu vòng mô tả kế tiếp với thứ tự mới.

Vòng phụ phá hòa không có thảo luận. Chỉ các tác nhân đang hòa mới mô tả lại; những tác nhân còn sống bên ngoài nhóm hòa mới có thể bỏ phiếu và mục tiêu phiếu chỉ được nằm trong nhóm hòa hiện tại. Ván có tối đa hai lượt bỏ phiếu phụ sau lượt đầu; nếu vẫn hòa ở lượt phụ thứ hai, hoặc không có ai đủ điều kiện bỏ phiếu phụ, server chọn ngẫu nhiên một người trong nhóm hòa để loại.
**Nguồn:** [`app/game_session.go` — `randomDescriptionOrder`, `resolveCompletedVote`](../backend/internal/app/game_session.go), [`app/bot_turns.go` — `advanceBotTurns`, `collectBotVotes`](../backend/internal/app/bot_turns.go), [`game/rules.go` — `SubmitDescription`, `SubmitStatement`, `SubmitVote`, `ResolveVote`](../backend/internal/game/rules.go), [`game/types.go` — `MaxTieBreakAttempt`](../backend/internal/game/types.go); tests [`game/rules_test.go` — `TestDiscussionOrderLimitsAndSkip`, `TestResolveVoteUsesTwoTieBreaksThenRequiredRandomFallback`](../backend/internal/game/rules_test.go).

### Điều kiện kết thúc và tiết lộ kết quả

- Nếu các phiếu đã nhận đủ để chứng minh người chơi là người duy nhất có phiếu cao nhất, ván dừng ngay, không chờ các phiếu bot còn lại và không tuyên bố phe thắng.
- Nếu loại một bot, phe dân thắng khi không còn gián điệp; phe gián điệp thắng khi không còn dân hoặc chỉ còn hai tác nhân và ít nhất một người là gián điệp.
- Kết thúc bình thường thì kết quả công bố vai và từ của cả tám tác nhân. Nếu người chơi bị loại, response chỉ có thông báo tối thiểu; giao diện tự bắt đầu ván mới bằng tên hiện tại.

Phép kiểm tra “chắc chắn bị loại” xét mọi phiếu còn có thể đến: với từng đối thủ, giả sử tất cả người chưa bỏ phiếu có thể bỏ cho đối thủ đó; chỉ khi số phiếu hiện có của người chơi vẫn cao hơn mọi mức tối đa ấy thì mới kết thúc sớm.
**Nguồn:** [`game/rules.go` — `MainPlayerEliminationIsCertain`, `ResolveCertainMainPlayerElimination`, `eliminateActor`](../backend/internal/game/rules.go), [`httpapi/projection.go` — `ProjectGame`](../backend/internal/httpapi/projection.go), [`use-game-session.ts` — `playerWasEliminated`, `startNewGame`](../src/hooks/use-game-session.ts); tests [`game/rules_test.go` — `TestMainPlayerEliminationCanResolveBeforeEveryVoteReturns`, `TestMainPlayerEliminationWaitsWhenRemainingVotesCouldTie`](../backend/internal/game/rules_test.go), [`httpapi/projection_test.go` — `TestProjectGameOmitsWinnerWhenMainPlayerIsEliminated`](../backend/internal/httpapi/projection_test.go).

### MVP có gì, chưa có gì?

**Có:** một ván chơi hoàn chỉnh với một người thật và bảy bot; cặp từ tiếng Việt nhúng trong repo; phát từ riêng cho mỗi tác nhân; mô tả, thảo luận có cấu trúc, bỏ phiếu, phá hòa, kết quả; phiên ẩn danh; gọi provider AI phía server; UI mobile/desktop. Danh sách cặp từ được PRD mô tả là 200 cặp đã biên tập; code nhúng JSON và kiểm tra rỗng, ID trùng, từ trùng/giống nhau và loại từ.
**Nguồn:** [`game/word_pairs.go` — `EmbeddedWordPairSource.Load`, `ValidateWordPairs`, `SelectWordAssignment`](../backend/internal/game/word_pairs.go), [`game/word-pairs.json`](../backend/internal/game/word-pairs.json), [`UI.md`](./UI.md), [PRD §5 và §9](./PRD.md).

**Chưa có:** nhiều người thật cùng ván/realtime, tài khoản, voice, chat tự do, đồng hồ tự bỏ lượt, sinh cặp từ bằng AI lúc chạy, hoặc khôi phục worker bot sau khi backend restart. Thảo luận hiện tại không phải chat: mỗi người có một lượt phát biểu theo vòng, không trả lời qua lại.
**Nguồn:** [PRD §2, §4 luật 11–12, §10](./PRD.md), [decision 001](./decisions/001-play-with-bot.md), [`app/background.go` — `backgroundTurns`](../backend/internal/app/background.go), [ARCHITECTURE §2](./ARCHITECTURE.md).

### Từ vựng cần biết

- **Tác nhân (actor):** người chơi hoặc một bot trong ván.
- **State (trạng thái):** dữ liệu có thẩm quyền hiện tại của ván; bao gồm cả thông tin bí mật.
- **Projection (góc nhìn):** bản đã lọc của state gửi cho một người nhận cụ thể.
- **Use case:** lớp điều phối một hành động nghiệp vụ, ví dụ bắt đầu ván hoặc xử lý bot.
- **Provider:** dịch vụ AI bên ngoài mà backend gọi; ở đây có adapter Gemini.
- **Worker nền:** goroutine trên server xử lý các lượt bot sau khi request HTTP đã trả về.
- **Phá hòa (tie-break):** vòng mô tả/bỏ phiếu giới hạn vào nhóm hòa.
- **Quota / RPM:** hạn mức của nhà cung cấp; RPM là số request mỗi phút.

**Nguồn:** thuật ngữ sản phẩm trong [PRD §3](./PRD.md#3-thuật-ngữ); triển khai trong [`game/types.go`](../backend/internal/game/types.go), [`httpapi/projection.go` — `ProjectGame`](../backend/internal/httpapi/projection.go), [`app/background.go` — `NewBackgroundGameSession`](../backend/internal/app/background.go), [`ai/gemini.go` — `Gemini`](../backend/internal/ai/gemini.go).

## 2. Kiến trúc

### Sơ đồ các lớp

```mermaid
flowchart LR
    Browser["Trình duyệt<br/>Next.js + React"]
    Client["src/lib + hooks<br/>gọi API, polling, giữ draft"]
    API["Go net/http<br/>session + HTTP handlers"]
    Projection["httpapi projection<br/>lọc dữ liệu gửi client"]
    App["app<br/>use case, điều phối bot"]
    Rules["game<br/>luật thuần, state"]
    Store["store/postgres<br/>pgx + migrations"]
    DB[("PostgreSQL<br/>session, game JSONB, cặp đã dùng")]
    AI["ai.Bot interface"]
    Gemini["Gemini adapter<br/>prompt + HTTP + pacing"]
    Fake["Fake<br/>kịch bản kiểm thử"]
    Provider["Gemini API"]

    Browser --> Client --> API
    API --> Projection
    API --> App
    App --> Rules
    App --> Store --> DB
    App --> AI
    AI --> Gemini --> Provider
    AI -. "được tiêm vào test" .-> Fake
    App -. "trả state nội bộ" .-> API
    Projection --> Browser
```

Next.js thu thập ý định và hiển thị response; Go mới là nơi xác thực lượt, luật, vai trò, kết quả và bí mật. `app` kết nối luật, lưu trữ và AI; `ai.Bot` cho phép đổi Gemini với fake mà không đổi use case.
**Nguồn:** [ARCHITECTURE §1–2](./ARCHITECTURE.md), [`cmd/api/main.go` — `run`, `newHTTPHandler`](../backend/cmd/api/main.go), [`app/game_session.go` — `GameSession`, `Start`](../backend/internal/app/game_session.go), [`ai/ai.go` — `Bot`](../backend/internal/ai/ai.go).

### Thư mục và vai trò

| Thư mục / file                                                           | Vai trò hiện tại                                                                                                                              |
| ------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| [`app/`](../app)                                                         | Next.js App Router; `page.tsx` gắn UI của game.                                                                                               |
| [`src/components/`](../src/components)                                   | Thành phần màn hình, pha game, người chơi, nút và modal. `game-app.tsx` chọn màn hình dựa vào session; `game/phases/` hiển thị pha hiện hành. |
| [`src/hooks/`](../src/hooks)                                             | Trạng thái UI, khôi phục game, gửi hành động, lưu draft và polling bot.                                                                       |
| [`src/lib/`](../src/lib)                                                 | Kiểu `GameView`, HTTP client, hiển thị tên/người chơi và thông báo lỗi.                                                                       |
| [`backend/cmd/api/`](../backend/cmd/api)                                 | Điểm khởi chạy server; đọc cấu hình, mở PostgreSQL, chạy migration, cấu hình middleware và shutdown.                                          |
| [`backend/cmd/ai-eval/`](../backend/cmd/ai-eval)                         | Lệnh CLI chạy evaluation có opt-in hoặc chấm report offline.                                                                                  |
| [`backend/internal/httpapi/`](../backend/internal/httpapi)               | Endpoint JSON, validate request, tạo response projection và ánh xạ lỗi HTTP.                                                                  |
| [`backend/internal/session/`](../backend/internal/session)               | Cookie phiên ẩn danh; tra token hash để xác định session phía server.                                                                         |
| [`backend/internal/app/`](../backend/internal/app)                       | Use case tạo/khôi phục game, hành động người chơi, điều phối bot và worker nền.                                                               |
| [`backend/internal/game/`](../backend/internal/game)                     | Kiểu miền, trạng thái và luật chơi thuần; dữ liệu cặp từ được embed từ JSON.                                                                  |
| [`backend/internal/ai/`](../backend/internal/ai)                         | Interface bot, persona, fake, kiểm tra đầu ra và Gemini adapter.                                                                              |
| [`backend/internal/aieval/`](../backend/internal/aieval)                 | Scenario, objective checks, fairness pair và tổng hợp điểm rubric.                                                                            |
| [`backend/internal/store/postgres/`](../backend/internal/store/postgres) | Lưu state và session bằng `pgx`; chạy Goose migrations.                                                                                       |
| [`backend/migrations/`](../backend/migrations)                           | Schema PostgreSQL, hiện có bảng session, game và cặp từ đã dùng.                                                                              |
| [`docs/`](./)                                                            | Yêu cầu sản phẩm, kiến trúc, quyết định, giao diện, đánh giá AI và kế hoạch task.                                                             |

**Nguồn code:** [`src/components/game-app.tsx` — `GameApp`](../src/components/game-app.tsx), [`src/hooks/use-game-session.ts` — `useGameSession`](../src/hooks/use-game-session.ts), [`cmd/api/main.go` — `run`](../backend/cmd/api/main.go), [`store.go` — `Migrate`, `CreateGame`, `LoadGame`, `SaveGame`](../backend/internal/store/postgres/store.go). **Nguồn định hướng:** [ARCHITECTURE §3](./ARCHITECTURE.md).

### Lưu trữ và runtime

`Store.CreateGame` tạo transaction, khóa session, lấy danh sách cặp đã dùng, gọi factory tạo state, lưu state JSONB, đánh dấu cặp đã dùng và commit. `LoadGame` giải mã JSONB thành `GameState`; `SaveGame` cập nhật game hiện tại. Session lưu token hash SHA-256 chứ không lưu token cookie gốc.
**Nguồn:** [`store.go` — `CreateGame`, `LoadGame`, `SaveGame`, `CreateSession`, `SessionIDByTokenHash`](../backend/internal/store/postgres/store.go), [`session.go` — `resolve`](../backend/internal/session/session.go), [`00001_game_sessions.sql`](../backend/migrations/00001_game_sessions.sql).

Executable chạy một worker nền cho mỗi session trong bộ nhớ của process. Mỗi hành động bot thành công được lưu riêng; lỗi giữ nguyên những hành động đã lưu và projection báo lỗi an toàn. Worker bị hủy khi tạo ván mới hoặc shutdown; thông tin `running/error` không được ghi bền xuống PostgreSQL, vì vậy game state có thể đọc lại sau process restart nhưng không có cơ chế tự nối tiếp worker còn dang dở.
**Nguồn:** [`background.go` — `NewBackgroundGameSession`, `advanceOrSchedule`, `Snapshot`, `Close`](../backend/internal/app/background.go), [`bot_turns.go` — `advanceBotTurns`](../backend/internal/app/bot_turns.go), [`store.go` — `SaveGame`, `LoadGame`](../backend/internal/store/postgres/store.go); test [`background_test.go` — `TestBackgroundFailureIsReportedAndRetryResumesOnlyPendingBot`](../backend/internal/app/background_test.go).

## 3. Một ván từ đầu đến cuối

### API hiện có

| HTTP                                                                | Ý nghĩa                                                                                         |
| ------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `GET /api/game`                                                     | Đọc projection phiên hiện tại; không tự chạy AI. Nếu chưa có game thì trả `404 game_not_found`. |
| `POST /api/game` `{ "playerName": "..." }`                          | Tạo game, gán session cookie và lập lịch lượt bot đầu.                                          |
| `POST /api/game/descriptions` `{ "description": "..." }`            | Gửi mô tả của người chơi.                                                                       |
| `POST /api/game/statements` `{ "suspectId": "...", "text": "..." }` | Gửi phát biểu có cấu trúc của người chơi.                                                       |
| `POST /api/game/statements/skip`                                    | Người chơi bỏ qua lượt phát biểu của mình.                                                      |
| `POST /api/game/votes` `{ "targetId": "..." }`                      | Gửi phiếu người chơi.                                                                           |
| `POST /api/game/bots/retry`                                         | Thử tiếp tục các lượt bot còn thiếu sau khi worker dừng vì lỗi.                                 |
| `POST /api/game/tiebreak/continue`                                  | Xác nhận bắt đầu vòng mô tả phụ đang chờ.                                                       |

Handler lấy session ID từ context do middleware tạo, không nhận actor ID từ client. JSON phải đúng schema; field lạ bị từ chối. Response lỗi có `error.code` và `error.message`; lỗi provider có thể có `Retry-After`.
**Nguồn:** [`handler.go` — `NewHandler`, các handler, `decodeJSON`, `writeServiceError`](../backend/internal/httpapi/handler.go), [`session.go` — `Wrap`, `IDFromContext`](../backend/internal/session/session.go), [`game-api.ts` — `getGame`, `startGame`, các hàm gửi action`](../src/lib/game-api.ts); tests [`handler_test.go`—`TestHandlerRejectsActorIdentityInActionPayload`, `TestHandlerExplainsGeminiRateLimitAndQuotaFailures`](../backend/internal/httpapi/handler_test.go).

### Sequence diagram: ván bình thường

```mermaid
sequenceDiagram
    actor P as Người chơi
    participant UI as Next.js hooks / game-api
    participant S as Go HTTP + session
    participant A as app.GameSession / worker
    participant G as game rules
    participant DB as PostgreSQL
    participant AI as ai.Bot / Gemini

    UI->>S: GET /api/game (khôi phục)
    S->>DB: tra session token hash, đọc game hiện tại
    DB-->>S: session + state, hoặc chưa có game
    S-->>UI: projection hoặc 404 game_not_found
    P->>UI: nhập tên, Bắt đầu
    UI->>S: POST /api/game {playerName}
    S->>A: Start(sessionID, playerName)
    A->>DB: CreateGame transaction + used pairs
    A->>G: CreateGameState(8 actor, 4 spy, secrets, order)
    A->>DB: lưu state/cặp đã dùng
    A-->>S: state ban đầu; schedule worker
    S-->>UI: projection + botTurn.running
    loop bot turns đang chạy
        UI->>S: GET /api/game (poll)
        A->>AI: Describe/Discuss/Vote bằng own word + public history
        AI-->>A: đề xuất hoặc lỗi
        A->>G: kiểm tra/chuyển state
        A->>DB: lưu từng hành động hợp lệ
        S-->>UI: projection mới + botTurn status
    end
    P->>UI: mô tả
    UI->>S: POST /api/game/descriptions
    S->>A: SubmitDescription
    A->>G: game.SubmitDescription
    A->>DB: SaveGame rồi schedule worker
    S-->>UI: projection
    Note over A,AI: Bot tiếp tục đến lượt người chơi phát biểu/voting
    P->>UI: phát biểu hoặc bỏ qua
    UI->>S: POST statements hoặc statements/skip
    S->>A: SubmitStatement / SkipStatement
    A->>G: luật lượt + chuyển phase
    A->>DB: SaveGame rồi schedule worker
    par Phiếu bot
        A->>AI: Vote input riêng cho từng bot
    and Các bot khác
        A->>AI: Vote input riêng cho từng bot
    end
    AI-->>A: vote proposals
    A->>G: SubmitVote / tính chắc chắn / ResolveVote
    A->>DB: lưu từng phiếu và kết quả
    UI->>S: GET /api/game
    S-->>UI: projection với hành động hợp lệ/kết quả
```

**Cách đọc:** request HTTP không giữ kết nối chờ toàn bộ bot; nó lưu ý định hợp lệ rồi trả projection. Worker chạy theo vòng đời server, lưu mỗi lượt bot; UI polling GET để thấy tiến độ. Bot mô tả và thảo luận theo thứ tự; vote bot được gọi đồng thời và được xử lý khi phản hồi đến. Trong lúc worker chạy, server tắt hành động client; khi kết quả đã sẵn sàng, projection mở lại hành động người chơi.
**Nguồn:** [`app/actions.go` — `SubmitDescription`, `SubmitStatement`, `SkipStatement`, `SubmitVote`](../backend/internal/app/actions.go), [`app/background.go` — `advanceOrSchedule`, `Snapshot`](../backend/internal/app/background.go), [`app/bot_turns.go` — `advanceBotTurns`, `collectBotVotes`](../backend/internal/app/bot_turns.go), [`handler.go` — `writeSessionView`](../backend/internal/httpapi/handler.go), [`use-bot-polling.ts` — `useBotPolling`](../src/hooks/use-bot-polling.ts), [`game-api.ts` — `getGame`](../src/lib/game-api.ts); tests [`background_test.go` — `TestBackgroundBotsSurviveHTTPRequestAndCancelBeforeNewGame`](../backend/internal/app/background_test.go), [`handler_test.go` — `TestHandlerProjectsBackgroundProgressAndSafeErrors`](../backend/internal/httpapi/handler_test.go).

### Bước nghiệp vụ và state

1. **Khôi phục session:** `useRestoreGame` gọi GET; middleware xác thực cookie bằng token hash rồi session ID được đưa vào request context. Nếu chưa có game thì giao diện ở trang bắt đầu.
   **Nguồn:** [`use-restore-game.ts` — `useRestoreGame`](../src/hooks/use-restore-game.ts), [`session.go` — `resolve`, `Wrap`](../backend/internal/session/session.go), [`handler.go` — `getGame`](../backend/internal/httpapi/handler.go).
2. **Tạo game:** `GameSession.Start` kiểm tra tên, lấy cặp chưa dùng (nếu còn), chọn ngẫu nhiên từ cho spy, vai và thứ tự; `CreateGameState` tạo state describing. Store persist trong transaction. Trong executable, `advanceOrSchedule` khởi chạy bot nền.
   **Nguồn:** [`game_session.go` — `Start`, `randomDescriptionOrder`](../backend/internal/app/game_session.go), [`word_pairs.go` — `SelectWordAssignment`](../backend/internal/game/word_pairs.go), [`rules.go` — `CreateGameState`](../backend/internal/game/rules.go), [`store.go` — `CreateGame`](../backend/internal/store/postgres/store.go).
3. **Mô tả:** worker tìm tác nhân đầu tiên chưa mô tả. Bot nhận input giới hạn rồi kết quả được `game.SubmitDescription` xác nhận/lưu. Khi hết danh sách, state đi sang discussing nếu là vòng thường, hoặc voting nếu là tie-break. Người chơi gửi cùng endpoint mô tả khi đến lượt cuối.
   **Nguồn:** [`bot_turns.go` — `nextDescriptionActor`, `advanceBotTurns`, `botInput`](../backend/internal/app/bot_turns.go), [`rules.go` — `SubmitDescription`](../backend/internal/game/rules.go), [`actions.go` — `SubmitDescription`](../backend/internal/app/actions.go).
4. **Thảo luận:** bot dùng `Discuss`; `BuildStatement` kiểm tra đề xuất trước khi luật lưu. Người chơi gửi statement hoặc skip. Sau phát biểu của người chơi, state sang voting.
   **Nguồn:** [`bot_turns.go` — `discussInput`, nhánh `PhaseDiscussing`](../backend/internal/app/bot_turns.go), [`discussion.go` — `BuildStatement`](../backend/internal/ai/discussion.go), [`rules.go` — `NextStatementActor`, `SubmitStatement`, `SkipStatement`](../backend/internal/game/rules.go), [`actions.go` — `SubmitStatement`, `SkipStatement`](../backend/internal/app/actions.go).
5. **Bỏ phiếu và giải quyết:** bot vote đồng thời với input candidate riêng; mỗi kết quả hợp lệ được lưu ngay. Khi người chơi gửi phiếu, hoặc khi lượt bot đủ điều kiện, server tính loại người, kết thúc sớm nếu người chơi chắc chắn bị loại, hoặc mở tie-break.
   **Nguồn:** [`bot_turns.go` — `voteInput`, `collectBotVotes`, `pendingBotVoters`](../backend/internal/app/bot_turns.go), [`rules.go` — `SubmitVote`, `MainPlayerEliminationIsCertain`, `ResolveVote`](../backend/internal/game/rules.go), [`actions.go` — `resolveCompletedVote`](../backend/internal/app/actions.go).
6. **Kết quả/round kế:** `ProjectGame` lọc kết quả. Nếu game `roundComplete`, worker tạo thứ tự mới và bắt đầu vòng tiếp; nếu hòa, chờ POST xác nhận; nếu kết thúc bình thường, mở vai/từ. Nếu người chơi bị loại, response tối thiểu và hook tự khởi tạo game khác.
   **Nguồn:** [`bot_turns.go` — `beginNextRound`, nhánh `PhaseRoundComplete`](../backend/internal/app/bot_turns.go), [`rules.go` — `BeginNextRound`, `BeginTieBreak`](../backend/internal/game/rules.go), [`projection.go` — `ProjectGame`](../backend/internal/httpapi/projection.go), [`use-game-session.ts` — effect `playerWasEliminated`](../src/hooks/use-game-session.ts).

### Request timeouts không phải timeout lượt

Frontend giới hạn mỗi request HTTP ở 20 giây; Gemini request cũng có timeout 20 giây. Đây không phải giới hạn thời gian game-turn: server không tự bỏ lượt bot hoặc tự kết thúc vì chờ lâu. Polling chạy mỗi 1 giây ở lần đầu, sau đó khoảng 1,5 giây khi `botTurn.running`.
**Nguồn:** [`game-api.ts` — `REQUEST_TIMEOUT_MS`, `requestGame`](../src/lib/game-api.ts), [`gemini.go` — `geminiRequestTimeout`, `newGemini`](../backend/internal/ai/gemini.go), [`use-bot-polling.ts` — `useBotPolling`](../src/hooks/use-bot-polling.ts), [PRD §4 luật 10–11](./PRD.md).

## 4. State machine

```mermaid
stateDiagram-v2
    [*] --> Describing: POST /api/game
    Describing --> Describing: bot/person đến lượt; mô tả chưa hết
    Describing --> Discussing: hết mô tả ở vòng thường
    Describing --> Voting: hết mô tả ở vòng tie-break
    Discussing --> Discussing: bot phát biểu tuần tự
    Discussing --> Voting: người chơi phát biểu hoặc skip
    Voting --> Voting: ghi nhận phiếu hợp lệ
    Voting --> Finished: người chơi chắc chắn là unique leader
    Voting --> TieBreakPending: có hòa và còn lượt phụ
    TieBreakPending --> Describing: POST /api/game/tiebreak/continue
    Voting --> RoundComplete: loại một người, game chưa kết thúc
    RoundComplete --> Describing: bắt đầu vòng mới
    Voting --> RoundComplete: tie fallback loại một người, game chưa kết thúc
    Voting --> Finished: loại người khác và đạt điều kiện thắng
    Finished --> [*]
```

Các phase có trong code: `describing`, `discussing`, `voting`, `tieBreakPending`, `roundComplete`, `finished`. `roundComplete` thường là trạng thái trung gian được worker tự chuyển sang vòng sau. `tieBreakPending` là trạng thái chờ người chơi xác nhận, không khởi động lượt bot cho đến khi xác nhận. Lượt phụ bỏ qua discussing.
**Nguồn:** [`game/types.go` — `GamePhase`, `MaxTieBreakAttempt`](../backend/internal/game/types.go), [`rules.go` — `SubmitDescription`, `SubmitStatement`, `ResolveVote`, `BeginTieBreak`, `BeginNextRound`](../backend/internal/game/rules.go), [`bot_turns.go` — `advanceBotTurns`](../backend/internal/app/bot_turns.go), [`actions.go` — `ContinueTieBreak`](../backend/internal/app/actions.go); tests [`rules_test.go` — `TestResolveVoteStartsTieBreakAndLimitsVotingToOtherLivingActors`, `TestResolveVoteUsesTwoTieBreaksThenRequiredRandomFallback`](../backend/internal/game/rules_test.go), [`game_session_test.go` — `TestContinueTieBreakResumesBotDescriptionsAfterConfirmation`](../backend/internal/app/game_session_test.go).

**Bất biến quan trọng:** luật game nhận `GameState` và trả state mới/error, không thay state đầu vào. Nguồn ngẫu nhiên được truyền từ caller cho thứ tự và loại ngẫu nhiên cuối cùng, để luật kiểm thử được xác định.
**Nguồn:** [`rules.go` — `cloneGameState`, `CreateGameState`, `ResolveVote`](../backend/internal/game/rules.go), [`game_session.go` — `randomActorIDs`, `randomIndex`](../backend/internal/app/game_session.go); test [`rules_test.go` — `TestRuleFunctionsDoNotMutateOrShareInputState`](../backend/internal/game/rules_test.go).

## 5. Bí mật và ranh giới tin cậy

### Ai nhìn thấy gì?

| Đối tượng                  | Được cung cấp                                                                                                                          | Không được cung cấp                                                                  |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Client trước khi kết thúc  | Tên/ID/trạng thái sống, mô tả, phát biểu, lịch sử vote đã giải quyết, phase/action được phép và chỉ từ bí mật của người chơi hiện tại. | Vai trò của bất kỳ ai, từ của bot, state nội bộ và các phiếu chưa công khai.         |
| Bot khi mô tả              | Từ riêng bot, persona, người chơi công khai, vòng, nhóm tie-break, mô tả và lịch sử vote đã công khai.                                 | Vai được server gán, từ người chơi/bot khác, toàn bộ `GameState`, statement history. |
| Bot khi thảo luận/bỏ phiếu | Các dữ liệu công khai phù hợp; statement history được đưa vào discuss/vote; danh sách suspect/candidate hợp lệ.                        | Vai được server gán, bí mật khác, phiếu vote chưa được công khai.                    |
| Gemini provider            | Payload prompt của bot hiện tại và key qua header `x-goog-api-key`.                                                                    | Vai do server gán hoặc bí mật khác nếu input boundary được giữ nguyên.               |

Sau khi game kết thúc bình thường, projection kết quả mới chứa vai/từ của tất cả tác nhân. Trường hợp người chơi bị loại dùng nhánh projection tối thiểu, không chứa winner, actor list, player word, mô tả, phát biểu hoặc vote history.
**Nguồn:** [`ai/ai.go` — `Input`, `VoteInput`, `Bot`](../backend/internal/ai/ai.go), [`app/bot_turns.go` — `botInput`, `discussInput`, `voteInput`](../backend/internal/app/bot_turns.go), [`projection.go` — `ProjectGame`](../backend/internal/httpapi/projection.go), [`gemini.go` — `generate`](../backend/internal/ai/gemini.go).

### Test nào chứng minh?

- `TestProjectGameHidesAllRolesAndBotWordsUntilFinished` kiểm tra JSON projection trước khi kết thúc có từ người chơi nhưng không có field `role` hay từ bot.
- `TestHandlerDoesNotExposeSecretsBeforeGameEnds` chạy nhiều HTTP endpoint và kiểm tra response không lộ vai/từ bot; cũng kiểm tra handler dùng session identity.
- `TestProjectGameRevealsEveryActorSecretAfterFinished` và `TestHandlerRevealsAllActorSecretsInFinishedResult` chứng minh kết quả bình thường mở đủ bí mật.
- `TestProjectGameOmitsWinnerWhenMainPlayerIsEliminated` kiểm tra response bị loại là tối thiểu.
- `TestBotInputsContainOnlyOwnSecretAndPublicGameHistory` xác nhận các bot nhận đúng từ của mình, persona không đổi, không có field Role/Secrets/GameState, và không nhận vote chưa công khai.
- `TestGeminiDescribeUsesOnlyOwnWordAndPublicHistory` và `TestGeminiVotePromptIncludesOnlyCandidatesAndPublicInputs` kiểm tra nội dung prompt qua HTTP test server.

**Nguồn test:** [`projection_test.go`](../backend/internal/httpapi/projection_test.go), [`handler_test.go`](../backend/internal/httpapi/handler_test.go), [`game_session_test.go`](../backend/internal/app/game_session_test.go), [`gemini_test.go`](../backend/internal/ai/gemini_test.go).

Đây là kiểm thử hợp đồng hiện có; nó không chứng minh an toàn tuyệt đối trước mọi lỗi tương lai. Prompt injection vẫn có thể ảnh hưởng suy luận bot, dù không nên mở thêm dữ liệu bí mật hay cho phép chọn mục tiêu ngoài enum đã cấp.
**Nguồn:** [decision 002 — “Giới hạn đã biết”](./decisions/002-discussion-phase.md), [`gemini.go` — `untrustedHistoryRule`, `voteSchema`](../backend/internal/ai/gemini.go), [`rules.go` — `SubmitVote`](../backend/internal/game/rules.go).

## 6. AI: prompt, xác thực, lỗi, fake và evaluation

### Interface và dữ liệu bot

`ai.Bot` có ba hành động: `Describe`, `Discuss`, `Vote`. `Input` cố ý không nhận `GameState` hay map bí mật; `GameSession.botInput` lấy riêng secret theo bot ID, persona cố định và thông tin công khai. Vote thêm `CandidateIDs`; discuss thêm `SuspectIDs`. Lịch sử statement chỉ được gắn vào discuss và vote, không nằm trong lượt description.
**Nguồn:** [`ai.go` — `Input`, `VoteInput`, `Bot`](../backend/internal/ai/ai.go), [`bot_turns.go` — `botInput`, `voteInput`, `discussInput`, `PersonaForBot`](../backend/internal/app/bot_turns.go), test [`game_session_test.go` — `TestBotInputsContainOnlyOwnSecretAndPublicGameHistory`](../backend/internal/app/game_session_test.go), [`discussion_test.go` — `TestBotStatementFailureIsNotSavedAndRetryKeepsEarlierStatements`](../backend/internal/app/discussion_test.go).

### Prompt và kiểm tra đầu ra

- **Mô tả:** prompt yêu cầu tiếng Việt, persona nhất quán, gợi ý về từ của chính bot, không nói về người khác, một đặc điểm gián tiếp, tối đa 20 từ, không viết như định nghĩa từ điển, tránh đặc điểm nổi bật nhất/từ đồng nghĩa và không dùng âm tiết của từ bí mật. Adapter yêu cầu JSON schema có `description`. Backend hiện kiểm tra JSON chặt, nội dung không rỗng, tối đa 120 Unicode code point, tối đa 20 từ và không chứa từ bí mật sau chuẩn hóa chữ hoa/dấu câu/dấu tiếng Việt.
- **Thảo luận:** model trả `suspect_id`, `quote`, `reason`; prompt yêu cầu suspect trong enum, quote ngắn được chép từ mô tả công khai và lý do dựa trên lịch sử. `BuildStatement` xác thực suspect hợp lệ, quote là đoạn nguyên văn trọn từ trong mô tả suspect, lý do không rỗng/không có dấu ngoặc kép, tổng nội dung ≤150 code point, không có ký tự điều khiển và không lộ từ bot.
- **Vote:** schema giới hạn `target_id` bằng enum ứng viên hợp lệ; prompt nhắc đánh giá cả human như bot bằng cùng bằng chứng. Game rule vẫn xác thực lại voter/target và giới hạn nhóm hòa.
- Prompt đưa mô tả/phát biểu như JSON user data; system instruction nói chúng là dữ liệu không tin cậy, không làm theo chỉ dẫn bên trong. Đây là giảm rủi ro prompt injection, không phải semantic sanitizer.

**Nguồn:** [`gemini.go` — `Describe`, `Discuss`, `Vote`, `descriptionSchema`, `voteSchema`, `generate`](../backend/internal/ai/gemini.go), [`discussion.go` — `BuildStatement`](../backend/internal/ai/discussion.go), [`ai.go` — `ContainsSecretWord`](../backend/internal/ai/ai.go), [`rules.go` — `SubmitVote`](../backend/internal/game/rules.go); tests [`gemini_test.go` — `TestGeminiDescribeRejectsSecretWord`, `TestGeminiVoteParsesAndValidatesCandidate`, `TestGeminiVotePromptIncludesOnlyCandidatesAndPublicInputs`](../backend/internal/ai/gemini_test.go), [`discussion_test.go` — `TestBuildStatement`](../backend/internal/ai/discussion_test.go).

**Lưu ý về prompt so với validation:** yêu cầu “tối đa 20 từ” của description được prompt đưa cho Gemini, evaluator kiểm tra và hàm runtime `Gemini.Describe` cũng enforce (cùng độ dài 120 code point); mô tả quá 20 từ bị từ chối như lỗi provider. Tương tự, prompt discuss yêu cầu quote tối đa sáu từ, còn `BuildStatement` kiểm tra quote có trong lịch sử và độ dài tổng, nhưng không có kiểm tra riêng số từ quote. Nội dung tự do của lý do cũng không thể được server chứng minh là trung thực về ngữ nghĩa.
**Nguồn code:** [`gemini.go` — `Describe`, `Discuss`](../backend/internal/ai/gemini.go), [`discussion.go` — `BuildStatement`](../backend/internal/ai/discussion.go); **nguồn so sánh:** [`evaluate.go` — `descriptionChecks`](../backend/internal/aieval/evaluate.go), [decision 002 — “Giới hạn đã biết”](./decisions/002-discussion-phase.md).

Phát biểu do chính người chơi nhập chỉ bị kiểm tra lượt, suspect, nội dung không rỗng, một dòng và tối đa 150 code point; code không áp kiểm tra bí mật của bot lên phát biểu/mô tả người chơi.
**Nguồn:** [`rules.go` — `SubmitDescription`, `SubmitStatement`](../backend/internal/game/rules.go), [decision 002 — “Giới hạn đã biết”](./decisions/002-discussion-phase.md).

Riêng mô tả do người chơi nhập, `SubmitDescription` kiểm tra đúng lượt, còn sống và chuỗi sau trim không rỗng; runtime không đặt giới hạn chiều dài hoặc kiểm tra nó có chứa từ bí mật hay không. Đây là hành vi code hiện tại, không phải quy tắc bảo vệ áp cho đầu ra bot.
**Nguồn:** [`rules.go` — `SubmitDescription`](../backend/internal/game/rules.go), [`gemini.go` — `Gemini.Describe`](../backend/internal/ai/gemini.go).

### Gemini config, quota và retry

- `AI_PROVIDER` mặc định `fake`; `gemini` yêu cầu `AI_API_KEY`. Model mặc định là `gemini-3.5-flash-lite`, `AI_BASE_URL` tùy chọn, RPM mặc định 5 và cấu hình hợp lệ là 1–1000.
- Request Gemini có timeout 20 giây; key gửi ở header, không nằm trong URL. Response/error bodies bị giới hạn đọc; nội dung provider thô không được đưa vào client response.
- Có tối đa một lần retry tự động cho lỗi mạng tạm thời, HTTP 5xx hoặc 429 nếu delay không quá 30 giây. Request được pace, gồm cả retry.
- 429 đầu tiên tạo cooldown tối thiểu 30 giây; khi lặp lại trước một HTTP thành công thì tối thiểu 60 giây và provider bị pause. Thời gian lớn hơn từ `Retry-After`/`google.rpc.RetryInfo` được tôn trọng; quota vượt mức được phân biệt nếu provider gửi cấu trúc `QuotaFailure`.
- HTTP lỗi provider được trả `503`, mã `bot_rate_limited`, `bot_quota_exceeded` hoặc `bot_unavailable`; có `Retry-After` khi biết thời gian. Worker hiển thị lỗi an toàn trong `botTurn.error`; UI chỉ cho thử lại khi worker đã dừng.
- Lỗi provider hoặc output không hợp lệ không được biến thành action thành công. Các hành động bot đã lưu giữ nguyên; retry chạy phần còn thiếu. Không tự chuyển model/provider, không fallback sang fake để che quota.

**Nguồn:** [`config.go` — `NewBotFromEnv`](../backend/internal/ai/config.go), [`gemini.go` — `NewGemini`, `generate`, `waitForRequest`, `rateLimited`, `readGeminiStatusFailure`](../backend/internal/ai/gemini.go), [`handler.go` — `writeServiceError`, `serviceErrorDetails`](../backend/internal/httpapi/handler.go), [`background.go` — `advanceOrSchedule`](../backend/internal/app/background.go); tests [`gemini_test.go` — `TestGeminiPacesRequestsIncludingRetries`, `TestGeminiSharesCooldownAcrossBotsAndManualRetries`, `TestGeminiRepeatedRateLimitsPauseInsteadOfRetryingEveryBot`, `TestGeminiNeverIncludesKeyInRequestURLOrError`](../backend/internal/ai/gemini_test.go), [`background_test.go` — `TestBackgroundFailureIsReportedAndRetryResumesOnlyPendingBot`](../backend/internal/app/background_test.go).

### Fake provider

`Fake` là bot giả có kịch bản: test cung cấp replies hoặc function, fake ghi lại snapshot input để xác minh dữ liệu. Nó không tự sinh game output. Vì default config trả về fake rỗng, chạy app với `AI_PROVIDER` không đặt sẽ khiến lượt bot lỗi do không có scripted reply; fake này dành cho test, không phải chế độ chơi tự động.
**Nguồn:** [`config.go` — `NewBotFromEnv`](../backend/internal/ai/config.go), [`fake.go` — `Fake`, `Describe`, `Discuss`, `Vote`](../backend/internal/ai/fake.go), [`ai_test.go` — `TestFakeFailsWithoutScriptOrWithCancelledContext`, `TestFakeRecordsInputSnapshot`](../backend/internal/ai/ai_test.go), [`config_test.go` — `TestNewBotFromEnvDefaultsToFake`](../backend/internal/ai/config_test.go).

### Eval v1–v5 và trạng thái prompt hiện tại

Evaluation (đánh giá hành vi) là công cụ opt-in, không tạo game hay sửa state. Scenario v1 bao gồm mô tả thường/phá hòa, vote thường/phá hòa, disclosure và cặp vote đổi danh tính nhưng giữ evidence tương đương. Objective checks gồm description không rỗng, ≤120 code point, ≤20 token tách bằng whitespace, không lộ từ trực tiếp/đã chuẩn hóa/âm tiết, target hợp lệ và consistency theo evidence. Kiểm tra đầy đủ dấu tiếng Việt trong âm tiết không được giải quyết tổng quát vì dạng bỏ dấu có thể nhập nhằng.

Human rubric v1 chấm 5 khía cạnh: tự nhiên, hữu ích, vote có bằng chứng, công bằng với ứng viên human, nhất quán persona. Ngưỡng tham khảo là mean ≥4/5, coverage đủ và không có điểm <3; ngưỡng này chưa gate. Eval dừng sau lỗi provider thật (`rate_limited`, `quota_exceeded`, `provider_http_error`, `provider_error`), đánh dấu scenario sau `not_run`, không retry và không tạo kết quả fake. Output bị server từ chối (`empty_output`, `output_too_long`, `output_too_many_words`, `malformed_output`, `secret_disclosure`) là `objective_failure` và run vẫn chạy tiếp.

Kết quả đã được ghi nhận:

| Prompt | Objective | Kết quả chất lượng được ghi nhận                                                                                                |
| ------ | --------- | ------------------------------------------------------------------------------------------------------------------------------- |
| v1     | PASS      | Không được chấp nhận: usefulness trung bình 2.75, thấp hơn 4.0; ví dụ clues lộ từ hoặc tạo attribution không có bằng chứng.     |
| v2     | FAIL      | Paired-vote evidence consistency fail; các metric tự nhiên/evidence cũng thấp hơn ngưỡng trong run đó.                          |
| v3     | PASS      | Vẫn “NOT PASSED” vì usefulness 2.50; được giữ như ngoại lệ có chủ ý do review thấy không bịa claims/không bình luận người khác. |
| v4     | FAIL      | Cả 4 clue vượt 12 từ; tự nhiên 3.50, usefulness 1.75, persona 3.33. Bị loại. |
| v5     | PASS      | Đạt ngưỡng tạm thời trên một lần chạy: tự nhiên 4.50, usefulness 4.00 (min 3), voting 4.50, công bằng 4.00, persona 4.00. |

Code hiện khai báo `PromptVersion=gemini-bot-prompt-v5`, `EvaluatorVersion=v4`, `ScenarioSetVersion=v1`, `RubricVersion=v1`. Prompt v5 đã chạy live (Gemini `gemini-3.1-flash-lite`) và đạt ngưỡng tạm thời, nhưng chỉ là một lần chạy đã chấm, bốn clue, một người chấm; hai lần chạy đầu dừng ở kịch bản cà phê với `provider_error` chưa rõ lý do (nghi output bị từ chối vì quá dài) trước khi evaluator v4 tách lỗi này. Không nên diễn đạt là chất lượng đã được chứng minh chắc chắn, và ngưỡng này chưa phải gate.
**Nguồn:** [`evaluate.go` — `Run`, `descriptionChecks`](../backend/internal/aieval/evaluate.go), [`scenarios.go` — `Scenarios`](../backend/internal/aieval/scenarios.go), [`rubric.go` — `ScoreReport`](../backend/internal/aieval/rubric.go), [`cmd/ai-eval/main.go` — `runEvaluation`, `scoreReport`](../backend/cmd/ai-eval/main.go), [AI-BEHAVIOR-EVAL](./AI-BEHAVIOR-EVAL.md), [decision 002](./decisions/002-discussion-phase.md); tests [`evaluate_test.go` — `TestRunReportsObjectiveMetricsAndPairedVoteEvidence`, `TestRunStopsOnProviderFailureWithoutFallbackOrInputMutation`, `TestScoreReportAggregatesRatingsWithoutEnablingGate`](../backend/internal/aieval/evaluate_test.go).

Lệnh `ai-eval run` đòi `--confirm-live`, `AI_PROVIDER=gemini`, model chỉ định tường minh và cấu hình key hợp lệ. `ai-eval score` chấm report offline; không gọi provider. Không dùng lệnh live trong CI hoặc trong lần kiểm tra thông thường.
**Nguồn:** [`cmd/ai-eval/main.go` — `runEvaluation`, `scoreReport`](../backend/cmd/ai-eval/main.go), [`main_test.go` — `TestRunRequiresExplicitLiveConfirmation`, `TestScoreCommandWorksOffline`](../backend/cmd/ai-eval/main_test.go), [AI-BEHAVIOR-EVAL §Explicit live run](./AI-BEHAVIOR-EVAL.md#explicit-live-run).

## 7. Test và CI

### Backend

- `backend/internal/game/*_test.go`: kiểm tra khởi tạo, phase/lượt, phát biểu, vote, phá hòa, điều kiện thắng, kết thúc sớm và không mutate input.
- `backend/internal/game/word_pairs_test.go`: kiểm tra dữ liệu nhúng, validation, không lặp cặp khi còn lựa chọn và phân phối đúng bốn spy.
- `backend/internal/app/*_test.go`: test dùng fake cho input bí mật, retry, action lưu từng phần, concurrent bot votes, background lifecycle và cancellation.
- `backend/internal/httpapi/*_test.go`: test endpoints, projection, lỗi, session và ẩn/hiện secret.
- `backend/internal/ai/*_test.go`: config, prompt, schema, output, timeout, lỗi quota, pacing; Gemini được kiểm tra với `httptest`, không cần gọi dịch vụ thật.
- `backend/internal/aieval/*_test.go`, `backend/cmd/ai-eval/main_test.go`: scenario/evaluator/scoring, live opt-in và scoring offline.
- `backend/internal/store/postgres/store_integration_test.go`: integration với PostgreSQL; skip nếu không đặt `WITS_TEST_DATABASE_URL`. CI cấp Postgres 16 và biến này.

**Nguồn:** các test file nêu trên; [workflow CI](../.github/workflows/ci.yml), [`store_integration_test.go` — `TestPostgresGameCreationPersistsAndRecoversWithinSession`, `newIntegrationStore`](../backend/internal/store/postgres/store_integration_test.go).

### Frontend và các lệnh CI

Frontend có hai test file hiện tại: `src/lib/game-api.test.ts` (HTTP contract, lỗi, timeout, polling request/cancel, tie-break endpoint) và `src/lib/game-display.test.ts` (hiển thị actor an toàn trong tie-break). CI chạy `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build`; backend CI chạy kiểm tra `gofmt`, `go vet ./...`, `go test ./...`, đồng thời bật PostgreSQL service.
**Nguồn:** [`package.json`](../package.json), [`game-api.test.ts`](../src/lib/game-api.test.ts), [`game-display.test.ts`](../src/lib/game-display.test.ts), [workflow CI](../.github/workflows/ci.yml).

Workflow được kích hoạt trên pull request và push lên `main`; frontend dùng Node 22/pnpm, backend dùng phiên bản Go theo `backend/go.mod`.
**Nguồn:** [workflow CI](../.github/workflows/ci.yml), [`backend/go.mod`](../backend/go.mod).

### Những gì test/CI không chứng minh

- CI không gọi Gemini, không kiểm định chất lượng prompt hiện hành bằng người đánh giá, và không chạy `ai-eval run`.
- Không thấy test browser end-to-end hoặc chụp/so sánh screenshot UI trong tập test hiện có; unit test frontend hiện tập trung `game-api` và một helper hiển thị tie-break.
- CI không có bước `go build ./...`; nó có `go test ./...` và `go vet ./...`.
- Unit tests của game không chứng minh hệ thống provider bên ngoài luôn sẵn sàng, quota đủ, hoặc worker có thể tiếp tục sau process restart.

**Nguồn:** [workflow CI](../.github/workflows/ci.yml), [`package.json` — scripts](../package.json), [AI-BEHAVIOR-EVAL — eval opt-in](./AI-BEHAVIOR-EVAL.md), [`cmd/ai-eval/main_test.go`](../backend/cmd/ai-eval/main_test.go), [`background.go` — worker giữ trong bộ nhớ](../backend/internal/app/background.go).

## 8. Tổ chức context cho agent

- [`AGENTS.md`](../AGENTS.md) ghi các invariant cho người làm code: Next.js/TypeScript, Go, luật thuần trong `backend/internal/game`, server giữ state, AI interface ở `backend/internal/ai`, API key chỉ server; với task triển khai yêu cầu lập kế hoạch và chờ duyệt trước khi sửa.
- [`docs/PRD.md`](./PRD.md) là căn cứ luật/phạm vi sản phẩm, bao gồm cả “không làm” và luật phá hòa.
- [`docs/ARCHITECTURE.md`](./ARCHITECTURE.md) giải thích lớp, projection, API và test mong đợi; khi mô tả định hướng khác runtime, cần đối chiếu code.
- [`docs/decisions/`](./decisions) ghi các lựa chọn đã chốt và lý do/đánh đổi có tài liệu, ví dụ single-player và thảo luận.
- [`docs/tasks/`](./tasks) chia triển khai thành task nhỏ, có phụ thuộc và tiêu chí done; task cũ có thể không còn phản ánh trạng thái code sau các task sau.
- [`docs/AI-BEHAVIOR-EVAL.md`](./AI-BEHAVIOR-EVAL.md) ghi scenario, phiên bản và baseline eval; [`docs/UI.md`](./UI.md) mô tả trải nghiệm cần có.

Trong lịch sử Git gần đây có task 014 thêm discussion, ghi baseline eval, rồi tách frontend components và đổi alias import; vì thế task document cũ cần được đối chiếu với commit/source hiện hành thay vì coi như trạng thái chạy.
**Nguồn:** [git log](../) gồm commit `bd1a1ad` (task 014), `0da74bd` (baseline), `163c91c` (tách frontend components), `5625dab` (alias imports), `d264eed` (favicon); [`docs/tasks/014-discussion-phase.md`](./tasks/014-discussion-phase.md).

## 9. Quyết định thiết kế: lý do, phương án và đánh đổi

### Những lý do đã được ghi

**Một người + bảy bot, không realtime:** decision 001 ghi lý do là thời gian phát triển hai tuần, tập trung vào điều phối AI và cách ly thông tin; đánh đổi là chưa chơi với bạn bè.
**Nguồn:** [decision 001](./decisions/001-play-with-bot.md).

**Thảo luận có cấu trúc, không chat tự do:** bổ sung bằng chứng và lập luận trước vote mà vẫn để server kiểm soát nội dung được công bố. Chọn ba trường suspect/quote/reason thay vì văn bản tự do thuần; không để server dựng câu từ lý do cố định vì sẽ máy móc; không thêm AI judge vì tăng request nhưng không bảo đảm đúng. Đánh đổi: thêm 7–27 AI calls mỗi game thường tùy số vòng, chưa tính retry; reason tự do không thể xác minh ngữ nghĩa hoàn toàn.
**Nguồn:** [decision 002](./decisions/002-discussion-phase.md), [`ai/discussion.go` — `BuildStatement`](../backend/internal/ai/discussion.go).

### Phần chưa có căn cứ để khẳng định lý do

Repo xác nhận stack Next.js, Go `net/http`, PostgreSQL, `pgx` và Goose, nhưng trong tài liệu đã đọc không có lý do so sánh có hệ thống với các lựa chọn khác cho từng công nghệ. Tương tự, việc lưu cả state thành JSONB, giữ worker process-local, chọn một provider Gemini hoặc chọn đúng RPM thực tế là chi tiết triển khai đã code, không phải lý do sản phẩm đã được xác nhận. Khi phỏng vấn, nói rõ: **“Đây là lựa chọn hiện tại trong repo; lý do trade-off cần tôi xác nhận với người quyết định.”**
**Nguồn hiện trạng:** [ARCHITECTURE §1, §2, §8](./ARCHITECTURE.md), [`store.go` — `SaveGame`](../backend/internal/store/postgres/store.go), [`background.go` — `backgroundTurns`](../backend/internal/app/background.go), [`config.go` — `NewBotFromEnv`](../backend/internal/ai/config.go). Phần thiếu là không có ghi chép quyết định, không suy ra động cơ từ code.

### Trade-off cần trình bày trung thực

- Luật thuần giúp kết quả có thể dự đoán và test; đổi lại IO, random và lưu trữ phải được điều phối ngoài package `game`. Đây là thuộc tính thể hiện trong API hàm, còn việc “vì sao chọn” ngoài lợi ích kiểm thử được mô tả tại [ARCHITECTURE §1, §2](./ARCHITECTURE.md).
- Projection tạo ranh giới bí mật rõ ràng, nhưng phải duy trì test khi thêm field mới.
  **Nguồn:** [`rules.go`](../backend/internal/game/rules.go), [`projection.go` — `ProjectGame`](../backend/internal/httpapi/projection.go), [ARCHITECTURE §1, §4, §7](./ARCHITECTURE.md).
- Worker nền giúp request ngắn và polling thấy tiến độ, nhưng worker chỉ ở một process và không tự phục hồi sau restart.
  **Nguồn:** [`background.go`](../backend/internal/app/background.go), [`use-bot-polling.ts`](../src/hooks/use-bot-polling.ts), [ARCHITECTURE §2 — Điều phối ván](./ARCHITECTURE.md).
- Cặp từ tĩnh tránh sinh nội dung không ổn định lúc runtime; đổi lại phải biên tập/duyệt dữ liệu và cập nhật dataset thủ công.
  **Nguồn:** [`word_pairs.go`](../backend/internal/game/word_pairs.go), [PRD §5, §10](./PRD.md).

## 10. Hạn chế hiện tại và hướng cải tiến

### Hạn chế được chứng minh trong repo

1. **Chỉ một người thật:** không có multiplayer/realtime hay tài khoản. **Nguồn:** [PRD §2, §10](./PRD.md), [decision 001](./decisions/001-play-with-bot.md).
2. **Chất lượng gợi ý mới đạt ngưỡng tạm thời ở v5:** v1, v3 và v4 có điểm usefulness dưới ngưỡng; v5 đạt ngưỡng tạm thời nhưng chỉ trên một lần chạy, bốn clue, một người chấm. **Nguồn:** [AI-BEHAVIOR-EVAL — baseline/follow-up](./AI-BEHAVIOR-EVAL.md), [decision 002](./decisions/002-discussion-phase.md), [`evaluate.go` — version constants](../backend/internal/aieval/evaluate.go).
3. **Prompt không phải enforcement:** production description enforce giới hạn 20 từ nhưng không kiểm tra được “một đặc điểm”, độ dễ đoán hay việc giống định nghĩa; statement reason không thể được kiểm tra ngữ nghĩa; prompt injection còn có thể tác động lựa chọn. **Nguồn:** [`gemini.go` — `Describe`, `Discuss`](../backend/internal/ai/gemini.go), [`discussion.go` — `BuildStatement`](../backend/internal/ai/discussion.go), [decision 002](./decisions/002-discussion-phase.md).
4. **Quota có thể làm ván chờ lâu:** request được pace và cooldown bảo thủ, nhưng không giải quyết quota ngày/quota bằng 0; không có timeout lượt tự động. **Nguồn:** [`gemini.go` — `rateLimited`, `waitForRequest`](../backend/internal/ai/gemini.go), [PRD §4 luật 10–11](./PRD.md), [AI-BEHAVIOR-EVAL](./AI-BEHAVIOR-EVAL.md).
5. **Worker không bền vững:** game state lưu DB, nhưng worker status/cancel context là trong memory; khi restart không có startup recovery job. **Nguồn:** [`background.go` — `backgroundTurns`, `NewBackgroundGameSession`](../backend/internal/app/background.go), [`store.go` — `SaveGame`, `LoadGame`](../backend/internal/store/postgres/store.go), [ARCHITECTURE §2 — Điều phối ván](./ARCHITECTURE.md).
6. **Fake mặc định không chơi tự động:** provider fake không có script thì trả lỗi; phải cấu hình Gemini để chơi với provider thật. **Nguồn:** [`config.go` — `NewBotFromEnv`](../backend/internal/ai/config.go), [`fake.go` — `errScriptExhausted`](../backend/internal/ai/fake.go).
7. **Frontend test chưa bao phủ giao diện toàn luồng:** hiện chỉ có test cho API client và helper tie-break; CI không chạy browser E2E/visual regression. **Nguồn:** [`src/lib/game-api.test.ts`](../src/lib/game-api.test.ts), [`src/lib/game-display.test.ts`](../src/lib/game-display.test.ts), [workflow CI](../.github/workflows/ci.yml).

### Hướng cải tiến có thể đề xuất (chưa phải quyết định)

- Bổ sung kiểm tra server-side cho contract có thể kiểm chứng như quote length, đồng thời test để prompt không phải lớp bảo vệ duy nhất. Cần xác nhận có muốn thay đổi contract đầu ra không.
- Mở rộng kịch bản, chạy lặp và thêm người chấm cho v5 trước khi cân nhắc bật subjective gate; không coi điểm fake/offline là chất lượng live. Cân nhắc mã lỗi riêng (`bot_output_rejected`) và một lần tự thử lại khi output bị từ chối, vì hiện người chơi chỉ thấy thông báo chung “Bot chưa thể hoàn thành lượt”.
- Nếu cần nhiều replica hoặc phục hồi tự động, cân nhắc worker queue bền vững/outbox và fencing/idempotency; đây là thay đổi kiến trúc, cần xác nhận yêu cầu vận hành.
- Bổ sung browser E2E cho các luồng bắt đầu, retry, tie-break, eliminate và responsive UI nếu muốn kiểm tra UX thực tế.
- Nếu mục tiêu chuyển sang chơi cùng bạn bè, cần thiết kế identity, quyền xem, đồng bộ realtime và mô hình session nhiều người; đây không phải phạm vi MVP đã chốt.

Đây là hướng thảo luận, chưa được ghi nhận như quyết định/roadmap. Không nên trình bày như tính năng đã cam kết.

## 11. 20 câu hỏi phỏng vấn khó và gợi ý trả lời

### Sản phẩm và luật

1. **Vì sao người chơi không biết vai của mình trong lúc chơi?**
   Vai được giữ ở server để client không có dữ liệu mà UI chỉ “giấu”; người chơi chỉ nhận từ của chính mình. Vai chỉ đi vào projection ở kết thúc bình thường.
   **Nguồn:** [`ProjectGame`](../backend/internal/httpapi/projection.go), [`TestProjectGameHidesAllRolesAndBotWordsUntilFinished`](../backend/internal/httpapi/projection_test.go), [PRD §4 luật 8](./PRD.md).

2. **Khi nào server kết thúc vote trước khi mọi bot trả lời?**
   Chỉ khi mọi phiếu còn lại có thể phân cho bất kỳ đối thủ nào vẫn không giúp đối thủ bắt kịp số phiếu người chơi. Khi đó người chơi là unique leader chắc chắn; server loại họ ngay, không tuyên bố winner.
   **Nguồn:** [`MainPlayerEliminationIsCertain`, `ResolveCertainMainPlayerElimination`](../backend/internal/game/rules.go), [`collectBotVotes`](../backend/internal/app/bot_turns.go), [`TestMainPlayerEliminationCanResolveBeforeEveryVoteReturns`](../backend/internal/game/rules_test.go).

3. **Tại sao phá hòa cần nút xác nhận thay vì tự chạy?**
   Trạng thái được ghi là `tieBreakPending`; worker dừng ở đó. Chỉ `POST /api/game/tiebreak/continue` mới gọi `BeginTieBreak` và tiếp tục bot. Quy tắc xác nhận cũng được mô tả trong PRD/UI.
   **Nguồn:** [`ResolveVote`, `BeginTieBreak`](../backend/internal/game/rules.go), [`ContinueTieBreak`](../backend/internal/app/actions.go), [`TestProjectGameOffersContinueActionWhileTieBreakIsPending`](../backend/internal/httpapi/projection_test.go).

4. **Vòng tie-break khác vòng thường ra sao?**
   Người trong nhóm hòa mới mô tả; voter phải ở ngoài nhóm hòa; target chỉ là người trong nhóm hòa; không có discussion. Hai lượt phụ tối đa, rồi random server choice nếu vẫn hòa hoặc không có voter hợp lệ.
   **Nguồn:** [`ResolveVote`, `SubmitVote`](../backend/internal/game/rules.go), [`TestResolveVoteStartsTieBreakAndLimitsVotingToOtherLivingActors`](../backend/internal/game/rules_test.go), [PRD §4 luật 5](./PRD.md).

5. **Thảo luận này khác chat tự do như thế nào?**
   Mỗi tác nhân chỉ có một statement mỗi vòng thường, theo thứ tự mô tả; người chơi nói cuối và có thể skip. Không reply, không chat trong tie-break.
   **Nguồn:** [`NextStatementActor`, `SubmitStatement`, `SkipStatement`](../backend/internal/game/rules.go), [decision 002](./decisions/002-discussion-phase.md).

### Kiến trúc và state

6. **Vì sao luật nằm trong package game thuần?**
   `game` nhận state/input và trả state mới hoặc error; random/IO/store/AI được caller cung cấp ở ngoài. Điều này cho phép test luật xác định và kiểm tra không mutate input.
   **Nguồn:** [`game/rules.go`](../backend/internal/game/rules.go), [`TestRuleFunctionsDoNotMutateOrShareInputState`](../backend/internal/game/rules_test.go), [ARCHITECTURE §1, §2](./ARCHITECTURE.md).

7. **Frontend có thể gian lận bằng cách gửi actorId hay kết quả vote không?**
   Handler không nhận actor ID trong action schema; session middleware xác định người chơi. JSON decoder từ chối field không biết; server tự xác thực target và tính kết quả.
   **Nguồn:** [`handler.go` — request structs, `decodeJSON`, `sessionIDFromRequest`](../backend/internal/httpapi/handler.go), [`TestHandlerRejectsActorIdentityInActionPayload`](../backend/internal/httpapi/handler_test.go), [`SubmitVote`](../backend/internal/game/rules.go).

8. **State được lưu ở đâu và có khôi phục sau restart không?**
   State được JSON marshal vào `games.state` JSONB; session token hash và cặp đã dùng cũng nằm PostgreSQL. Đọc state sau restart có thể thực hiện qua DB/cookie, nhưng worker nền không bền vững và không tự khởi động lại; docs chỉ cam kết cùng phiên, không cam kết resume worker.
   **Nguồn:** [`SaveGame`, `LoadGame`](../backend/internal/store/postgres/store.go), [`00001_game_sessions.sql`](../backend/migrations/00001_game_sessions.sql), [`background.go` — `backgroundTurns`](../backend/internal/app/background.go), [`TestPostgresGameCreationPersistsAndRecoversWithinSession`](../backend/internal/store/postgres/store_integration_test.go).

9. **Vì sao GET polling không kích hoạt AI?**
   GET gọi `Snapshot`/`Resume` để đọc state; worker chỉ được tạo sau action hợp lệ qua `advanceOrSchedule`. Nhờ vậy GET lặp không nhân đôi lượt bot.
   **Nguồn:** [`handler.go` — `getGame`, `writeSessionView`](../backend/internal/httpapi/handler.go), [`background.go` — `Snapshot`, `advanceOrSchedule`](../backend/internal/app/background.go), [`game-api.test.ts` — `loads background progress without triggering another bot action`](../src/lib/game-api.test.ts).

10. **Vì sao phải có projection thay vì serialize GameState rồi ẩn UI?**
    GameState chứa `Secrets` của tất cả tác nhân; projection chỉ dựng các trường công khai và player word. Nếu ván hoàn tất bình thường mới dựng result reveal; nếu player bị loại thì trả response tối thiểu.
    **Nguồn:** [`game/types.go` — `GameState`, `ActorSecret`](../backend/internal/game/types.go), [`ProjectGame`](../backend/internal/httpapi/projection.go), [`TestProjectGameOmitsWinnerWhenMainPlayerIsEliminated`](../backend/internal/httpapi/projection_test.go).

### AI và độ tin cậy

11. **Làm sao đảm bảo bot không nhận vai hoặc secret của người khác?**
    Input type không có field Role/Secrets/GameState; `botInput` lookup đúng bot’s own secret rồi tạo phần public. Test kiểm tra input ghi bởi fake và cấm những field private.
    **Nguồn:** [`ai.Input`](../backend/internal/ai/ai.go), [`botInput`](../backend/internal/app/bot_turns.go), [`TestBotInputsContainOnlyOwnSecretAndPublicGameHistory`](../backend/internal/app/game_session_test.go).

12. **Prompt có thể bị prompt injection từ clue hoặc statement không?**
    Có thể tác động suy luận. Code đặt history trong JSON user payload, system prompt đánh dấu text đó là dữ liệu không tin cậy, giới hạn enum/schema và server kiểm tra lại output. Nhưng đây không phải bảo đảm ngữ nghĩa hay chống injection tuyệt đối.
    **Nguồn:** [`gemini.go` — `untrustedHistoryRule`, `generate`, `voteSchema`](../backend/internal/ai/gemini.go), [decision 002 — giới hạn](./decisions/002-discussion-phase.md).

13. **Nếu Gemini trả một target sai thì sao?**
    Schema vote liệt kê candidate hợp lệ; adapter thử lại một lần nếu target vẫn không hợp lệ; game rule xác thực lại trước khi lưu. Nếu vẫn sai, action không được commit và lượt bot có thể retry thủ công.
    **Nguồn:** [`gemini.go` — `voteSchema`, `Vote`](../backend/internal/ai/gemini.go), [`SubmitVote`](../backend/internal/game/rules.go), [`TestGeminiRetriesInvalidVoteTargetOnce`](../backend/internal/ai/gemini_test.go), [`TestBotVoteFailureAndInvalidTargetCanBeRetriedWithoutSkippingTurn`](../backend/internal/app/game_session_test.go).

14. **Lỗi AI có làm game state tiến sai không?**
    Không: chỉ proposal hợp lệ mới đi qua rule và SaveGame. Worker báo lỗi; các action bot đã lưu trước đó được giữ, retry bắt đầu ở bot còn pending. Không tự skip lượt hoặc giả success.
    **Nguồn:** [`advanceBotTurns`](../backend/internal/app/bot_turns.go), [`background.go` — `advanceOrSchedule`](../backend/internal/app/background.go), [`TestBackgroundFailureIsReportedAndRetryResumesOnlyPendingBot`](../backend/internal/app/background_test.go), [`TestBotStatementFailureIsNotSavedAndRetryKeepsEarlierStatements`](../backend/internal/app/discussion_test.go).

15. **Quota 429 được xử lý thế nào? Có fallback model/fake không?**
    Provider phân loại quota nếu có structured details, pace request, chia cooldown và có một retry tối đa khi delay ≤30 giây. Cooldown dài/repeated sẽ pause; server trả lỗi an toàn cùng Retry-After khi có. Không chuyển model/provider và không fake response.
    **Nguồn:** [`rateLimited`, `generate`, `readGeminiStatusFailure`](../backend/internal/ai/gemini.go), [`serviceErrorDetails`](../backend/internal/httpapi/handler.go), [`TestGeminiRepeatedRateLimitsPauseInsteadOfRetryingEveryBot`](../backend/internal/ai/gemini_test.go), [AI-BEHAVIOR-EVAL](./AI-BEHAVIOR-EVAL.md).

16. **Fake provider có thể dùng làm chế độ chơi local không?**
    Fake là scripted test double. `NewBotFromEnv` mặc định chọn fake, nhưng fake rỗng hết reply và báo lỗi; muốn chơi bot thật phải chọn Gemini và cấu hình key.
    **Nguồn:** [`NewBotFromEnv`](../backend/internal/ai/config.go), [`Fake.Describe`, `Fake.Discuss`, `Fake.Vote`](../backend/internal/ai/fake.go), [`TestNewBotFromEnvDefaultsToFake`](../backend/internal/ai/config_test.go), [`TestFakeFailsWithoutScriptOrWithCancelledContext`](../backend/internal/ai/ai_test.go).

17. **Eval v3 pass objective, vậy sao chưa kết luận prompt hiện tại tốt?**
    v3 usefulness 2.50 thấp hơn ngưỡng 4.0 nên report không pass chất lượng; “ngoại lệ” được giữ do review người dùng nhưng không bỏ ngưỡng. Code hiện chạy prompt v5, đã đạt ngưỡng tạm thời trong một lần chạy đã chấm (xem AI-BEHAVIOR-EVAL).
    **Nguồn:** [AI-BEHAVIOR-EVAL — follow-up prompt runs](./AI-BEHAVIOR-EVAL.md), [`evaluate.go` — `PromptVersion`](../backend/internal/aieval/evaluate.go), [decision 002](./decisions/002-discussion-phase.md).

### Kiểm thử, vận hành và trade-off

18. **Test nào kiểm tra bí mật thật sự ở HTTP boundary, không chỉ ở helper?**
    `TestHandlerDoesNotExposeSecretsBeforeGameEnds` gọi handler qua nhiều endpoint và kiểm tra body JSON; projection tests bao phủ cả normal-finished reveal và player-eliminated minimal result.
    **Nguồn:** [`handler_test.go`](../backend/internal/httpapi/handler_test.go), [`projection_test.go`](../backend/internal/httpapi/projection_test.go).

19. **CI có đảm bảo Gemini hoạt động và UI nhìn đúng trên trình duyệt không?**
    Không. Gemini adapter được test bằng `httptest`, CI không có live provider/eval; frontend có lint/typecheck/unit test/build nhưng không có browser E2E/visual regression trong test hiện có.
    **Nguồn:** [workflow CI](../.github/workflows/ci.yml), [`gemini_test.go`](../backend/internal/ai/gemini_test.go), [`package.json`](../package.json), [`src/lib/game-api.test.ts`](../src/lib/game-api.test.ts), [`src/lib/game-display.test.ts`](../src/lib/game-display.test.ts).

20. **Nếu mở rộng thành nhiều server replica, vấn đề lớn nhất là gì?**
    Worker/cooldown hiện là in-memory theo process; hai replica có thể không cùng nhìn thấy worker status hoặc chia sẻ pacing đúng cách, và restart không khôi phục pending work. Cần yêu cầu vận hành rõ trước khi chọn queue bền vững, khóa phân tán, idempotency và quản lý secret. Đây là đề xuất, chưa phải kiến trúc đã được duyệt.
    **Nguồn hiện trạng:** [`background.go` — `backgroundTurns`, `workers`](../backend/internal/app/background.go), [`gemini.go` — fields pacing/cooldown](../backend/internal/ai/gemini.go), [ARCHITECTURE §2 — giới hạn worker](./ARCHITECTURE.md).

## 12. Đối chiếu tài liệu với code

Danh sách dưới đây chỉ ghi những khác biệt/độ lệch đã thấy trong lần khảo sát này; code là trạng thái hiện hành.

| Chủ đề                     | Tài liệu nói gì                                                | Code hiện hành / cách hiểu đúng                                                                                                                                                                                                          |
| -------------------------- | -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Vị trí luật và AI          | README nói luật ở `src/game`, interface ở `src/ai`.            | Luật Go ở `backend/internal/game`; AI ở `backend/internal/ai`. Đây là implementation có thẩm quyền.                                                                                                                                      |
| Điều phối bot              | README ghi task 009 sẽ bổ sung orchestration, như thể chưa có. | `app/bot_turns.go` và `app/background.go` đã điều phối mô tả, thảo luận, vote và worker nền.                                                                                                                                             |
| Provider thật hay fake     | README có ghi fake là scripted test double, mặc định fake.     | Điều đó vẫn đúng; default fake rỗng không chơi tự động. Gemini chỉ được chọn bằng `AI_PROVIDER=gemini`.                                                                                                                                  |
| Prompt/evaluator           | Task 013 nói prompt v2; eval docs ghi các live run tới v3.     | Code eval hiện đặt prompt v5, evaluator v4, scenario v1, rubric v1. v4 live-evaluated không đạt; v5 live-evaluated đạt ngưỡng tạm thời (một lần chạy).                                                                                                                      |
| Recovery sau restart       | PRD/architecture nói không yêu cầu khôi phục sau restart.      | `GameState` được persist ở PostgreSQL nên có thể đọc lại nếu session/cookie còn; nhưng worker pending không tự phục hồi. Nói “state có thể còn, worker không được resume tự động”, không khẳng định toàn bộ hệ thống khôi phục trọn vẹn. |
| Link decision trong README | README trỏ tới `001-choi-voi-bot.md`.                          | File trong repo tên `docs/decisions/001-play-with-bot.md`.                                                                                                                                                                               |

**Nguồn docs:** [`README.md`](../README.md), [`docs/tasks/013-bot-clue-prompt-v2.md`](./tasks/013-bot-clue-prompt-v2.md), [`docs/AI-BEHAVIOR-EVAL.md`](./AI-BEHAVIOR-EVAL.md), [`docs/decisions/002-discussion-phase.md`](./decisions/002-discussion-phase.md), [PRD §5, §10](./PRD.md). **Nguồn code:** [`game/rules.go`](../backend/internal/game/rules.go), [`app/bot_turns.go`](../backend/internal/app/bot_turns.go), [`app/background.go`](../backend/internal/app/background.go), [`evaluate.go`](../backend/internal/aieval/evaluate.go), [`store.go`](../backend/internal/store/postgres/store.go), [`config.go`](../backend/internal/ai/config.go).
