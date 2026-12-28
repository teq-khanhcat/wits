'use client';

import { useGameSession } from '@/src/hooks/use-game-session';
import { EliminatedScreen } from '@/src/components/screens/eliminated-screen';
import { GameScreen } from '@/src/components/screens/game-screen';
import { HomeScreen } from '@/src/components/screens/home-screen';
import { LoadingScreen } from '@/src/components/screens/loading-screen';
import { LobbyScreen } from '@/src/components/screens/lobby-screen';
import { ResultScreen } from '@/src/components/screens/result-screen';

export default function GameApp() {
  const session = useGameSession();
  const { screen, game, playerName, busy, error } = session;

  if (session.loading && !game) {
    return <LoadingScreen />;
  }

  if (screen === 'home' || !game) {
    return (
      <HomeScreen
        playerName={playerName}
        busy={busy}
        error={error}
        onNameChange={session.setPlayerName}
        onStart={() => {
          void session.startNewGame(playerName);
        }}
      />
    );
  }

  if (screen === 'lobby') {
    return <LobbyScreen game={game} session={session} />;
  }

  if (session.playerWasEliminated) {
    return (
      <EliminatedScreen
        error={error}
        busy={busy}
        onRetry={() => {
          void session.startNewGame(playerName, true);
        }}
      />
    );
  }

  if (game.phase === 'finished') {
    return (
      <ResultScreen
        game={game}
        onHome={session.resetToHome}
        onNewGame={() => {
          void session.startNewGame(playerName);
        }}
        working={busy}
      />
    );
  }

  return <GameScreen game={game} session={session} />;
}
