import type { GameSession } from '@/src/hooks/use-game-session';
import type { GameView } from '@/src/lib/game-api';
import { ActorList } from '@/src/components/actors/actor-list';
import { RoundCompleteNotice } from '@/src/components/common/round-complete-notice';
import { SpyIllustration } from '@/src/components/common/spy-illustration';
import { DesktopMainColumn } from '@/src/components/game/desktop-main-column';
import { DesktopVotesColumn } from '@/src/components/game/desktop-votes-column';

export function DesktopLayout({
  game,
  session,
}: {
  game: GameView;
  session: GameSession;
}) {
  return (
    <div className="game-layout-desktop">
      <header className="r desktop-header">
        <div className="desktop-brand">
          <SpyIllustration size={90} />
          <h1>Ai là gián điệp?</h1>
        </div>
        <span className="m">Vòng {game.round}</span>
      </header>
      {game.phase === 'roundComplete' && <RoundCompleteNotice />}
      <div className="game-columns">
        <section className="game-column people-column">
          <h2>Người chơi</h2>
          <ActorList game={game} showDescriptions={false} />
        </section>
        <DesktopMainColumn game={game} session={session} />
        <DesktopVotesColumn game={game} session={session} />
      </div>
    </div>
  );
}
