import type { GameView } from '@/src/lib/game-api';

export function isSafeTieBreakActor(
  game: Pick<GameView, 'tiedActorIds'>,
  actorId: string,
): boolean {
  return game.tiedActorIds.length > 0 && !game.tiedActorIds.includes(actorId);
}
