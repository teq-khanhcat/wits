import type { GameSession } from '../../hooks/use-game-session';
import type { GameView } from '../../lib/game-api';
import { ActorList } from '../actors/actor-list';
import { RoundCompleteNotice } from '../common/round-complete-notice';
import { SpyIllustration } from '../common/spy-illustration';
import { DesktopMainColumn } from './desktop-main-column';
import { DesktopVotesColumn } from './desktop-votes-column';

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
