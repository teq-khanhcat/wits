import type { GameSession } from '../../hooks/use-game-session';
import type { GameView } from '../../lib/game-api';
import { BOT_WAIT_MESSAGE } from '../../lib/messages';
import { ConfirmVoteButton } from '../actions/confirm-vote-button';
import { VoteOptions } from '../actions/vote-options';
import { PendingStatus } from '../common/pending-status';

export function DesktopVotesColumn({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  const { drafts, actions, busy } = session;
  return (
    <section className="game-column votes-column">
      <h2>Bỏ phiếu</h2>
      {game.phase === 'voting' && game.availableActions.canVote ? (
        <>
          <p>Ai là gián điệp?</p>
          <VoteOptions
            game={game}
            selectedVote={drafts.selectedVote}
            onSelect={drafts.setSelectedVote}
          />
          <ConfirmVoteButton
            busy={busy}
            selectedVote={drafts.selectedVote}
            onConfirm={() => {
              void actions.vote();
            }}
          />
          {busy && <PendingStatus message={BOT_WAIT_MESSAGE} />}
        </>
      ) : game.availableActions.canRetryBotTurn ? (
        <p className="m">Đang chờ lượt bot.</p>
      ) : (
        <p className="m">Chưa đến lượt bỏ phiếu.</p>
      )}
    </section>
  );
}
