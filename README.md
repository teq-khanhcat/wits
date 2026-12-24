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

CI chạy `lint`, `typecheck`, `test` và `build` cho mỗi pull request và lần push lên `main`.

Xem [PRD](./docs/PRD.md) và [kiến trúc](./docs/ARCHITECTURE.md) trước khi bắt đầu triển khai.
