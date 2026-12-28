import { actorName } from '@/src/lib/actors';
import type { GameView } from '@/src/lib/game-api';
import { BOT_WAIT_MESSAGE } from '@/src/lib/messages';
import { PendingStatus } from '@/src/components/common/pending-status';

export function StatementForm({
  game,
  suspect,
  statement,
  disabled,
  onSuspect,
  onChange,
  onSubmit,
  onSkip,
}: {
  game: GameView;
  suspect: string;
  statement: string;
  disabled: boolean;
  onSuspect: (actorId: string) => void;
  onChange: (value: string) => void;
  onSubmit: () => void;
  onSkip: () => void;
}) {
  return (
    <form
      className="action-form description-form"
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit();
      }}
    >
      <p>Bạn nghi ai?</p>
      <div className="g vote-grid">
        {game.availableActions.suspectTargets.map((actorId) => (
          <button
            aria-pressed={suspect === actorId}
            className={
              suspect === actorId ? 'b vote-option' : 'b o vote-option'
            }
            key={actorId}
            onClick={() => {
              onSuspect(actorId);
            }}
            type="button"
          >
            {actorName(game, actorId)}
          </button>
        ))}
      </div>
      <input
        aria-label="Vì sao bạn nghi người này?"
        autoComplete="off"
        maxLength={150}
        onChange={(event) => {
          onChange(event.currentTarget.value);
        }}
        placeholder="Vì sao bạn nghi người này?"
        value={statement}
      />
      <button
        className="b"
        disabled={disabled || !suspect || !statement.trim()}
        type="submit"
      >
        Gửi
      </button>
      <button
        className="b o"
        disabled={disabled}
        onClick={onSkip}
        type="button"
      >
        Bỏ qua
      </button>
      {disabled && <PendingStatus message={BOT_WAIT_MESSAGE} />}
    </form>
  );
}
