# Quy tắc cho agent
- Đọc docs/PRD.md và docs/ARCHITECTURE.md trước khi code.
- Next.js + TypeScript cho frontend; Go cho backend. Luật chơi là hàm thuần trong `backend/internal/game`, có unit test.
- Server giữ toàn bộ trạng thái. Không gửi từ hay vai của bot xuống client.
- Mỗi bot chỉ nhận từ của mình và thông tin công khai.
- Gọi AI qua một interface chung trong `backend/internal/ai`, có bản giả để test.
- API key chỉ ở server.
- Làm từng task nhỏ. Lập kế hoạch và chờ duyệt trước khi sửa file.
- Xong task: chạy các kiểm tra frontend phù hợp (`lint`, `typecheck`, `test`, `build`) và backend (`gofmt`, `go vet`, `go test`).

## Khi được yêu cầu "start task NNN"
1. Đọc `docs/tasks/NNN-*.md` và các tài liệu mà task nhắc tới.
2. Tạo nhánh `task/NNN-ten-ngan`.
3. Trình bày kế hoạch và chờ duyệt trước khi sửa file.
4. Làm đúng phạm vi task.
5. Chạy lint, typecheck, test và build; báo kết quả thực tế, kể cả khi có lỗi.
6. Không tự merge hoặc push.

<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->
