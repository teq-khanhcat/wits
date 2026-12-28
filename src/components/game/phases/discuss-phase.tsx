import type { GameSession } from '../../../hooks/use-game-session';
import type { GameView } from '../../../lib/game-api';
import { ActorList } from '../../actors/actor-list';
import { StatementList } from '../../actors/statement-list';
import { ScreenHeader } from '../../common/screen-header';
import { RetryStatus } from '../retry-status';
import { SessionStatementForm } from '../session-statement-form';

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
