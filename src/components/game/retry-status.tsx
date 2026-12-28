import type { ReactNode } from 'react';
import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { BotStatus } from '@/src/components/common/bot-status';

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
