import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { DescriptionForm } from '@/src/components/actions/description-form';
import { DescriptionList } from '@/src/components/actors/description-list';
import { StatementList } from '@/src/components/actors/statement-list';
import { RetryStatus } from '@/src/components/game/retry-status';
import { SessionStatementForm } from '@/src/components/game/session-statement-form';

export function DesktopMainColumn({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  return (
    <section className="game-column main-column">
      <div className="p c desktop-secret">
        <p>Từ khóa của bạn</p>
        <p className="d">{game.playerWord}</p>
      </div>
      <h2>Mô tả</h2>
      <DescriptionList game={game} />
      {(game.phase === 'discussing' || game.phase === 'voting') && (
        <>
          <h2>Thảo luận</h2>
          <StatementList game={game} />
        </>
      )}
      {game.availableActions.canDiscuss && (
        <SessionStatementForm game={game} session={session} />
      )}
      {game.phase === 'describing' && game.availableActions.canDescribe ? (
        <DescriptionForm
          description={session.drafts.description}
          disabled={session.busy}
          desktop
          onChange={session.drafts.setDescription}
          onSubmit={() => {
            void session.actions.describe();
          }}
        />
      ) : game.phase === 'tieBreakPending' ? (
        <p className="x" role="status">
          Đang vào vòng phụ…
        </p>
      ) : (
        <RetryStatus game={game} session={session} />
      )}
    </section>
  );
}
