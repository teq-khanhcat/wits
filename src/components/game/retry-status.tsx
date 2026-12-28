import type { ReactNode } from 'react';
import type { GameSession } from '../../hooks/use-game-session';
import type { GameView } from '../../lib/game-api';
import { BotStatus } from '../common/bot-status';

export function RetryStatus({
  game,
  session,
  fallback = null,
}: {
  game: GameView;
  session: GameSession;
  fallback?: ReactNode;
}) {
  const running = game.botTurn?.running === true;
  if (running || game.availableActions.canRetryBotTurn) {
    return (
      <BotStatus
        message={session.error ?? game.botTurn?.error?.message ?? null}
        onRetry={() => {
          void session.actions.retry();
        }}
        working={session.busy}
        running={running}
      />
    );
  }
  return session.error ? (
    <p className="x" role="alert">
      {session.error}
    </p>
  ) : (
    fallback
  );
}
