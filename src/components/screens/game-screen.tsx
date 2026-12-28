import type { GameSession } from '../../hooks/use-game-session';
import type { GameView } from '../../lib/game-api';
import { DesktopLayout } from '../game/desktop-layout';
import { MobileLayout } from '../game/mobile-layout';
import { EliminationModal } from '../modals/elimination-modal';
import { TieNoticeModal } from '../modals/tie-notice-modal';

export function GameScreen({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  const { drafts, actions, busy, eliminatedNames } = session;
  // Identifies one description turn: a new round or tie-break attempt.
  const turnKey = `${String(game.round)}:${String(game.tieBreakAttempt)}`;
  const showSecretWord =
    game.phase === 'describing' && drafts.rememberedWordKey !== turnKey;
  const showTieNotice =
    game.availableActions.canContinueTieBreak &&
    drafts.continuedTieKey !== turnKey;

  return (
    <main className="s">
      {eliminatedNames.length > 0 && (
        <EliminationModal
          names={eliminatedNames}
          onClose={session.dismissEliminated}
        />
      )}
      {showTieNotice && (
        <TieNoticeModal
          game={game}
          onContinue={() => {
            void actions.continueTie(turnKey);
          }}
          working={busy}
        />
      )}
      <div className={`game-layout-mobile${showSecretWord ? ' c' : ''}`}>
        <MobileLayout
          game={game}
          session={session}
          showSecretWord={showSecretWord}
          onRememberWord={() => {
            drafts.setRememberedWordKey(turnKey);
          }}
        />
      </div>
      <DesktopLayout game={game} session={session} />
    </main>
  );
}
