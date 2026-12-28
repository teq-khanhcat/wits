import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { DescriptionForm } from '@/src/components/actions/description-form';
import { ActorList } from '@/src/components/actors/actor-list';
import { ScreenHeader } from '@/src/components/common/screen-header';
import { RetryStatus } from '@/src/components/game/retry-status';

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
