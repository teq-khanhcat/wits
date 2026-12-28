import { latestRoundDescriptions } from '@/src/lib/actors';
import type { GameView } from '@/src/lib/game-api';
import { isSafeTieBreakActor } from '@/src/lib/game-display';
import { ActorRow } from '@/src/components/actors/actor-row';

export function ActorList({
  game,
  showDescriptions,
}: {
  game: GameView;
  showDescriptions: boolean;
}) {
  const descriptions = latestRoundDescriptions(game);
  return (
    <ul className="actor-list">
      {game.actors
        .filter((actor) => actor.alive)
        .map((actor) => {
          const description = descriptions.get(actor.id)?.text;
          const status = actor.id === 'player' ? 'Bạn' : 'Đang chơi';
          return (
            <ActorRow
              detail={
                showDescriptions && description ? `“${description}”` : status
              }
              key={actor.id}
              name={actor.name}
              safe={isSafeTieBreakActor(game, actor.id)}
            />
          );
        })}
    </ul>
  );
}
