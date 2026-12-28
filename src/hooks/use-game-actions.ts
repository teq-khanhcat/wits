import { errorMessage, isBotFailure } from '@/src/lib/error-message';
import {
  continueTieBreak,
  getGame,
  retryBotTurn,
  skipStatement,
  submitDescription,
  submitStatement,
  submitVote,
  type GameView,
} from '@/src/lib/game-api';
import type { GameDrafts } from '@/src/hooks/use-game-drafts';

interface GameActionContext {
  drafts: GameDrafts;
  applyGameUpdate: (next: GameView) => void;
  setBusy: (busy: boolean) => void;
  setError: (message: string | null) => void;
}

export function useGameActions({
  drafts,
  applyGameUpdate,
  setBusy,
  setError,
}: GameActionContext) {
  async function submit(send: () => Promise<GameView>, clear: () => void) {
    setBusy(true);
    try {
      applyGameUpdate(await send());
      clear();
      setError(null);
      drafts.setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      if (isBotFailure(cause)) {
        try {
          applyGameUpdate(await getGame());
        } catch (loadError: unknown) {
          setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
        }
      }
    } finally {
      setBusy(false);
    }
  }

  function clearStatement() {
    drafts.setSelectedSuspect('');
    drafts.setStatement('');
  }

  async function describe() {
    await submit(
      () => submitDescription(drafts.description),
      () => {
        drafts.setDescription('');
        drafts.setSelectedVote('');
      },
    );
  }

  async function vote() {
    if (!drafts.selectedVote) {
      return;
    }
    await submit(
      () => submitVote(drafts.selectedVote),
      () => {
        drafts.setSelectedVote('');
      },
    );
  }

  async function state() {
    await submit(
      () => submitStatement(drafts.selectedSuspect, drafts.statement),
      clearStatement,
    );
  }

  async function skip() {
    await submit(skipStatement, clearStatement);
  }

  async function retry() {
    setBusy(true);
    try {
      applyGameUpdate(await retryBotTurn());
      setError(null);
      drafts.setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
    } finally {
      setBusy(false);
    }
  }

  async function continueTie(tieKey: string) {
    drafts.setContinuedTieKey(tieKey);
    setBusy(true);
    setError(null);
    try {
      applyGameUpdate(await continueTieBreak());
      drafts.setDescription('');
      drafts.setSelectedVote('');
      drafts.setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      try {
        const current = await getGame();
        applyGameUpdate(current);
        if (current.availableActions.canContinueTieBreak) {
          drafts.setContinuedTieKey('');
        }
      } catch (loadError: unknown) {
        drafts.setContinuedTieKey('');
        setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
      }
    } finally {
      setBusy(false);
    }
  }

  return { describe, vote, state, skip, retry, continueTie };
}
