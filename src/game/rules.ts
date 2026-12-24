import {
  ACTOR_COUNT,
  MAX_TIE_BREAK_ATTEMPT,
  type ActorId,
  type ActorSecret,
  type CreateGameInput,
  type GameErrorCode,
  type GameRuleResult,
  type GameState,
  type ResolveVoteInput,
  type ResolvedVoteRound,
  type TieBreakAttempt,
  type WinningTeam,
} from './types';

function failure<T>(code: GameErrorCode, message: string): GameRuleResult<T> {
  return { ok: false, error: { code, message } };
}

function success<T>(value: T): GameRuleResult<T> {
  return { ok: true, value };
}

function isPermutation(candidate: readonly ActorId[], expected: readonly ActorId[]): boolean {
  return (
    candidate.length === expected.length &&
    new Set(candidate).size === candidate.length &&
    candidate.every((actorId) => expected.includes(actorId))
  );
}

function currentCycleDescriptions(state: GameState) {
  return state.descriptions.filter(
    (description) =>
      description.round === state.round &&
      description.tieBreakAttempt === state.tieBreakAttempt,
  );
}

export function createGameState(input: CreateGameInput): GameRuleResult<GameState> {
  const actorIds = input.actors.map((actor) => actor.id);
  const hasValidActors =
    input.actors.length === ACTOR_COUNT &&
    actorIds.every((actorId) => actorId.trim().length > 0) &&
    new Set(actorIds).size === ACTOR_COUNT;

  if (!hasValidActors) {
    return failure(
      'invalid-setup',
      `A game must have exactly ${String(ACTOR_COUNT)} uniquely identified actors.`,
    );
  }

  if (!actorIds.includes(input.spyActorId)) {
    return failure('invalid-setup', 'The spy must be one of the game actors.');
  }

  if (
    input.civilianWord.trim().length === 0 ||
    input.spyWord.trim().length === 0 ||
    input.civilianWord === input.spyWord
  ) {
    return failure('invalid-setup', 'The civilian and spy words must be non-empty and different.');
  }

  if (!isPermutation(input.descriptionOrder, actorIds)) {
    return failure('invalid-turn-order', 'The description order must contain every actor exactly once.');
  }

  const secrets = Object.fromEntries(
    input.actors.map((actor) => [
      actor.id,
      {
        role: actor.id === input.spyActorId ? 'spy' : 'civilian',
        word: actor.id === input.spyActorId ? input.spyWord : input.civilianWord,
      } satisfies ActorSecret,
    ]),
  );

  return success({
    actors: input.actors.map((actor) => ({ ...actor })),
    secrets,
    aliveActorIds: [...actorIds],
    eliminatedActorIds: [],
    phase: 'describing',
    round: 1,
    tieBreakAttempt: 0,
    tiedActorIds: [],
    descriptionOrder: [...input.descriptionOrder],
    descriptions: [],
    eligibleVoterIds: [...actorIds],
    currentVotes: [],
    resolvedVoteRounds: [],
    outcome: null,
  });
}

export function submitDescription(
  state: GameState,
  actorId: ActorId,
  text: string,
): GameRuleResult<GameState> {
  if (state.phase !== 'describing') {
    return failure('invalid-phase', 'Descriptions are only accepted during the description phase.');
  }

  if (!state.aliveActorIds.includes(actorId)) {
    return failure('actor-not-alive', 'Only a living actor may describe.');
  }

  if (text.trim().length === 0) {
    return failure('invalid-description', 'A description must not be empty.');
  }

  const cycleDescriptions = currentCycleDescriptions(state);
  if (cycleDescriptions.some((description) => description.actorId === actorId)) {
    return failure('duplicate-action', 'This actor has already described in this phase.');
  }

  const nextActorId = state.descriptionOrder.find(
    (orderedActorId) =>
      !cycleDescriptions.some((description) => description.actorId === orderedActorId),
  );
  if (nextActorId !== actorId) {
    return failure('not-your-turn', 'Descriptions must follow the supplied turn order.');
  }

  const descriptions = [
    ...state.descriptions,
    {
      round: state.round,
      tieBreakAttempt: state.tieBreakAttempt,
      actorId,
      text: text.trim(),
    },
  ];
  const allDescriptionsSubmitted = state.descriptionOrder.every((orderedActorId) =>
    descriptions.some(
      (description) =>
        description.round === state.round &&
        description.tieBreakAttempt === state.tieBreakAttempt &&
        description.actorId === orderedActorId,
    ),
  );

  return success({
    ...state,
    descriptions,
    phase: allDescriptionsSubmitted ? 'voting' : 'describing',
  });
}

export function submitVote(
  state: GameState,
  voterId: ActorId,
  targetId: ActorId,
): GameRuleResult<GameState> {
  if (state.phase !== 'voting') {
    return failure('invalid-phase', 'Votes are only accepted during the voting phase.');
  }

  if (!state.eligibleVoterIds.includes(voterId)) {
    return failure('ineligible-voter', 'This actor is not eligible to vote in this phase.');
  }

  if (state.currentVotes.some((vote) => vote.voterId === voterId)) {
    return failure('duplicate-action', 'This actor has already voted in this phase.');
  }

  if (voterId === targetId) {
    return failure('self-vote', 'An actor cannot vote for themselves.');
  }

  if (!state.aliveActorIds.includes(targetId)) {
    return failure('invalid-target', 'A vote target must be a living actor.');
  }

  return success({
    ...state,
    currentVotes: [...state.currentVotes, { voterId, targetId }],
  });
}

function createResolvedRound(state: GameState, tiedActorIds: readonly ActorId[]): ResolvedVoteRound {
  return {
    round: state.round,
    tieBreakAttempt: state.tieBreakAttempt,
    votes: state.currentVotes.map((vote) => ({ ...vote })),
    tiedActorIds: [...tiedActorIds],
  };
}

function eliminateActor(
  state: GameState,
  eliminatedActorId: ActorId,
  resolvedVoteRound: ResolvedVoteRound,
): GameRuleResult<GameState> {
  if (!state.aliveActorIds.includes(eliminatedActorId)) {
    return failure('invalid-target', 'Only a living actor can be eliminated.');
  }

  const aliveActorIds = state.aliveActorIds.filter((actorId) => actorId !== eliminatedActorId);
  let winner: WinningTeam | null = null;

  if (state.secrets[eliminatedActorId].role === 'spy') {
    winner = 'civilians';
  } else if (
    aliveActorIds.length === 2 &&
    aliveActorIds.some((actorId) => state.secrets[actorId].role === 'spy')
  ) {
    winner = 'spy';
  }

  return success({
    ...state,
    aliveActorIds,
    eliminatedActorIds: [...state.eliminatedActorIds, eliminatedActorId],
    phase: winner === null ? 'roundComplete' : 'finished',
    tiedActorIds: [],
    currentVotes: [],
    resolvedVoteRounds: [...state.resolvedVoteRounds, resolvedVoteRound],
    outcome: winner === null ? null : { winner, eliminatedActorId },
  });
}

function eliminateRandomTieChoice(
  state: GameState,
  tiedActorIds: readonly ActorId[],
  input: ResolveVoteInput,
  resolvedVoteRound: ResolvedVoteRound,
): GameRuleResult<GameState> {
  const choice = input.randomEliminationChoice;
  if (choice === undefined) {
    return failure('missing-random-choice', 'A server-supplied random choice is required to resolve this tie.');
  }

  if (!tiedActorIds.includes(choice)) {
    return failure('invalid-random-choice', 'The random elimination choice must be one of the tied actors.');
  }

  return eliminateActor(state, choice, resolvedVoteRound);
}

export function resolveVote(
  state: GameState,
  input: ResolveVoteInput = {},
): GameRuleResult<GameState> {
  if (state.phase !== 'voting') {
    return failure('invalid-phase', 'A vote can only be resolved during the voting phase.');
  }

  if (state.currentVotes.length !== state.eligibleVoterIds.length) {
    return failure('votes-incomplete', 'Every eligible actor must submit a valid vote before resolution.');
  }

  const voteCounts = new Map<ActorId, number>();
  for (const vote of state.currentVotes) {
    voteCounts.set(vote.targetId, (voteCounts.get(vote.targetId) ?? 0) + 1);
  }

  const highestVoteCount = Math.max(...voteCounts.values());
  const leaders = state.aliveActorIds.filter(
    (actorId) => voteCounts.get(actorId) === highestVoteCount,
  );
  const resolvedVoteRound = createResolvedRound(state, leaders.length > 1 ? leaders : []);

  if (leaders.length === 1) {
    return eliminateActor(state, leaders[0], resolvedVoteRound);
  }

  const eligibleTieBreakVoters = state.aliveActorIds.filter(
    (actorId) => !leaders.includes(actorId),
  );
  if (eligibleTieBreakVoters.length === 0) {
    return eliminateRandomTieChoice(state, leaders, input, resolvedVoteRound);
  }

  if (state.tieBreakAttempt === MAX_TIE_BREAK_ATTEMPT) {
    return eliminateRandomTieChoice(state, leaders, input, resolvedVoteRound);
  }

  const nextTieBreakOrder = input.tieBreakOrder;
  if (nextTieBreakOrder === undefined) {
    return failure('missing-turn-order', 'A server-supplied order is required for tied actors to describe again.');
  }

  if (!isPermutation(nextTieBreakOrder, leaders)) {
    return failure('invalid-turn-order', 'The tie-break order must contain each tied actor exactly once.');
  }

  const nextAttempt: TieBreakAttempt = state.tieBreakAttempt === 0 ? 1 : 2;
  return success({
    ...state,
    phase: 'describing',
    tieBreakAttempt: nextAttempt,
    tiedActorIds: [...leaders],
    descriptionOrder: [...nextTieBreakOrder],
    descriptions: [...state.descriptions],
    eligibleVoterIds: eligibleTieBreakVoters,
    currentVotes: [],
    resolvedVoteRounds: [...state.resolvedVoteRounds, resolvedVoteRound],
  });
}

export function beginNextRound(
  state: GameState,
  descriptionOrder: readonly ActorId[],
): GameRuleResult<GameState> {
  if (state.phase !== 'roundComplete') {
    return failure('invalid-phase', 'A new round can only begin after the previous round is resolved.');
  }

  if (!isPermutation(descriptionOrder, state.aliveActorIds)) {
    return failure('invalid-turn-order', 'The next round order must contain every living actor exactly once.');
  }

  return success({
    ...state,
    phase: 'describing',
    round: state.round + 1,
    tieBreakAttempt: 0,
    tiedActorIds: [],
    descriptionOrder: [...descriptionOrder],
    eligibleVoterIds: [...state.aliveActorIds],
    currentVotes: [],
  });
}
