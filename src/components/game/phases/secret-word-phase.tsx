import type { GameView } from '@/src/lib/game-api';
import { SpyIllustration } from '@/src/components/common/spy-illustration';
import { HoldWordButton } from '@/src/components/game/phases/hold-word-button';

export function SecretWordPhase({
  game,
  wordHeld,
  onWordHeldChange,
  onRemember,
}: {
  game: GameView;
  wordHeld: boolean;
  onWordHeldChange: (held: boolean) => void;
  onRemember: () => void;
}) {
  return (
    <>
      <h2>Vòng {game.round}</h2>
      <p className="m">Che màn hình, đừng để ai nhìn thấy</p>
      <SpyIllustration size={120} />
      <section className="p c secret-card">
        <p>Từ khóa của bạn</p>
        <p className="d secret-word">{wordHeld ? game.playerWord : '••••'}</p>
        <span className="secret-stamp">TUYỆT MẬT</span>
      </section>
      <HoldWordButton held={wordHeld} onHeldChange={onWordHeldChange} />
      <p className="m">Bạn không biết mình có phải gián điệp hay không.</p>
      <div className="bottom-actions">
        <button className="b" onClick={onRemember} type="button">
          Tôi đã nhớ
        </button>
      </div>
    </>
  );
}
