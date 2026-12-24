# Quy tắc cho agent
- Đọc docs/PRD.md và docs/ARCHITECTURE.md trước khi code.
- Next.js + TypeScript. Luật chơi là hàm thuần trong src/game, có unit test.
- Server giữ toàn bộ trạng thái. Không gửi từ hay vai của bot xuống client.
- Mỗi bot chỉ nhận từ của mình và thông tin công khai.
- Gọi AI qua một interface chung trong src/ai, có bản giả để test.
- API key chỉ ở server.
- Làm từng task nhỏ. Lập kế hoạch và chờ duyệt trước khi sửa file.
- Xong task: chạy lint, typecheck, test.
