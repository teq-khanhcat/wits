import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { RoundCompleteNotice } from '@/src/components/common/round-complete-notice';
import { DescribePhase } from '@/src/components/game/phases/describe-phase';
import { DiscussPhase } from '@/src/components/game/phases/discuss-phase';
import { SecretWordPhase } from '@/src/components/game/phases/secret-word-phase';
import { VotePhase } from '@/src/components/game/phases/vote-phase';
import { WaitingPhase } from '@/src/components/game/phases/waiting-phase';

export function MobileLayout({
  game,
  session,
  showSecretWord,
  onRememberWord,
}: {
  game: GameView;
  session: GameSession;
  showSecretWord: boolean;
  onRememberWord: () => void;
}) {
  if (game.phase === 'roundComplete') {
    return <RoundCompleteNotice />;
  }
  if (game.phase === 'tieBreakPending') {
    return (
      <div className="x c" role="status">
        Đang vào vòng phụ…
      </div>
    );
  }
  if (showSecretWord) {
    return (
      <SecretWordPhase
        game={game}
        wordHeld={session.drafts.wordHeld}
        onWordHeldChange={session.drafts.setWordHeld}
        onRemember={onRememberWord}
      />
    );
  }
  if (game.phase === 'describing' && game.availableActions.canDescribe) {
    return <DescribePhase game={game} session={session} />;
  }
  if (game.phase === 'discussing') {
    return <DiscussPhase game={game} session={session} />;
  }
  if (game.phase === 'voting' && game.availableActions.canVote) {
    return <VotePhase game={game} session={session} />;
  }
  return <WaitingPhase game={game} session={session} />;
}
