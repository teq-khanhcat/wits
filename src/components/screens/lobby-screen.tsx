import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { ActorList } from '@/src/components/actors/actor-list';
import { ScreenHeader } from '@/src/components/common/screen-header';
import { RetryStatus } from '@/src/components/game/retry-status';

export function LobbyScreen({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  return (
    <main className="s">
      <div className="lobby-content">
        <ScreenHeader title="Phòng chờ">
          <span className="m">
            {game.actors.filter((actor) => actor.alive).length} người
          </span>
        </ScreenHeader>
        <ActorList game={game} showDescriptions={false} />
        <div className="x r">
          <strong>Số gián điệp</strong>
          <span>4</span>
        </div>
        <RetryStatus game={game} session={session} />
        <button
          className="b"
          disabled={session.busy}
          onClick={session.enterGame}
          type="button"
        >
          Bắt đầu chơi
        </button>
      </div>
    </main>
  );
}
