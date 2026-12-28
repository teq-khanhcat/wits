import { useCallback, useEffect, useRef, useState } from 'react';
import { errorMessage, isBotFailure } from '@/src/lib/error-message';
import { getGame, startGame, type GameView } from '@/src/lib/game-api';
import { useBotPolling } from '@/src/hooks/use-bot-polling';
import { useGameActions } from '@/src/hooks/use-game-actions';
import { useGameDrafts } from '@/src/hooks/use-game-drafts';
import { useRestoreGame } from '@/src/hooks/use-restore-game';

type Screen = 'home' | 'lobby' | 'game';

export function useGameSession() {
  const [screen, setScreen] = useState<Screen>('home');
  const [game, setGame] = useState<GameView | null>(null);
  const [playerName, setPlayerName] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [eliminatedNames, setEliminatedNames] = useState<string[]>([]);
  const drafts = useGameDrafts();
  const {
    setDescription,
    setSelectedVote,
    setSelectedSuspect,
    setStatement,
    setWordHeld,
    setRememberedWordKey,
    setContinuedTieKey,
  } = drafts;
  const autoStartedAfterElimination = useRef(false);
  const playerWasEliminated =
    game?.phase === 'finished' &&
    game.result !== undefined &&
    game.result.winner === undefined &&
    game.result.eliminatedActorId === 'player';

  const restoreGame = useCallback((view: GameView) => {
    setGame(view);
    setPlayerName(
      view.playerName ??
        view.actors.find((actor) => actor.id === 'player')?.name ??
        '',
    );
    setScreen('game');
  }, []);
  const loading = useRestoreGame(restoreGame, setError);

  const applyGameUpdate = useCallback(
    (next: GameView) => {
      if (game && next.phase !== 'finished') {
        const eliminated = next.actors.filter(
          (actor) =>
            !actor.alive &&
            game.actors.some(
              (before) => before.id === actor.id && before.alive,
            ),
        );
        if (eliminated.length > 0) {
          setEliminatedNames(eliminated.map((actor) => actor.name));
        }
      }
      setGame(next);
    },
    [game],
  );

  useBotPolling(
    Boolean(game?.botTurn?.running) && !busy && screen !== 'home',
    applyGameUpdate,
    setError,
  );

  const startNewGame = useCallback(
    async (name: string, enterGame = false) => {
      setBusy(true);
      setError(null);
      setWordHeld(false);
      setRememberedWordKey('');
      setContinuedTieKey('');
      setEliminatedNames([]);
      setSelectedSuspect('');
      setStatement('');
      try {
        const next = await startGame(name);
        setGame(next);
        setScreen(enterGame ? 'game' : 'lobby');
        setSelectedVote('');
        setDescription('');
      } catch (cause: unknown) {
        setError(errorMessage(cause));
        if (isBotFailure(cause)) {
          try {
            const current = await getGame();
            setGame(current);
            setScreen(
              enterGame && current.phase !== 'finished' ? 'game' : 'lobby',
            );
          } catch (loadError: unknown) {
            setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
          }
        }
      } finally {
        setBusy(false);
      }
    },
    [
      setDescription,
      setSelectedVote,
      setSelectedSuspect,
      setStatement,
      setWordHeld,
      setRememberedWordKey,
      setContinuedTieKey,
    ],
  );

  useEffect(() => {
    if (!playerWasEliminated) {
      autoStartedAfterElimination.current = false;
      return;
    }
    if (autoStartedAfterElimination.current) {
      return;
    }
    autoStartedAfterElimination.current = true;
    void startNewGame(playerName, true);
  }, [playerWasEliminated, playerName, startNewGame]);

  const actions = useGameActions({
    drafts,
    applyGameUpdate,
    setBusy,
    setError,
  });

  function dismissEliminated() {
    setEliminatedNames([]);
  }

  function enterGame() {
    setScreen('game');
    setError(null);
  }

  function resetToHome() {
    setEliminatedNames([]);
    setGame(null);
    setScreen('home');
    setError(null);
    setSelectedVote('');
    setSelectedSuspect('');
    setStatement('');
    setDescription('');
    setWordHeld(false);
  }

  return {
    screen,
    game,
    playerName,
    setPlayerName,
    error,
    busy,
    loading,
    eliminatedNames,
    dismissEliminated,
    playerWasEliminated,
    drafts,
    actions,
    startNewGame,
    enterGame,
    resetToHome,
  };
}

export type GameSession = ReturnType<typeof useGameSession>;
