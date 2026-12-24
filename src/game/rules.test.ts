import { describe, expect, it } from 'vitest';
import {
  beginNextRound,
  createGameState,
  resolveVote,
  submitDescription,
  submitVote,
} from './rules';
import type { ActorId, GameRuleResult, GameState } from './types';

const actorIds = Array.from({ length: 8 }, (_, index) => `actor-${String(index + 1)}`);
const actors = actorIds.map((id) => ({ id, name: id }));
const reversedOrder = [...actorIds].reverse();

function value<T>(result: GameRuleResult<T>): T {
  if (!result.ok) {
    throw new Error(`${result.error.code}: ${result.error.message}`);
  }

  return result.value;
}

function createGame(spyActorId: ActorId = actorIds[7]): GameState {
  return value(
    createGameState({
      actors,
      spyActorId,
      civilianWord: 'mèo',
      spyWord: 'hổ',
      descriptionOrder: reversedOrder,
    }),
  );
}

function describeAll(state: GameState): GameState {
  let nextState = state;
  for (const actorId of state.descriptionOrder) {
    nextState = value(submitDescription(nextState, actorId, `description-${actorId}`));
  }

  return nextState;
}

function castVotes(
  state: GameState,
  targets: Readonly<Partial<Record<ActorId, ActorId>>>,
): GameState {
  let nextState = state;
  for (const voterId of state.eligibleVoterIds) {
    const targetId = targets[voterId];
    if (targetId === undefined) {
      throw new Error(`Missing vote target for ${voterId}`);
    }
    nextState = value(submitVote(nextState, voterId, targetId));
  }

  return nextState;
}

function voteForAllExcept(
  state: GameState,
  targetIds: readonly ActorId[],
): GameState {
  const targets = Object.fromEntries(
    state.eligibleVoterIds.map((voterId, index) => [
      voterId,
      targetIds[index % targetIds.length],
    ]),
  );
  return castVotes(state, targets);
}

describe('game rules', () => {
  it('uses supplied turn order and keeps setup assignments explicit', () => {
    const state = createGame();

    expect(state.descriptionOrder).toEqual(reversedOrder);
    expect(state.secrets['actor-8']).toEqual({ role: 'spy', word: 'hổ' });
    expect(state.secrets['actor-1']).toEqual({ role: 'civilian', word: 'mèo' });
  });

  it('rejects invalid setup and turn orders', () => {
    expect(
      createGameState({
        actors,
        spyActorId: 'missing',
        civilianWord: 'mèo',
        spyWord: 'hổ',
        descriptionOrder: reversedOrder,
      }),
    ).toMatchObject({ ok: false, error: { code: 'invalid-setup' } });

    expect(
      createGameState({
        actors,
        spyActorId: actorIds[7],
        civilianWord: 'mèo',
        spyWord: 'hổ',
        descriptionOrder: actorIds.slice(1),
      }),
    ).toMatchObject({ ok: false, error: { code: 'invalid-turn-order' } });
  });

  it('rejects actions in the wrong phase, out of order, self-votes, and invalid targets', () => {
    const state = createGame();

    expect(submitVote(state, actorIds[0], actorIds[1])).toMatchObject({
      ok: false,
      error: { code: 'invalid-phase' },
    });
    expect(submitDescription(state, actorIds[0], 'out of order')).toMatchObject({
      ok: false,
      error: { code: 'not-your-turn' },
    });

    const votingState = describeAll(state);
    expect(submitVote(votingState, actorIds[0], actorIds[0])).toMatchObject({
      ok: false,
      error: { code: 'self-vote' },
    });
    expect(submitVote(votingState, actorIds[0], 'unknown')).toMatchObject({
      ok: false,
      error: { code: 'invalid-target' },
    });
  });

  it('eliminates exactly the unique highest-voted actor and starts the next round with supplied order', () => {
    const votingState = describeAll(createGame());
    const votes = castVotes(votingState, {
      'actor-1': 'actor-8',
      'actor-2': 'actor-8',
      'actor-3': 'actor-8',
      'actor-4': 'actor-8',
      'actor-5': 'actor-7',
      'actor-6': 'actor-7',
      'actor-7': 'actor-1',
      'actor-8': 'actor-1',
    });
    const resolved = value(resolveVote(votes));

    expect(resolved.eliminatedActorIds).toEqual(['actor-8']);
    expect(resolved.aliveActorIds).toHaveLength(7);
    expect(resolved.phase).toBe('finished');
    expect(resolved.outcome).toEqual({ winner: 'civilians', eliminatedActorId: 'actor-8' });
  });

  it('starts a tie-break description for tied actors and accepts votes only from other living actors', () => {
    const votingState = describeAll(createGame());
    const tiedVotes = castVotes(votingState, {
      'actor-1': 'actor-7',
      'actor-2': 'actor-7',
      'actor-3': 'actor-7',
      'actor-4': 'actor-8',
      'actor-5': 'actor-8',
      'actor-6': 'actor-8',
      'actor-7': 'actor-1',
      'actor-8': 'actor-2',
    });
    const tieState = value(
      resolveVote(tiedVotes, { tieBreakOrder: ['actor-8', 'actor-7'] }),
    );

    expect(tieState.phase).toBe('describing');
    expect(tieState.descriptionOrder).toEqual(['actor-8', 'actor-7']);
    expect(tieState.eligibleVoterIds).toEqual(actorIds.filter((id) => id !== 'actor-7' && id !== 'actor-8'));
    expect(submitVote(tieState, 'actor-7', 'actor-1')).toMatchObject({
      ok: false,
      error: { code: 'invalid-phase' },
    });
  });

  it('uses the second tie-break and then the supplied random choice when still tied', () => {
    let state = describeAll(createGame());
    state = castVotes(state, {
      'actor-1': 'actor-7',
      'actor-2': 'actor-7',
      'actor-3': 'actor-7',
      'actor-4': 'actor-8',
      'actor-5': 'actor-8',
      'actor-6': 'actor-8',
      'actor-7': 'actor-1',
      'actor-8': 'actor-2',
    });
    state = value(resolveVote(state, { tieBreakOrder: ['actor-7', 'actor-8'] }));

    state = describeAll(state);
    state = voteForAllExcept(state, ['actor-7', 'actor-8']);
    state = value(resolveVote(state, { tieBreakOrder: ['actor-8', 'actor-7'] }));
    expect(state.tieBreakAttempt).toBe(2);

    state = describeAll(state);
    state = voteForAllExcept(state, ['actor-7', 'actor-8']);
    expect(resolveVote(state)).toMatchObject({
      ok: false,
      error: { code: 'missing-random-choice' },
    });

    const resolved = value(resolveVote(state, { randomEliminationChoice: 'actor-7' }));
    expect(resolved.eliminatedActorIds).toEqual(['actor-7']);
    expect(resolved.aliveActorIds).toHaveLength(7);
  });

  it('uses a supplied random choice immediately when no tie-break voters remain', () => {
    const votingState = describeAll(createGame());
    const cycleTargets = Object.fromEntries(
      actorIds.map((actorId, index) => [actorId, actorIds[(index + 1) % actorIds.length]]),
    );
    const tiedVotes = castVotes(votingState, cycleTargets);

    expect(resolveVote(tiedVotes)).toMatchObject({
      ok: false,
      error: { code: 'missing-random-choice' },
    });
    const resolved = value(
      resolveVote(tiedVotes, { randomEliminationChoice: actorIds[3] }),
    );
    expect(resolved.eliminatedActorIds).toEqual([actorIds[3]]);
  });

  it('awards the spy victory when a civilian is eliminated and only two actors remain', () => {
    let state = createGame();
    for (const eliminatedActorId of actorIds.slice(0, 5)) {
      state = describeAll(state);
      const targets = Object.fromEntries(
        state.eligibleVoterIds.map((voterId) => [
          voterId,
          voterId === eliminatedActorId ? 'actor-8' : eliminatedActorId,
        ]),
      );
      state = value(resolveVote(castVotes(state, targets)));
      if (eliminatedActorId !== 'actor-5') {
        state = value(beginNextRound(state, [...state.aliveActorIds].reverse()));
      }
    }

    state = value(beginNextRound(state, [...state.aliveActorIds].reverse()));
    state = describeAll(state);
    const lastVotes = castVotes(state, {
      'actor-6': 'actor-7',
      'actor-7': 'actor-6',
      'actor-8': 'actor-6',
    });
    const resolved = value(resolveVote(lastVotes));

    expect(resolved.outcome).toEqual({ winner: 'spy', eliminatedActorId: 'actor-6' });
    expect(resolved.phase).toBe('finished');
  });

  it('does not mutate the state passed to rule functions', () => {
    const state = createGame();
    const before = JSON.stringify(state);

    submitDescription(state, reversedOrder[0], 'description');

    expect(JSON.stringify(state)).toBe(before);
  });

  it('accepts an externally supplied order for the next normal round', () => {
    const votingState = describeAll(createGame());
    const resolved = value(
      resolveVote(
        castVotes(votingState, {
          'actor-1': 'actor-7',
          'actor-2': 'actor-7',
          'actor-3': 'actor-7',
          'actor-4': 'actor-7',
          'actor-5': 'actor-8',
          'actor-6': 'actor-8',
          'actor-7': 'actor-1',
          'actor-8': 'actor-1',
        }),
      ),
    );
    const nextOrder = [...resolved.aliveActorIds].reverse();

    expect(beginNextRound(resolved, nextOrder)).toMatchObject({
      ok: true,
      value: { phase: 'describing', round: 2, descriptionOrder: nextOrder },
    });
  });
});
