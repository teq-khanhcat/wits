import type { GameSession } from '../../../hooks/use-game-session';
import type { GameView } from '../../../lib/game-api';
import { DescriptionForm } from '../../actions/description-form';
import { ActorList } from '../../actors/actor-list';
import { ScreenHeader } from '../../common/screen-header';
import { RetryStatus } from '../retry-status';

export function DescribePhase({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  return (
    <>
      <ScreenHeader title="Mô tả" />
      <ActorList game={game} showDescriptions />
      <h2>Diễn tả từ khóa bằng vài chữ</h2>
      <RetryStatus game={game} session={session} />
      <div className="bottom-actions">
        <DescriptionForm
          description={session.drafts.description}
          disabled={session.busy}
          onChange={session.drafts.setDescription}
          onSubmit={() => {
            void session.actions.describe();
          }}
        />
      </div>
    </>
  );
}
