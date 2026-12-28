import type { GameSession } from '../../../hooks/use-game-session';
import type { GameView } from '../../../lib/game-api';
import { BOT_WAIT_MESSAGE } from '../../../lib/messages';
import { ConfirmVoteButton } from '../../actions/confirm-vote-button';
import { VoteOptions } from '../../actions/vote-options';
import { ActorList } from '../../actors/actor-list';
import { StatementList } from '../../actors/statement-list';
import { PendingStatus } from '../../common/pending-status';
import { ScreenHeader } from '../../common/screen-header';
import { RetryStatus } from '../retry-status';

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
