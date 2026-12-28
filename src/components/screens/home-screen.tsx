import { SpyIllustration } from '@/src/components/common/spy-illustration';

export function HomeScreen({
  playerName,
  busy,
  error,
  onNameChange,
  onStart,
}: {
  playerName: string;
  busy: boolean;
  error: string | null;
  onNameChange: (name: string) => void;
  onStart: () => void;
}) {
  return (
    <main className="s c">
      <div className="home-content">
        <SpyIllustration size={210} />
        <h1>
          Ai là
          <br />
          gián điệp?
        </h1>
        <p className="m">Một người trong nhóm nhận từ khóa khác. Tìm ra họ.</p>
        <form
          className="home-form"
          onSubmit={(event) => {
            event.preventDefault();
            if (playerName.trim()) {
              onStart();
            }
          }}
        >
          <label className="m" htmlFor="player-name">
            Tên của bạn
          </label>
          <input
            autoComplete="nickname"
            id="player-name"
            onChange={(event) => {
              onNameChange(event.currentTarget.value);
            }}
            placeholder="Nhập biệt danh"
            required
            value={playerName}
          />
          <button className="b" disabled={busy} type="submit">
            {busy ? 'Đang bắt đầu…' : 'Bắt đầu chơi'}
          </button>
        </form>
        {error && (
          <p className="x" role="alert">
            {error}
          </p>
        )}
        <details className="home-rules">
          <summary>Xem luật chơi</summary>
          <p className="m rules-copy">
            Mỗi người lần lượt mô tả từ khóa của mình, rồi nói một câu về người
            mình nghi. Sau đó, hãy bỏ phiếu tìm gián điệp. Nếu hòa, nhóm hòa mô
            tả lại và những người còn lại bỏ phiếu lần nữa. Vai trò và từ khóa
            chỉ được tiết lộ khi ván kết thúc.
          </p>
        </details>
      </div>
    </main>
  );
}
