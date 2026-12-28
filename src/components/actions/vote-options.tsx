import { actorName } from '@/src/lib/actors';
import type { GameView } from '@/src/lib/game-api';
import { isSafeTieBreakActor } from '@/src/lib/game-display';

export function VoteOptions({
  game,
  selectedVote,
  onSelect,
}: {
  game: GameView;
  selectedVote: string;
  onSelect: (actorId: string) => void;
}) {
  return (
    <div className="g vote-grid">
      {game.availableActions.voteTargets.map((actorId) => (
        <button
          aria-pressed={selectedVote === actorId}
          className={
            selectedVote === actorId ? 'b vote-option' : 'b o vote-option'
          }
          disabled={isSafeTieBreakActor(game, actorId)}
          key={actorId}
          onClick={() => {
            onSelect(actorId);
          }}
          type="button"
        >
          {actorName(game, actorId)}
        </button>
      ))}
    </div>
  );
}
