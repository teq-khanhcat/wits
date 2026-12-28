import { actorName } from '@/src/lib/actors';
import type { GameView } from '@/src/lib/game-api';

export function TieNoticeModal({
  game,
  onContinue,
  working,
}: {
  game: GameView;
  onContinue: () => void;
  working: boolean;
}) {
  return (
    <div className="pending-overlay">
      <section
        aria-labelledby="tie-notice-title"
        aria-modal="true"
        className="elimination-card tie-notice-card"
        role="alertdialog"
      >
        <p className="elimination-label">Vòng phụ sắp bắt đầu</p>
        <h2 id="tie-notice-title">Hòa phiếu, không ai bị loại</h2>
        <p className="tie-notice-names">
          {game.tiedActorIds.map((id) => actorName(game, id)).join(', ')}
        </p>
        <p className="m">
          Nhóm hòa sẽ mô tả lại. Sau đó, những người an toàn bỏ phiếu phụ giữa
          nhóm này.
        </p>
        <button
          className="b o"
          disabled={working}
          onClick={onContinue}
          type="button"
        >
          {working ? 'Đang vào vòng phụ…' : 'Vào vòng phụ'}
        </button>
      </section>
    </div>
  );
}
