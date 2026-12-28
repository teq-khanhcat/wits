import type { DescriptionView, GameView } from '@/src/lib/game-api';

export function actorInitial(name: string): string {
  return name.trim().slice(0, 1).toLocaleUpperCase('vi') || '?';
}

export function actorName(game: GameView, actorId: string): string {
  return game.actors.find((actor) => actor.id === actorId)?.name ?? actorId;
}

export function latestRoundDescriptions(
  game: GameView,
): Map<string, DescriptionView> {
  const descriptions = new Map<string, DescriptionView>();
  for (const description of game.descriptions) {
    if (description.round !== game.round) {
      continue;
    }
    const current = descriptions.get(description.actorId);
    if (!current || description.tieBreakAttempt >= current.tieBreakAttempt) {
      descriptions.set(description.actorId, description);
    }
  }
  return descriptions;
}
