import { useEffect, useState } from 'react';
import { errorMessage } from '@/src/lib/error-message';
import { GameApiError, getGame, type GameView } from '@/src/lib/game-api';

/** Loads the session's existing game once; returns whether it is still loading. */
export function useRestoreGame(
  onRestore: (view: GameView) => void,
  onError: (message: string) => void,
): boolean {
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    void getGame()
      .then((view) => {
        if (active) {
          onRestore(view);
        }
      })
      .catch((cause: unknown) => {
        if (
          active &&
          !(cause instanceof GameApiError && cause.code === 'game_not_found')
        ) {
          onError(errorMessage(cause));
        }
      })
      .finally(() => {
        if (active) {
          setLoading(false);
        }
      });
    return () => {
      active = false;
    };
  }, [onRestore, onError]);

  return loading;
}
