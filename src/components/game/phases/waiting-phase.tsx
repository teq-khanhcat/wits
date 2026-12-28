import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { ActorList } from '@/src/components/actors/actor-list';
import { StatementList } from '@/src/components/actors/statement-list';
import { ScreenHeader } from '@/src/components/common/screen-header';
import { RetryStatus } from '@/src/components/game/retry-status';

export function WaitingPhase({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  const voting = game.phase === 'voting';
  return (
    <>
      <ScreenHeader title={voting ? 'Bỏ phiếu' : 'Mô tả'} />
      {voting && (
        <>
          <ActorList game={game} showDescriptions />
          <StatementList game={game} />
        </>
      )}
      <RetryStatus
        game={game}
        session={session}
        fallback={<div className="x r">Đang chờ lượt của bạn…</div>}
      />
    </>
  );
}
