# UI spec: phải giống docs/design

## Thứ tự ưu tiên
1. Mục "Khác với thiết kế" (luật sản phẩm).
2. CSS, SVG và cấu trúc trong file này.
3. Ảnh PNG / HTML trong docs/design để đối chiếu.
Không tự đổi màu, font, khoảng cách, bo góc, thứ tự phần tử. Không thêm thư viện UI, icon, gradient hay hiệu ứng ngoài file này.

## Font
Google Fonts, có subset vietnamese: Oswald 600 (h1, h2, .d), Be Vietnam Pro 400/600 (còn lại).

## CSS gốc (chép nguyên, không quy đổi sang giá trị "gần đúng")
```css
body{margin:0;background:#100e0f}a{color:#e0898c}a:hover{color:#fff}
.s{width:390px;height:844px;box-sizing:border-box;padding:32px 26px;display:flex;flex-direction:column;gap:14px;background:radial-gradient(ellipse at 50% 0,#3a1216,#100e0f 62%);color:#ede6e3;font-family:'Be Vietnam Pro',sans-serif}
h1,h2,p{margin:0}h1,h2,.d{font-family:Oswald,sans-serif;font-weight:600;line-height:1.35}h1{font-size:40px}h2{font-size:24px}
.m{color:#aea3a3;font-size:14px}.c{text-align:center}.r{display:flex;gap:10px;align-items:center;justify-content:space-between}
.b{min-height:52px;border:1px solid #9e2a2f;border-radius:10px;background:#9e2a2f;color:#fff;font:600 16px 'Be Vietnam Pro',sans-serif}
.o{background:transparent;color:#ede6e3;border-color:#5a4446}
input{min-height:48px;box-sizing:border-box;width:100%;border-radius:10px;border:1px solid #5a4446;background:#1a1617;color:#ede6e3;padding:0 14px;font-size:16px}
.x{background:#1a1617;border:1px solid #2e2627;border-radius:10px;padding:10px 14px;animation:in .7s ease-out backwards}
.a{width:36px;height:36px;border-radius:50%;display:grid;place-items:center;flex:none;background:#3a1d20;font-weight:600}
.g{display:grid;grid-template-columns:1fr 1fr 1fr;gap:10px}
.p{background:linear-gradient(#7d1f25,#54141a);color:#fff;padding:28px 20px;border:1px solid #b9686c;border-radius:18px;animation:flip .9s ease-out backwards}
.spin{transform-origin:100px 100px;animation:spin 60s linear infinite}.blink{animation:blink 5s infinite}
@keyframes spin{to{transform:rotate(360deg)}}@keyframes blink{46%,54%{opacity:1}50%{opacity:0}}
@keyframes in{from{opacity:0;transform:translateY(8px)}}@keyframes flip{from{transform:perspective(800px) rotateY(90deg)}}@keyframes slam{from{opacity:0}}
@media(prefers-reduced-motion:reduce){*{animation:none!important}}
```
Trên app thật: .s dùng width:100%; max-width:390px; margin:auto; min-height:100dvh; height:auto. Nội dung dài thì cuộn dọc, không cuộn ngang.

## Hình điệp viên (dùng đúng SVG này, chỉ đổi width/height)
```svg
<svg role="img" aria-label="Điệp viên bóng đen trong tâm ngắm" width="210" height="210" viewBox="0 0 200 200" style="flex:none;margin:0 auto;">
<g class="spin" fill="none" stroke="#b5484d">
<circle cx="100" cy="100" r="95" stroke-width="3" stroke-dasharray="34 10 6 10">
</circle>
<path d="M100 0v22M100 178v22M0 100h22M178 100h22" stroke-width="5">
</path>
</g>
<circle cx="100" cy="100" r="76" fill="#6e1d22">
</circle>
<path d="M34 160Q48 122 82 118L100 148L118 118Q152 122 166 160Q140 178 100 178T34 160Z" fill="#0c0a0b">
</path>
<path d="M82 118L72 154L100 148L128 154L118 118" fill="none" stroke="#fff" stroke-width="3">
</path>
<ellipse cx="100" cy="98" rx="30" ry="34" fill="#0c0a0b">
</ellipse>
<path d="M66 76Q66 30 88 36L100 43L112 36Q134 30 134 76Z M38 80Q100 58 162 80Q100 98 38 80Z" fill="#0c0a0b">
</path>
<path d="M67 70Q100 62 133 70" stroke="#b5484d" stroke-width="6" fill="none">
</path>
<path class="blink" d="M76 98L95 104L80 109ZM124 98L105 104L120 109Z" fill="#fff">
</path>
<path d="M100 150l-7 8l7 20l7-20Z" fill="#b5484d">
</path>
</svg>
```

## Màn hình mobile (thứ tự từ trên xuống; class trong ngoặc)
**1. Trang chủ** (.s .c)
- SVG 210px, giữa.
- h1 40px, 2 dòng: "Ai là / gián điệp?"
- (.m) "Một người trong nhóm nhận từ khóa khác. Tìm ra họ."
- label (.m) "Tên của bạn", input "Nhập biệt danh", button (.b) "Bắt đầu chơi".
- Link "Xem luật chơi" đẩy xuống đáy (margin-top:auto).

**2. Phòng chờ** (.s)
- Hàng (.r): SVG 76px, h2 "Phòng chờ", (.m) số người.
- Mỗi người một hàng (.x .r): avatar (.a) chữ cái đầu, tên đậm flex:1, trạng thái hoặc tính cách (.m) bên phải.
- Hàng (.x .r): "Số gián điệp" và "4".
- Nút (.b) "Bắt đầu chơi" ở đáy.

**3. Nhận từ khóa** (.s .c)
- h2 "Vòng N", (.m) "Che màn hình, đừng để ai nhìn thấy".
- SVG 120px.
- Thẻ (.p): margin 0 0 12px; height 320px; flex dọc, canh giữa, gap 20px. Gồm "Từ khóa của bạn", từ (.d 44px), tem "TUYỆT MẬT" (border 3px #fff, radius 8px, padding 6px, 700, rotate -6deg, animation slam .5s 1s backwards).
- Nút (.b .o) "Nhấn giữ để xem từ": từ chỉ hiện khi đang giữ (chuột, chạm, phím).
- (.m) "Bạn không biết mình có phải gián điệp hay không."
- Nút (.b) "Tôi đã nhớ" ở đáy.

**4. Bỏ phiếu** (.s)
- Hàng (.r): SVG 76px, h2 "Bỏ phiếu".
- Mỗi người còn chơi một hàng (.x .r): avatar, tên, mô tả trong “ ” (.m).
- "Ai là gián điệp?"
- Lưới (.g) 3 cột, nút (.b .o) min-height 64px, mỗi người một nút.
- Nút (.b) "Xác nhận phiếu bầu" ở đáy.

**5. Kết quả** (.s .c)
- h1 màu #b5484d, margin-top 4px, 2 dòng: "Gián điệp / bị lộ!"
- Thẻ (.p): SVG 100px, tên (.d 28px), "★ x/y phiếu ★" đậm.
- Hàng (.r) 2 ô (.x, flex:1): "Dân thường" + từ và danh sách bốn dân; "Gián điệp" + từ và danh sách bốn gián điệp.
- Nút (.b) "Chơi ván mới", nút (.b .o) "Về trang chủ" ở đáy.

## Desktop (tham chiếu 1280px)
- Khung (.s) width 100%, height auto, min-height 800px, padding 32px.
- Header (.r, wrap): [SVG 90px + h1 "Ai là gián điệp?"], (.m) "Vòng N".
- Thân: flex wrap, gap 24px; mỗi cột flex dọc gap 12px.
  - Trái, flex 1 1 240px: h2 "Người chơi", các hàng người chơi.
  - Giữa, flex 2 1 320px: thẻ (.p .c) "Từ khóa của bạn" + từ 40px; h2 "Mô tả"; danh sách mô tả; input "Mô tả từ khóa bằng vài chữ" + nút "Gửi" (padding 0 24px).
  - Phải, flex 1 1 300px: h2 "Bỏ phiếu", lưới 3 cột, nút "Xác nhận phiếu bầu".

## Khác với thiết kế
- Chơi 1 người với bot: không có mã phòng, QR, mời bạn bè.
- Không có đồng hồ đếm ngược, điểm số, ô trò chuyện.
- Số người, tên, từ trong ảnh là dữ liệu mẫu: lấy từ API, không hardcode.

## Trạng thái thiết kế chưa vẽ (dùng lại class có sẵn)
- Lượt mô tả trên mobile: bố cục màn Bỏ phiếu, thay lưới bằng input + nút "Gửi" ở đáy.
- Bot đang trả lời: hàng (.x) báo đang xử lý lần lượt theo hạn mức miễn phí, có thể mất vài phút và ván tự cập nhật. Mô tả đã lưu xuất hiện dần qua polling; không hiện nút "Thử lại" khi worker còn chạy và không khóa toàn màn hình trong suốt thời gian chờ.
- Lỗi AI: hàng (.x) với thông báo và nút (.b .o) "Thử lại".
- Đã chọn người bỏ phiếu: nút đó bỏ class .o, có aria-pressed="true".
- Nút vô hiệu: opacity .5.
- Hòa phiếu: ngay sau khi hòa được xác định, modal phủ giữa màn hình liệt kê nhóm hòa, nói rõ họ sẽ mô tả lại rồi người an toàn bỏ phiếu giữa nhóm hòa, nút "Vào vòng phụ". Modal đóng khi người chơi xác nhận; giãn dòng nội dung (line-height 1.65) và cách đều các mục 22px.
- Vòng phụ hòa phiếu: giữ danh sách người còn chơi; chỉ hiển thị mô tả mới nhất của những người hòa và phải mô tả lại. Người an toàn vẫn hiện trong danh sách nhưng thay mô tả cũ bằng "An toàn" và không có viền; người nguy hiểm có viền. Trên bảng vote, người an toàn vẫn hiện nhưng nút bị vô hiệu; chỉ người trong nhóm hòa được bỏ phiếu vào.
- Gián điệp thắng: h1 "Gián điệp / chiến thắng!".
- Thảo luận (không phải ô trò chuyện: mỗi người một phát biểu mỗi vòng): mobile dùng bố cục màn Bỏ phiếu với h2 "Thảo luận"; mỗi phát biểu một hàng (.x): tên đậm, dòng (.m) "Nghi <tên>: <nội dung>". Đến lượt người chơi: ở đáy có "Bạn nghi ai?", lưới (.g) chọn người, input tối đa 150 ký tự, nút (.b) "Gửi" và nút (.b .o) "Bỏ qua". Màn Bỏ phiếu vẫn hiện các phát biểu của vòng. Desktop đặt phát biểu và form ở cột giữa, dưới danh sách mô tả.

## Xong khi
- Chụp ảnh từng màn ở 390x844 và desktop 1280x860, đặt cạnh ảnh trong docs/design, liệt kê mọi điểm lệch rồi sửa.
- Rộng 360px không cuộn ngang.
- Tắt animation khi prefers-reduced-motion.
