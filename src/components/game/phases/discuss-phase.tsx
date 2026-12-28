import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { ActorList } from '@/src/components/actors/actor-list';
import { StatementList } from '@/src/components/actors/statement-list';
import { ScreenHeader } from '@/src/components/common/screen-header';
import { RetryStatus } from '@/src/components/game/retry-status';
import { SessionStatementForm } from '@/src/components/game/session-statement-form';

export function DiscussPhase({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  return (
    <>
      <ScreenHeader title="Thảo luận" />
      <ActorList game={game} showDescriptions />
      <StatementList game={game} />
      <RetryStatus game={game} session={session} />
      {game.availableActions.canDiscuss && (
        <div className="bottom-actions">
          <SessionStatementForm game={game} session={session} />
        </div>
      )}
    </>
  );
}
