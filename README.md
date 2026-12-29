# Wits - Ai là gián điệp

Wits là trò chơi suy luận xã hội một người chơi cùng bảy bot (tám tác nhân mỗi ván). Mỗi tác nhân mô tả từ bí mật được phát cho mình; sau đó cả nhóm bỏ phiếu để tìm gián điệp, người nhận một từ gần nghĩa với phe còn lại.

## Phạm vi hiện tại

MVP tập trung vào một ván chơi hoàn chỉnh: bắt đầu ván, phân phối vai/từ, mô tả, bỏ phiếu và xem kết quả. Server giữ trạng thái gốc và chỉ cung cấp cho từng tác nhân thông tin họ được phép biết.

Chưa nằm trong MVP: nhiều người thật/realtime, đăng nhập và voice. Các luật hoặc chi tiết triển khai chưa được quyết định được ghi rõ trong PRD để tránh tự suy diễn trong quá trình code.

## Tài liệu dự án

- [PRD](./docs/PRD.md) — mục tiêu, luật đã xác nhận, yêu cầu chức năng, tiêu chí nghiệm thu và câu hỏi còn mở.
- [Kiến trúc](./docs/ARCHITECTURE.md) — phân lớp Next.js, ranh giới server/client, cấu trúc định hướng, bảo mật và kiểm thử.
- [Quyết định: chơi với bot](./docs/decisions/001-choi-voi-bot.md) — quyết định phạm vi một người chơi với bảy bot, không realtime.

## Nguyên tắc triển khai

- Luật trong `src/game` là hàm thuần và có unit test.
- Trạng thái ván, vai trò, từ bí mật, xác thực và phân xử thuộc server.
- Mỗi bot chỉ nhận từ của chính nó cùng thông tin công khai.
- Gọi mô hình AI qua interface chung trong `src/ai`; dùng bản giả khi kiểm thử.
- API key chỉ được đọc và sử dụng phía server.

## Kiểm tra và định dạng

Cài đặt dependencies bằng `pnpm install`, sau đó chạy `pnpm dev` để khởi động ứng dụng Next.js. Các lệnh kiểm tra:

- `pnpm lint` — kiểm tra ESLint, bao gồm các quy tắc TypeScript có kiểm tra kiểu.
- `pnpm typecheck` — kiểm tra kiểu TypeScript.
- `pnpm test` — chạy unit test bằng Vitest.
- `pnpm build` — tạo bản build production.
- `pnpm format` — định dạng mã bằng Prettier.
- `pnpm format:check` — kiểm tra định dạng mà không sửa file.

Để chạy frontend local cùng Go API, tạo `.env.local` ở thư mục gốc:

```dotenv
NEXT_PUBLIC_GAME_API_URL=http://localhost:8080
```

URL frontend và API cần dùng cùng hostname để cookie phiên `SameSite=Lax` hoạt động trong trình duyệt. Backend chỉ cho phép origin giao diện được cấu hình bằng `WEB_ORIGIN` (mặc định `http://localhost:3000`); khi triển khai, đặt biến này thành origin HTTPS chính xác của frontend.

CI chạy `lint`, `typecheck`, `test` và `build` cho mỗi pull request và lần push lên `main`.

Xem [PRD](./docs/PRD.md) và [kiến trúc](./docs/ARCHITECTURE.md) trước khi bắt đầu triển khai.

## Slide thuyết trình

Mở [presentation/index.html](./presentation/index.html) bằng trình duyệt, không cần cài đặt hay build. Dùng ← → để chuyển slide, `O` mở mục lục, `N` hiện ghi chú người nói, `F` toàn màn hình. Ghi chú hiện ngay trên màn hình đang trình chiếu. Lời trình bày đầy đủ cho từng slide ở [presentation/SCRIPT.md](./presentation/SCRIPT.md).

## Cấu hình AI backend

Backend mặc định dùng fake provider. Để chọn Gemini, đặt `AI_PROVIDER=gemini` và `AI_API_KEY` trong `.env`; model mặc định là `gemini-3.5-flash-lite`. Các biến cấu hình là `AI_PROVIDER`, `AI_API_KEY`, `AI_MODEL` và `AI_BASE_URL`. Go không tự nạp `.env`, nên cần export biến trước khi chạy lệnh backend:

```sh
AI_PROVIDER=fake
AI_API_KEY=
AI_MODEL=gemini-3.5-flash-lite
AI_BASE_URL=
```

Lưu các dòng cấu hình trên vào `.env`, rồi nạp biến vào shell:

```sh
set -a
. ./.env
set +a
```

Điểm khởi chạy `backend/cmd/api` gọi `ai.NewBotFromEnv()` để kiểm tra lựa chọn provider và phát hiện thiếu `AI_API_KEY` lúc khởi động. Chưa gọi Gemini cho lượt bot: phần điều phối sẽ được thêm trong task 009. Fake hiện là bản giả có kịch bản dành cho test, không tự sinh lượt chơi.

## Chạy Go backend local

Backend cần PostgreSQL hoạt động và một database riêng cho Wits. Trên macOS có thể cài [Postgres.app](https://postgresapp.com/), mở ứng dụng và nhấn Initialize để khởi chạy PostgreSQL. Sau đó tạo database bằng ứng dụng quản lý SQL hoặc `createdb wits` khi đã thêm công cụ PostgreSQL vào PATH theo hướng dẫn của Postgres.app.

Thêm các biến sau vào `.env` ở thư mục gốc; thay `your_local_user` bằng tài khoản PostgreSQL cục bộ của bạn:

```dotenv
DATABASE_URL=postgres://your_local_user@127.0.0.1:5432/wits?sslmode=disable
API_ADDR=127.0.0.1:8080
SESSION_COOKIE_SECURE=false
WEB_ORIGIN=http://localhost:3000
```

Nếu database yêu cầu mật khẩu, chỉ điền trong `.env` cục bộ, không gửi qua chat hoặc commit. `sslmode=disable` chỉ dành cho database local. `SESSION_COOKIE_SECURE` mặc định là `true`; đặt `false` chỉ khi chạy HTTP local.

Từ thư mục gốc repo:

```sh
set -a
. ./.env
set +a
cd backend
go run ./cmd/api
```

Server mặc định lắng nghe trên `127.0.0.1:8080`, kiểm tra kết nối database và tự áp dụng migrations hiện có trước khi nhận request; tài khoản database cần có quyền tạo/cập nhật schema. Nhấn Ctrl+C để dừng server.

Kiểm tra từ terminal khác:

```sh
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/api/game
```

`/healthz` trả `204` khi server đã khởi động. `POST /api/game` với `{"playerName":"Tên của bạn"}` tạo ván và thiết lập phiên `HttpOnly`; `GET /api/game` tiếp tục trả projection hiện tại hoặc `404` nếu phiên chưa có ván. Backend kiểm tra `Origin` theo `WEB_ORIGIN` cho các request trình duyệt.

Kiểm tra backend:

```sh
cd backend
go vet ./...
go test ./...
go build ./...
```

Test PostgreSQL được bỏ qua nếu chưa đặt `WITS_TEST_DATABASE_URL`; dùng database test riêng khi chạy chúng.
