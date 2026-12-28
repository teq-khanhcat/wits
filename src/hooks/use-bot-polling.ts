import { useEffect } from 'react';
import { errorMessage } from '@/src/lib/error-message';
import { getGame, type GameView } from '@/src/lib/game-api';

export function useBotPolling(
  enabled: boolean,
  onUpdate: (next: GameView) => void,
  onError: (message: string | null) => void,
) {
  useEffect(() => {
    if (!enabled) {
      return;
    }
    let active = true;
    let timer: ReturnType<typeof setTimeout>;
    const controller = new AbortController();
    async function poll() {
      try {
        const next = await getGame(controller.signal);
        if (active) {
          onUpdate(next);
          onError(null);
        }
      } catch (cause: unknown) {
        if (active) {
          onError(errorMessage(cause));
        }
      } finally {
        if (active) {
          timer = setTimeout(() => {
            void poll();
          }, 1500);
        }
      }
    }
    timer = setTimeout(() => {
      void poll();
    }, 1000);
    return () => {
      active = false;
      clearTimeout(timer);
      controller.abort();
    };
  }, [enabled, onUpdate, onError]);
}
