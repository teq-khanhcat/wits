import type { GameSession } from '../../hooks/use-game-session';
import type { GameView } from '../../lib/game-api';
import { StatementForm } from '../actions/statement-form';

export function SessionStatementForm({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  const { drafts, actions, busy } = session;
  return (
    <StatementForm
      game={game}
      suspect={drafts.selectedSuspect}
      statement={drafts.statement}
      disabled={busy}
      onSuspect={drafts.setSelectedSuspect}
      onChange={drafts.setStatement}
      onSubmit={() => {
        void actions.state();
      }}
      onSkip={() => {
        void actions.skip();
      }}
    />
  );
}
