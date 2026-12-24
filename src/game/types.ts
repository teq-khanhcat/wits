export const ACTOR_COUNT = 8;
export const MAX_TIE_BREAK_ATTEMPT = 2;

export type ActorId = string;
export type ActorRole = 'civilian' | 'spy';
export type WinningTeam = 'civilians' | 'spy';
export type GamePhase = 'describing' | 'voting' | 'roundComplete' | 'finished';
export type TieBreakAttempt = 0 | 1 | 2;

export interface Actor {
  readonly id: ActorId;
  readonly name: string;
}

export interface ActorSecret {
  readonly role: ActorRole;
  readonly word: string;
}

export interface Description {
  readonly round: number;
  readonly tieBreakAttempt: TieBreakAttempt;
  readonly actorId: ActorId;
  readonly text: string;
}

export interface Vote {
  readonly voterId: ActorId;
  readonly targetId: ActorId;
}

export interface ResolvedVoteRound {
  readonly round: number;
  readonly tieBreakAttempt: TieBreakAttempt;
  readonly votes: readonly Vote[];
  readonly tiedActorIds: readonly ActorId[];
}

export interface GameOutcome {
  readonly winner: WinningTeam;
  readonly eliminatedActorId: ActorId;
}

export interface GameState {
  readonly actors: readonly Actor[];
  readonly secrets: Readonly<Record<ActorId, ActorSecret>>;
  readonly aliveActorIds: readonly ActorId[];
  readonly eliminatedActorIds: readonly ActorId[];
  readonly phase: GamePhase;
  readonly round: number;
  readonly tieBreakAttempt: TieBreakAttempt;
  readonly tiedActorIds: readonly ActorId[];
  readonly descriptionOrder: readonly ActorId[];
  readonly descriptions: readonly Description[];
  readonly eligibleVoterIds: readonly ActorId[];
  readonly currentVotes: readonly Vote[];
  readonly resolvedVoteRounds: readonly ResolvedVoteRound[];
  readonly outcome: GameOutcome | null;
}

export type GameErrorCode =
  | 'invalid-setup'
  | 'invalid-phase'
  | 'invalid-turn-order'
  | 'not-your-turn'
  | 'actor-not-alive'
  | 'ineligible-voter'
  | 'duplicate-action'
  | 'invalid-description'
  | 'self-vote'
  | 'invalid-target'
  | 'votes-incomplete'
  | 'missing-turn-order'
  | 'missing-random-choice'
  | 'invalid-random-choice';

export interface GameError {
  readonly code: GameErrorCode;
  readonly message: string;
}

export type GameRuleResult<T> =
  | { readonly ok: true; readonly value: T }
  | { readonly ok: false; readonly error: GameError };

export interface CreateGameInput {
  readonly actors: readonly Actor[];
  readonly spyActorId: ActorId;
  readonly civilianWord: string;
  readonly spyWord: string;
  readonly descriptionOrder: readonly ActorId[];
}

export interface ResolveVoteInput {
  readonly tieBreakOrder?: readonly ActorId[];
  readonly randomEliminationChoice?: ActorId;
}
