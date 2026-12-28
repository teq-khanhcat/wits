export type ActorView = {
  id: string;
  name: string;
  alive: boolean;
};

export type DescriptionView = {
  round: number;
  tieBreakAttempt: number;
  actorId: string;
  text: string;
};

export type StatementView = {
  round: number;
  actorId: string;
  suspectId: string;
  text: string;
};

export type VoteView = {
  voterId: string;
  targetId: string;
};

export type ResolvedVoteRoundView = {
  round: number;
  tieBreakAttempt: number;
  votes: VoteView[];
  tiedActorIds: string[];
};

export type GameResultView = {
  winner?: 'civilians' | 'spy';
  eliminatedActorId: string;
  actors: Array<ActorView & { role: 'civilian' | 'spy'; word: string }>;
};

export type GameView = {
  playerName?: string;
  round: number;
  phase:
    | 'describing'
    | 'discussing'
    | 'voting'
    | 'tieBreakPending'
    | 'roundComplete'
    | 'finished';
  tieBreakAttempt: number;
  tiedActorIds: string[];
  playerWord: string;
  actors: ActorView[];
  descriptions: DescriptionView[];
  statements: StatementView[];
  voteHistory: ResolvedVoteRoundView[];
  availableActions: {
    canDescribe: boolean;
    canDiscuss: boolean;
    suspectTargets: string[];
    canVote: boolean;
    canRetryBotTurn: boolean;
    canContinueTieBreak: boolean;
    voteTargets: string[];
  };
  result?: GameResultView;
  botTurn?: {
    running: boolean;
    error?: { code: string; message: string };
  };
};

type ErrorResponse = {
  error: {
    code: string;
    message: string;
  };
};

// Bot work runs on the server independently of these short HTTP requests.
const REQUEST_TIMEOUT_MS = 20_000;

export class GameApiError extends Error {
  constructor(
    readonly code: string,
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = 'GameApiError';
  }
}

function isErrorResponse(value: unknown): value is ErrorResponse {
  if (typeof value !== 'object' || value === null || !('error' in value)) {
    return false;
  }
  const error = value.error;
  return (
    typeof error === 'object' &&
    error !== null &&
    'code' in error &&
    typeof error.code === 'string' &&
    'message' in error &&
    typeof error.message === 'string'
  );
}

async function requestGame(
  path: string,
  init?: Pick<RequestInit, 'method' | 'body'>,
  signal?: AbortSignal,
): Promise<GameView> {
  const baseUrl = process.env.NEXT_PUBLIC_GAME_API_URL?.trim();
  if (!baseUrl) {
    throw new Error('NEXT_PUBLIC_GAME_API_URL must be configured.');
  }

  let url: URL;
  try {
    url = new URL(path, `${baseUrl.replace(/\/+$/, '')}/`);
  } catch {
    throw new Error('NEXT_PUBLIC_GAME_API_URL must be an absolute URL.');
  }

  let response: Response;
  try {
    response = await fetch(url, {
      ...init,
      signal: signal
        ? AbortSignal.any([signal, AbortSignal.timeout(REQUEST_TIMEOUT_MS)])
        : AbortSignal.timeout(REQUEST_TIMEOUT_MS),
      cache: 'no-store',
      credentials: 'include',
      headers: {
        Accept: 'application/json',
        ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      },
    });
  } catch (cause: unknown) {
    if (cause instanceof DOMException && cause.name === 'TimeoutError') {
      throw new GameApiError(
        'request_timeout',
        'The game server took too long to respond.',
        0,
      );
    }
    throw cause;
  }

  if (!response.ok) {
    let body: unknown;
    try {
      body = await response.json();
    } catch {
      throw new GameApiError(
        'invalid_response',
        'The game server returned an unreadable error.',
        response.status,
      );
    }
    if (!isErrorResponse(body)) {
      throw new GameApiError(
        'invalid_response',
        'The game server returned an unexpected error.',
        response.status,
      );
    }
    throw new GameApiError(
      body.error.code,
      body.error.message,
      response.status,
    );
  }

  try {
    return (await response.json()) as GameView;
  } catch {
    throw new GameApiError(
      'invalid_response',
      'The game server returned an unreadable response.',
      response.status,
    );
  }
}

export function getGame(signal?: AbortSignal): Promise<GameView> {
  return requestGame('/api/game', undefined, signal);
}

export function startGame(playerName: string): Promise<GameView> {
  return requestGame('/api/game', {
    method: 'POST',
    body: JSON.stringify({ playerName }),
  });
}

export function submitDescription(description: string): Promise<GameView> {
  return requestGame('/api/game/descriptions', {
    method: 'POST',
    body: JSON.stringify({ description }),
  });
}

export function submitStatement(
  suspectId: string,
  text: string,
): Promise<GameView> {
  return requestGame('/api/game/statements', {
    method: 'POST',
    body: JSON.stringify({ suspectId, text }),
  });
}

export function skipStatement(): Promise<GameView> {
  return requestGame('/api/game/statements/skip', { method: 'POST' });
}

export function submitVote(targetId: string): Promise<GameView> {
  return requestGame('/api/game/votes', {
    method: 'POST',
    body: JSON.stringify({ targetId }),
  });
}

export function retryBotTurn(): Promise<GameView> {
  return requestGame('/api/game/bots/retry', { method: 'POST' });
}

export function continueTieBreak(): Promise<GameView> {
  return requestGame('/api/game/tiebreak/continue', { method: 'POST' });
}
