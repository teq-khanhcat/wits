import { describe, expect, it } from 'vitest';
import { isSafeTieBreakActor } from '@/src/lib/game-display';
import type { GameView } from '@/src/lib/game-api';

const gameView = (tiedActorIds: string[]): Pick<GameView, 'tiedActorIds'> => ({
  tiedActorIds,
});

describe('tie-break actor display', () => {
  it('does not mark actors safe outside a tie-break', () => {
    expect(isSafeTieBreakActor(gameView([]), 'bot-3')).toBe(false);
  });

  it('marks only actors outside the tied group as safe', () => {
    const game = gameView(['bot-1', 'bot-2']);

    expect(isSafeTieBreakActor(game, 'bot-1')).toBe(false);
    expect(isSafeTieBreakActor(game, 'bot-2')).toBe(false);
    expect(isSafeTieBreakActor(game, 'bot-3')).toBe(true);
  });
});
