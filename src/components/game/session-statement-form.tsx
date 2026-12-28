import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { StatementForm } from '@/src/components/actions/statement-form';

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
