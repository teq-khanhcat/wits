import { latestRoundDescriptions } from '@/src/lib/actors';
import type { GameView } from '@/src/lib/game-api';
import { isSafeTieBreakActor } from '@/src/lib/game-display';
import { ActorRow } from '@/src/components/actors/actor-row';

export function DescriptionList({ game }: { game: GameView }) {
  const descriptions = latestRoundDescriptions(game);
  return (
    <ul className="description-list">
      {game.actors
        .filter((actor) => actor.alive)
        .map((actor) => {
          const description = descriptions.get(actor.id)?.text;
          return (
            <ActorRow
              detail={description ? `“${description}”` : 'Chưa mô tả'}
              key={actor.id}
              name={actor.name}
              safe={isSafeTieBreakActor(game, actor.id)}
            />
          );
        })}
    </ul>
  );
}
