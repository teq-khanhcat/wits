import { afterEach, describe, expect, it, vi } from 'vitest';
import { continueTieBreak, GameApiError, getGame, startGame } from '@/src/lib/game-api';

afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

describe('game API client', () => {
  it('loads background progress without triggering another bot action', async () => {
    vi.stubEnv('NEXT_PUBLIC_GAME_API_URL', 'http://localhost:8080');
    const view = { phase: 'describing', botTurn: { running: true } };
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValue(new Response(JSON.stringify(view)));
    vi.stubGlobal('fetch', fetchMock);
    await expect(getGame()).resolves.toEqual(view);
    expect(fetchMock.mock.calls[0]?.[0]).toHaveProperty(
      'href',
      'http://localhost:8080/api/game',
    );
    expect(fetchMock.mock.calls[0]?.[1]?.method).toBeUndefined();
  });

  it('cancels a stale progress request when the screen changes', async () => {
    vi.stubEnv('NEXT_PUBLIC_GAME_API_URL', 'http://localhost:8080');
    const controller = new AbortController();
    const fetchMock = vi.fn<typeof fetch>().mockImplementation(
      (_url, init) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener(
            'abort',
            () => {
              reject(new DOMException('aborted', 'AbortError'));
            },
            { once: true },
          );
        }),
    );
    vi.stubGlobal('fetch', fetchMock);
    const request = getGame(controller.signal);
    controller.abort();
    await expect(request).rejects.toMatchObject({ name: 'AbortError' });
  });

  it('starts a game using the anonymous-cookie API contract', async () => {
    vi.stubEnv('NEXT_PUBLIC_GAME_API_URL', 'http://localhost:8080');
    const gameView = { phase: 'describing' };
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(JSON.stringify(gameView), {
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await expect(startGame('Mai')).resolves.toEqual(gameView);
    const requestedUrl = fetchMock.mock.calls[0]?.[0];
    expect(requestedUrl).toBeInstanceOf(URL);
    expect(requestedUrl).toHaveProperty(
      'href',
      'http://localhost:8080/api/game',
    );
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: '{"playerName":"Mai"}',
      credentials: 'include',
      cache: 'no-store',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
    });
  });

  it('preserves structured API errors for the UI', async () => {
    vi.stubEnv('NEXT_PUBLIC_GAME_API_URL', 'http://localhost:8080');
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(
        JSON.stringify({
          error: { code: 'bot_unavailable', message: 'Retry the bot turn.' },
        }),
        {
          status: 503,
          headers: { 'Content-Type': 'application/json' },
        },
      ),
    );
    vi.stubGlobal('fetch', fetchMock);

    const error = await startGame('Mai').catch((cause: unknown) => cause);
    expect(error).toBeInstanceOf(GameApiError);
    expect(error).toMatchObject({
      code: 'bot_unavailable',
      message: 'Retry the bot turn.',
      status: 503,
    });
  });

  it('confirms before starting the pending tie-break', async () => {
    vi.stubEnv('NEXT_PUBLIC_GAME_API_URL', 'http://localhost:8080');
    const gameView = { phase: 'describing' };
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(JSON.stringify(gameView), {
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await expect(continueTieBreak()).resolves.toEqual(gameView);
    expect(fetchMock.mock.calls[0]?.[0]).toHaveProperty(
      'href',
      'http://localhost:8080/api/game/tiebreak/continue',
    );
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({ method: 'POST' });
  });

  it('reports a request timeout as a structured error', async () => {
    vi.stubEnv('NEXT_PUBLIC_GAME_API_URL', 'http://localhost:8080');
    vi.stubGlobal(
      'fetch',
      vi
        .fn<typeof fetch>()
        .mockRejectedValue(new DOMException('timed out', 'TimeoutError')),
    );

    await expect(startGame('Mai')).rejects.toMatchObject({
      code: 'request_timeout',
    });
  });
});
