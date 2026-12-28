import type { GameSession } from '../../../hooks/use-game-session';
import type { GameView } from '../../../lib/game-api';
import { ActorList } from '../../actors/actor-list';
import { StatementList } from '../../actors/statement-list';
import { ScreenHeader } from '../../common/screen-header';
import { RetryStatus } from '../retry-status';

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
