import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { BOT_WAIT_MESSAGE } from '@/src/lib/messages';
import { ConfirmVoteButton } from '@/src/components/actions/confirm-vote-button';
import { VoteOptions } from '@/src/components/actions/vote-options';
import { ActorList } from '@/src/components/actors/actor-list';
import { StatementList } from '@/src/components/actors/statement-list';
import { PendingStatus } from '@/src/components/common/pending-status';
import { ScreenHeader } from '@/src/components/common/screen-header';
import { RetryStatus } from '@/src/components/game/retry-status';

export function VotePhase({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  const { drafts, actions, busy } = session;
  return (
    <>
      <ScreenHeader title="Bỏ phiếu" />
      <ActorList game={game} showDescriptions />
      <StatementList game={game} />
      <h2>Ai là gián điệp?</h2>
      <VoteOptions
        game={game}
        selectedVote={drafts.selectedVote}
        onSelect={drafts.setSelectedVote}
      />
      <div className="bottom-actions">
        <ConfirmVoteButton
          busy={busy}
          selectedVote={drafts.selectedVote}
          onConfirm={() => {
            void actions.vote();
          }}
        />
      </div>
      {busy && <PendingStatus message={BOT_WAIT_MESSAGE} />}
      <RetryStatus game={game} session={session} />
    </>
  );
}
