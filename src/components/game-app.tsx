'use client';

import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type PointerEvent,
  type SubmitEvent,
} from 'react';
import {
  continueTieBreak,
  GameApiError,
  getGame,
  retryBotTurn,
  skipStatement,
  startGame,
  submitDescription,
  submitStatement,
  submitVote,
  type DescriptionView,
  type GameView,
} from '../lib/game-api';
import { isSafeTieBreakActor } from '../lib/game-display';

type Screen = 'home' | 'lobby' | 'game';

function errorMessage(error: unknown): string {
  if (error instanceof TypeError) {
    return 'Không thể kết nối máy chủ trò chơi. Vui lòng kiểm tra kết nối và thử lại.';
  }
  if (error instanceof GameApiError) {
    const messages: Record<string, string> = {
      'actor-not-alive': 'Người chơi này không còn trong ván.',
      bot_invalid_proposal: 'Bot gửi hành động không hợp lệ. Hãy thử lại.',
      bot_unavailable: 'Bot chưa thể hoàn thành lượt. Hãy thử lại.',
      bot_turn_in_progress: 'Các bot đang xử lý ván này. Vui lòng chờ.',
      'duplicate-action': 'Hành động này đã được gửi.',
      game_not_found: 'Không tìm thấy ván chơi hiện tại.',
      'ineligible-voter': 'Bạn không đủ điều kiện bỏ phiếu ở lượt này.',
      internal_error: 'Máy chủ chưa thể xử lý yêu cầu. Vui lòng thử lại.',
      'invalid-phase': 'Ván chơi đã chuyển sang giai đoạn khác.',
      'invalid-statement': 'Phát biểu phải là một dòng, tối đa 150 ký tự.',
      invalid_request: 'Thông tin gửi lên không hợp lệ.',
      request_timeout:
        'Máy chủ phản hồi quá lâu. Hãy tải lại ván chơi hoặc thử lại.',
      invalid_response: 'Máy chủ trả về phản hồi không hợp lệ.',
      no_pending_bot_turn: 'Hiện không có lượt bot nào cần thử lại.',
      'not-your-turn': 'Chưa đến lượt hành động của bạn.',
      'self-vote': 'Bạn không thể bỏ phiếu cho chính mình.',
      unsupported_media_type: 'Định dạng yêu cầu không được hỗ trợ.',
      'votes-incomplete': 'Chưa đủ phiếu để phân xử.',
    };
    return messages[error.code] ?? error.message;
  }
  return error instanceof Error
    ? error.message
    : 'Không thể hoàn tất yêu cầu. Vui lòng thử lại.';
}

function isBotFailure(error: unknown): error is GameApiError {
  return (
    error instanceof GameApiError &&
    (error.code === 'bot_unavailable' ||
      error.code === 'bot_rate_limited' ||
      error.code === 'bot_quota_exceeded' ||
      error.code === 'bot_invalid_proposal')
  );
}

function SpyIllustration({ size }: { size: number }) {
  return (
    <svg
      role="img"
      aria-label="Điệp viên bóng đen trong tâm ngắm"
      width={size}
      height={size}
      viewBox="0 0 200 200"
      style={{ flex: 'none', margin: '0 auto' }}
    >
      <g className="spin" fill="none" stroke="#b5484d">
        <circle
          cx="100"
          cy="100"
          r="95"
          strokeWidth="3"
          strokeDasharray="34 10 6 10"
        />
        <path d="M100 0v22M100 178v22M0 100h22M178 100h22" strokeWidth="5" />
      </g>
      <circle cx="100" cy="100" r="76" fill="#6e1d22" />
      <path
        d="M34 160Q48 122 82 118L100 148L118 118Q152 122 166 160Q140 178 100 178T34 160Z"
        fill="#0c0a0b"
      />
      <path
        d="M82 118L72 154L100 148L128 154L118 118"
        fill="none"
        stroke="#fff"
        strokeWidth="3"
      />
      <ellipse cx="100" cy="98" rx="30" ry="34" fill="#0c0a0b" />
      <path
        d="M66 76Q66 30 88 36L100 43L112 36Q134 30 134 76Z M38 80Q100 58 162 80Q100 98 38 80Z"
        fill="#0c0a0b"
      />
      <path
        d="M67 70Q100 62 133 70"
        stroke="#b5484d"
        strokeWidth="6"
        fill="none"
      />
      <path
        className="blink"
        d="M76 98L95 104L80 109ZM124 98L105 104L120 109Z"
        fill="#fff"
      />
      <path d="M100 150l-7 8l7 20l7-20Z" fill="#b5484d" />
    </svg>
  );
}

function actorInitial(name: string): string {
  return name.trim().slice(0, 1).toLocaleUpperCase('vi') || '?';
}

function actorName(game: GameView, actorId: string): string {
  return game.actors.find((actor) => actor.id === actorId)?.name ?? actorId;
}

function latestRoundDescriptions(game: GameView): Map<string, DescriptionView> {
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

function ActorRows({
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
          const safe = isSafeTieBreakActor(game, actor.id);
          const description = safe
            ? undefined
            : descriptions.get(actor.id)?.text;
          const status = actor.id === 'player' ? 'Bạn' : 'Đang chơi';
          return (
            <li
              className={`x r actor-row${safe ? ' actor-row-safe' : ''}`}
              key={actor.id}
            >
              <span className="a" aria-hidden="true">
                {actorInitial(actor.name)}
              </span>
              <strong className="actor-name">{actor.name}</strong>
              <span
                className={`m actor-detail${safe ? ' actor-detail-safe' : ''}`}
              >
                {safe
                  ? 'An toàn'
                  : showDescriptions && description
                    ? `“${description}”`
                    : status}
              </span>
            </li>
          );
        })}
    </ul>
  );
}

function DescriptionRows({ game }: { game: GameView }) {
  const descriptions = latestRoundDescriptions(game);
  return (
    <ul className="description-list">
      {game.actors
        .filter((actor) => actor.alive)
        .map((actor) => {
          const safe = isSafeTieBreakActor(game, actor.id);
          const description = safe
            ? undefined
            : descriptions.get(actor.id)?.text;
          return (
            <li
              className={`x r actor-row${safe ? ' actor-row-safe' : ''}`}
              key={actor.id}
            >
              <span className="a" aria-hidden="true">
                {actorInitial(actor.name)}
              </span>
              <strong className="actor-name">{actor.name}</strong>
              <span
                className={`m actor-detail${safe ? ' actor-detail-safe' : ''}`}
              >
                {safe
                  ? 'An toàn'
                  : description
                    ? `“${description}”`
                    : 'Chưa mô tả'}
              </span>
            </li>
          );
        })}
    </ul>
  );
}

function DescriptionForm({
  description,
  disabled,
  desktop = false,
  onChange,
  onSubmit,
}: {
  description: string;
  disabled: boolean;
  desktop?: boolean;
  onChange: (value: string) => void;
  onSubmit: (event: SubmitEvent<HTMLFormElement>) => void;
}) {
  return (
    <form
      className={`action-form description-form${desktop ? ' description-form-desktop' : ''}`}
      onSubmit={onSubmit}
    >
      <input
        aria-label="Mô tả từ khóa bằng vài chữ"
        autoComplete="off"
        onChange={(event) => {
          onChange(event.currentTarget.value);
        }}
        placeholder="Mô tả từ khóa bằng vài chữ"
        required
        value={description}
      />
      <button
        className="b"
        disabled={disabled || !description.trim()}
        type="submit"
      >
        {disabled ? 'Đang gửi…' : desktop ? 'Gửi' : 'Gửi mô tả'}
      </button>
      {disabled && <PendingStatus message={BOT_WAIT_MESSAGE} />}
    </form>
  );
}

function StatementRows({ game }: { game: GameView }) {
  const statements = game.statements.filter(
    (statement) => statement.round === game.round,
  );
  if (statements.length === 0) {
    return null;
  }
  return (
    <ul aria-label="Phát biểu trong vòng" className="description-list">
      {statements.map((statement) => (
        <li className="x" key={statement.actorId}>
          <strong className="actor-name">
            {actorName(game, statement.actorId)}
          </strong>
          <p className="m">
            Nghi {actorName(game, statement.suspectId)}: {statement.text}
          </p>
        </li>
      ))}
    </ul>
  );
}

function StatementForm({
  game,
  suspect,
  statement,
  disabled,
  onSuspect,
  onChange,
  onSubmit,
  onSkip,
}: {
  game: GameView;
  suspect: string;
  statement: string;
  disabled: boolean;
  onSuspect: (actorId: string) => void;
  onChange: (value: string) => void;
  onSubmit: (event: SubmitEvent<HTMLFormElement>) => void;
  onSkip: () => void;
}) {
  return (
    <form className="action-form description-form" onSubmit={onSubmit}>
      <p>Bạn nghi ai?</p>
      <div className="g vote-grid">
        {game.availableActions.suspectTargets.map((actorId) => (
          <button
            aria-pressed={suspect === actorId}
            className={
              suspect === actorId ? 'b vote-option' : 'b o vote-option'
            }
            key={actorId}
            onClick={() => {
              onSuspect(actorId);
            }}
            type="button"
          >
            {actorName(game, actorId)}
          </button>
        ))}
      </div>
      <input
        aria-label="Vì sao bạn nghi người này?"
        autoComplete="off"
        maxLength={150}
        onChange={(event) => {
          onChange(event.currentTarget.value);
        }}
        placeholder="Vì sao bạn nghi người này?"
        value={statement}
      />
      <button
        className="b"
        disabled={disabled || !suspect || !statement.trim()}
        type="submit"
      >
        Gửi
      </button>
      <button
        className="b o"
        disabled={disabled}
        onClick={onSkip}
        type="button"
      >
        Bỏ qua
      </button>
      {disabled && <PendingStatus message={BOT_WAIT_MESSAGE} />}
    </form>
  );
}

function VoteOptions({
  game,
  selectedVote,
  onSelect,
}: {
  game: GameView;
  selectedVote: string;
  onSelect: (actorId: string) => void;
}) {
  return (
    <div className="g vote-grid">
      {game.availableActions.voteTargets.map((actorId) => (
        <button
          aria-pressed={selectedVote === actorId}
          className={
            selectedVote === actorId ? 'b vote-option' : 'b o vote-option'
          }
          disabled={isSafeTieBreakActor(game, actorId)}
          key={actorId}
          onClick={() => {
            onSelect(actorId);
          }}
          type="button"
        >
          {actorName(game, actorId)}
        </button>
      ))}
    </div>
  );
}

function BotStatus({
  message,
  onRetry,
  working,
  running = false,
}: {
  message: string | null;
  onRetry: () => void;
  working: boolean;
  running?: boolean;
}) {
  return (
    <div className="x r notice" role={!running && message ? 'alert' : 'status'}>
      <p>{message ?? BOT_WAIT_MESSAGE}</p>
      {!running && (
        <button
          className="b o"
          disabled={working}
          onClick={onRetry}
          type="button"
        >
          Thử lại
        </button>
      )}
    </div>
  );
}

function PendingStatus({ message }: { message: string }) {
  return (
    <div className="pending-overlay" role="status" aria-live="polite">
      <div className="pending-card">
        <span aria-hidden="true" className="spinner" />
        <p>{message}</p>
      </div>
    </div>
  );
}

function EliminationModal({
  names,
  onClose,
}: {
  names: string[];
  onClose: () => void;
}) {
  return (
    <div className="pending-overlay">
      <div
        aria-labelledby="elimination-title"
        aria-modal="true"
        className="elimination-card"
        role="alertdialog"
      >
        <p className="elimination-label" id="elimination-title">
          Đã bị loại khỏi ván
        </p>
        <p className="d elimination-name">{names.join(', ')}</p>
        <p className="m">Vòng mới sắp bắt đầu với những người còn lại.</p>
        <button autoFocus className="b" onClick={onClose} type="button">
          Tiếp tục
        </button>
      </div>
    </div>
  );
}

function TieNotice({
  game,
  onContinue,
  working,
}: {
  game: GameView;
  onContinue: () => void;
  working: boolean;
}) {
  return (
    <div className="pending-overlay">
      <section
        aria-labelledby="tie-notice-title"
        aria-modal="true"
        className="elimination-card tie-notice-card"
        role="alertdialog"
      >
        <p className="elimination-label">Vòng phụ sắp bắt đầu</p>
        <h2 id="tie-notice-title">Hòa phiếu, không ai bị loại</h2>
        <p className="tie-notice-names">
          {game.tiedActorIds.map((id) => actorName(game, id)).join(', ')}
        </p>
        <p className="m">
          Nhóm hòa sẽ mô tả lại. Sau đó, những người an toàn bỏ phiếu phụ giữa
          nhóm này.
        </p>
        <button
          className="b o"
          disabled={working}
          onClick={onContinue}
          type="button"
        >
          {working ? 'Đang vào vòng phụ…' : 'Vào vòng phụ'}
        </button>
      </section>
    </div>
  );
}

function ResultScreen({
  game,
  onHome,
  onNewGame,
  working,
}: {
  game: GameView;
  onHome: () => void;
  onNewGame: () => void;
  working: boolean;
}) {
  const result = game.result;
  if (!result) {
    return <p role="alert">Không thể tải kết quả ván chơi.</p>;
  }

  const eliminated = result.actors.find(
    (actor) => actor.id === result.eliminatedActorId,
  );
  const civilians = result.actors.filter((actor) => actor.role === 'civilian');
  const spies = result.actors.filter((actor) => actor.role === 'spy');
  const lastVoteRound = game.voteHistory.at(-1);
  const votesForEliminated =
    lastVoteRound?.votes.filter(
      (vote) => vote.targetId === result.eliminatedActorId,
    ).length ?? 0;
  const totalVotes = lastVoteRound?.votes.length ?? 0;
  const randomTieResolution =
    lastVoteRound?.tiedActorIds.includes(result.eliminatedActorId) ?? false;

  return (
    <main className="s c result-screen">
      <h1 className="result-title">
        {!result.winner ? (
          <>
            Bạn đã
            <br />
            bị loại!
          </>
        ) : result.winner === 'spy' ? (
          <>
            Gián điệp
            <br />
            chiến thắng!
          </>
        ) : (
          <>
            Gián điệp
            <br />
            bị lộ!
          </>
        )}
      </h1>
      <section className="p result-card">
        <SpyIllustration size={100} />
        <p className="d result-name">{eliminated?.name ?? 'Người chơi'}</p>
        <p className="result-votes">
          ★ {votesForEliminated}/{totalVotes} phiếu ★
        </p>
        {randomTieResolution && (
          <p>Hòa vẫn còn; server đã chọn ngẫu nhiên người bị loại.</p>
        )}
      </section>
      <div className="r result-words">
        <section className="x result-word">
          <h2>Dân thường</h2>
          <p className="d">{civilians[0]?.word ?? '—'}</p>
          <div className="result-actors">
            {civilians.map((actor) => (
              <p key={actor.id}>{actor.name} — Dân thường</p>
            ))}
          </div>
        </section>
        <section className="x result-word">
          <h2>Gián điệp</h2>
          <p className="d">{spies[0]?.word ?? '—'}</p>
          <div className="result-actors">
            {spies.map((actor) => (
              <p key={actor.id}>{actor.name} — Gián điệp</p>
            ))}
          </div>
        </section>
      </div>
      <div className="bottom-actions">
        <button
          className="b"
          disabled={working}
          onClick={onNewGame}
          type="button"
        >
          Chơi ván mới
        </button>
        <button className="b o" onClick={onHome} type="button">
          Về trang chủ
        </button>
      </div>
    </main>
  );
}

const BOT_WAIT_MESSAGE =
  'Bot đang xử lý lần lượt theo hạn mức miễn phí. Có thể cần vài phút; ván sẽ tự cập nhật.';

export default function GameApp() {
  const [screen, setScreen] = useState<Screen>('home');
  const [game, setGame] = useState<GameView | null>(null);
  const [playerName, setPlayerName] = useState('');
  const [description, setDescription] = useState('');
  const [selectedVote, setSelectedVote] = useState('');
  const [selectedSuspect, setSelectedSuspect] = useState('');
  const [statement, setStatement] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [wordHeld, setWordHeld] = useState(false);
  const [rememberedWordKey, setRememberedWordKey] = useState('');
  const [continuedTieKey, setContinuedTieKey] = useState('');
  const [eliminatedNames, setEliminatedNames] = useState<string[]>([]);
  const autoStartedAfterElimination = useRef(false);
  const playerWasEliminated =
    game?.phase === 'finished' &&
    game.result !== undefined &&
    game.result.winner === undefined &&
    game.result.eliminatedActorId === 'player';

  useEffect(() => {
    let active = true;
    void getGame()
      .then((view) => {
        if (!active) {
          return;
        }
        setGame(view);
        setPlayerName(
          view.playerName ??
            view.actors.find((actor) => actor.id === 'player')?.name ??
            '',
        );
        setScreen('game');
      })
      .catch((cause: unknown) => {
        if (
          active &&
          !(cause instanceof GameApiError && cause.code === 'game_not_found')
        ) {
          setError(errorMessage(cause));
        }
      })
      .finally(() => {
        if (active) {
          setLoading(false);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  const applyGameUpdate = useCallback(
    (next: GameView) => {
      if (game && next.phase !== 'finished') {
        const eliminated = next.actors.filter(
          (actor) =>
            !actor.alive &&
            game.actors.some(
              (before) => before.id === actor.id && before.alive,
            ),
        );
        if (eliminated.length > 0) {
          setEliminatedNames(eliminated.map((actor) => actor.name));
        }
      }
      setGame(next);
    },
    [game],
  );

  useEffect(() => {
    if (!game?.botTurn?.running || busy || screen === 'home') {
      return;
    }
    let active = true;
    let timer: ReturnType<typeof setTimeout>;
    const controller = new AbortController();
    async function poll() {
      try {
        const next = await getGame(controller.signal);
        if (active) {
          applyGameUpdate(next);
          setError(null);
        }
      } catch (cause: unknown) {
        if (active) {
          setError(errorMessage(cause));
        }
      } finally {
        if (active) {
          timer = setTimeout(() => {
            void poll();
          }, 1500);
        }
      }
    }
    timer = setTimeout(() => {
      void poll();
    }, 1000);
    return () => {
      active = false;
      clearTimeout(timer);
      controller.abort();
    };
  }, [game?.botTurn?.running, busy, screen, applyGameUpdate]);

  const startNewGame = useCallback(async (name: string, enterGame = false) => {
    setBusy(true);
    setError(null);
    setWordHeld(false);
    setRememberedWordKey('');
    setContinuedTieKey('');
    setEliminatedNames([]);
    setSelectedSuspect('');
    setStatement('');
    try {
      const next = await startGame(name);
      setGame(next);
      setScreen(enterGame ? 'game' : 'lobby');
      setSelectedVote('');
      setDescription('');
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      if (isBotFailure(cause)) {
        try {
          const current = await getGame();
          setGame(current);
          setScreen(
            enterGame && current.phase !== 'finished' ? 'game' : 'lobby',
          );
        } catch (loadError: unknown) {
          setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
        }
      }
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    if (!playerWasEliminated) {
      autoStartedAfterElimination.current = false;
      return;
    }
    if (autoStartedAfterElimination.current) {
      return;
    }
    autoStartedAfterElimination.current = true;
    void startNewGame(playerName, true);
  }, [playerWasEliminated, playerName, startNewGame]);

  async function handleStart(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!playerName.trim()) {
      return;
    }
    await startNewGame(playerName);
  }

  async function handleDescription(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    try {
      const next = await submitDescription(description);
      applyGameUpdate(next);
      setDescription('');
      setError(null);
      setSelectedVote('');
      setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      if (isBotFailure(cause)) {
        try {
          applyGameUpdate(await getGame());
        } catch (loadError: unknown) {
          setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
        }
      }
    } finally {
      setBusy(false);
    }
  }

  async function handleVote() {
    if (!selectedVote) {
      return;
    }
    setBusy(true);
    try {
      const next = await submitVote(selectedVote);
      applyGameUpdate(next);
      setSelectedVote('');
      setError(null);
      setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      if (isBotFailure(cause)) {
        try {
          applyGameUpdate(await getGame());
        } catch (loadError: unknown) {
          setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
        }
      }
    } finally {
      setBusy(false);
    }
  }

  async function handleStatement(send: () => Promise<GameView>) {
    setBusy(true);
    try {
      applyGameUpdate(await send());
      setSelectedSuspect('');
      setStatement('');
      setError(null);
      setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      if (isBotFailure(cause)) {
        try {
          applyGameUpdate(await getGame());
        } catch (loadError: unknown) {
          setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
        }
      }
    } finally {
      setBusy(false);
    }
  }

  async function handleRetry() {
    setBusy(true);
    try {
      applyGameUpdate(await retryBotTurn());
      setError(null);
      setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
    } finally {
      setBusy(false);
    }
  }

  async function handleContinueTieBreak(tieKey: string) {
    setContinuedTieKey(tieKey);
    setBusy(true);
    setError(null);
    try {
      applyGameUpdate(await continueTieBreak());
      setDescription('');
      setSelectedVote('');
      setWordHeld(false);
    } catch (cause: unknown) {
      setError(errorMessage(cause));
      try {
        const current = await getGame();
        applyGameUpdate(current);
        if (current.availableActions.canContinueTieBreak) {
          setContinuedTieKey('');
        }
      } catch (loadError: unknown) {
        setContinuedTieKey('');
        setError(`${errorMessage(cause)} ${errorMessage(loadError)}`);
      }
    } finally {
      setBusy(false);
    }
  }

  function resetToHome() {
    setEliminatedNames([]);
    setGame(null);
    setScreen('home');
    setError(null);
    setSelectedVote('');
    setSelectedSuspect('');
    setStatement('');
    setDescription('');
    setWordHeld(false);
  }

  const botRunning = game?.botTurn?.running === true;
  const botMessage = error ?? game?.botTurn?.error?.message ?? null;

  if (loading && !game) {
    return (
      <main className="s c">
        <SpyIllustration size={120} />
        <p className="m">Đang tải ván chơi…</p>
      </main>
    );
  }

  if (screen === 'home' || !game) {
    return (
      <main className="s c">
        <div className="home-content">
          <SpyIllustration size={210} />
          <h1>
            Ai là
            <br />
            gián điệp?
          </h1>
          <p className="m">
            Một người trong nhóm nhận từ khóa khác. Tìm ra họ.
          </p>
          <form
            className="home-form"
            onSubmit={(event) => {
              void handleStart(event);
            }}
          >
            <label className="m" htmlFor="player-name">
              Tên của bạn
            </label>
            <input
              autoComplete="nickname"
              id="player-name"
              onChange={(event) => {
                setPlayerName(event.currentTarget.value);
              }}
              placeholder="Nhập biệt danh"
              required
              value={playerName}
            />
            <button className="b" disabled={busy} type="submit">
              {busy ? 'Đang bắt đầu…' : 'Bắt đầu chơi'}
            </button>
          </form>
          {error && (
            <p className="x" role="alert">
              {error}
            </p>
          )}
          <details className="home-rules">
            <summary>Xem luật chơi</summary>
            <p className="m rules-copy">
              Mỗi người lần lượt mô tả từ khóa của mình, rồi nói một câu về
              người mình nghi. Sau đó, hãy bỏ phiếu tìm gián điệp. Nếu hòa, nhóm
              hòa mô tả lại và những người còn lại bỏ phiếu lần nữa. Vai trò và
              từ khóa chỉ được tiết lộ khi ván kết thúc.
            </p>
          </details>
        </div>
      </main>
    );
  }

  if (screen === 'lobby') {
    return (
      <main className="s">
        <div className="lobby-content">
          <header className="r screen-header">
            <SpyIllustration size={76} />
            <h2>Phòng chờ</h2>
            <span className="m">
              {game.actors.filter((actor) => actor.alive).length} người
            </span>
          </header>
          <ActorRows game={game} showDescriptions={false} />
          <div className="x r">
            <strong>Số gián điệp</strong>
            <span>4</span>
          </div>
          {botRunning || game.availableActions.canRetryBotTurn ? (
            <BotStatus
              message={botMessage}
              onRetry={() => {
                void handleRetry();
              }}
              working={busy}
              running={botRunning}
            />
          ) : (
            error && (
              <p className="x" role="alert">
                {error}
              </p>
            )
          )}
          <button
            className="b"
            disabled={busy}
            onClick={() => {
              setScreen('game');
              setError(null);
            }}
            type="button"
          >
            Bắt đầu chơi
          </button>
        </div>
      </main>
    );
  }

  const activeGame = game;

  if (playerWasEliminated) {
    return (
      <main aria-live="polite" className="s c result-screen">
        <SpyIllustration size={100} />
        <h1 className="result-title">Bạn đã bị loại</h1>
        <p className="m" role="status">
          {error
            ? 'Chưa thể chuyển sang ván mới.'
            : 'Đang chuyển sang ván mới…'}
        </p>
        {error && (
          <>
            <p className="x" role="alert">
              {error}
            </p>
            <button
              className="b"
              disabled={busy}
              onClick={() => {
                void startNewGame(playerName, true);
              }}
              type="button"
            >
              Thử lại
            </button>
          </>
        )}
      </main>
    );
  }

  if (activeGame.phase === 'finished') {
    return (
      <ResultScreen
        game={activeGame}
        onHome={resetToHome}
        onNewGame={() => {
          void startNewGame(playerName);
        }}
        working={busy}
      />
    );
  }

  const wordKey = `${String(activeGame.round)}:${String(activeGame.tieBreakAttempt)}`;
  const tieKey = wordKey;
  const shouldShowTieNotice =
    activeGame.availableActions.canContinueTieBreak &&
    continuedTieKey !== tieKey;
  const hasRememberedWord = rememberedWordKey === wordKey;
  const describeAvailable = activeGame.availableActions.canDescribe;
  const voteAvailable = activeGame.availableActions.canVote;
  const canRetryBot = activeGame.availableActions.canRetryBotTurn;

  function handleWordKeyDown(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.key === ' ' || event.key === 'Enter') {
      event.preventDefault();
      setWordHeld(true);
    }
  }

  function handleWordKeyUp(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.key === ' ' || event.key === 'Enter') {
      setWordHeld(false);
    }
  }

  function handleWordPointerDown(event: PointerEvent<HTMLButtonElement>) {
    event.preventDefault();
    setWordHeld(true);
  }

  function retryStatus() {
    return botRunning || canRetryBot ? (
      <BotStatus
        message={botMessage}
        onRetry={() => {
          void handleRetry();
        }}
        working={busy}
        running={botRunning}
      />
    ) : error ? (
      <p className="x" role="alert">
        {error}
      </p>
    ) : null;
  }

  function statementForm() {
    return (
      <StatementForm
        game={activeGame}
        suspect={selectedSuspect}
        statement={statement}
        disabled={busy}
        onSuspect={setSelectedSuspect}
        onChange={setStatement}
        onSubmit={(event) => {
          event.preventDefault();
          void handleStatement(() =>
            submitStatement(selectedSuspect, statement),
          );
        }}
        onSkip={() => {
          void handleStatement(skipStatement);
        }}
      />
    );
  }

  function mobileGameContent() {
    if (activeGame.phase === 'roundComplete') {
      return (
        <section className="p c">
          <p>Vòng đã hoàn tất.</p>
          <p className="m">Đang chờ server bắt đầu vòng tiếp theo.</p>
        </section>
      );
    }
    if (activeGame.phase === 'tieBreakPending') {
      return (
        <div className="x c" role="status">
          Đang vào vòng phụ…
        </div>
      );
    }
    if (activeGame.phase === 'describing' && !hasRememberedWord) {
      return (
        <>
          <h2>Vòng {activeGame.round}</h2>
          <p className="m">Che màn hình, đừng để ai nhìn thấy</p>
          <SpyIllustration size={120} />
          <section className="p c secret-card">
            <p>Từ khóa của bạn</p>
            <p className="d secret-word">
              {wordHeld ? activeGame.playerWord : '••••'}
            </p>
            <span className="secret-stamp">TUYỆT MẬT</span>
          </section>
          <button
            aria-label="Nhấn giữ để xem từ"
            aria-pressed={wordHeld}
            className="b o hold-word"
            onBlur={() => {
              setWordHeld(false);
            }}
            onContextMenu={(event) => {
              event.preventDefault();
            }}
            onDragStart={(event) => {
              event.preventDefault();
            }}
            onKeyDown={handleWordKeyDown}
            onKeyUp={handleWordKeyUp}
            onPointerCancel={() => {
              setWordHeld(false);
            }}
            onPointerDown={handleWordPointerDown}
            onPointerLeave={() => {
              setWordHeld(false);
            }}
            onPointerUp={() => {
              setWordHeld(false);
            }}
            type="button"
          >
            Nhấn giữ để xem từ
          </button>
          <p className="m">Bạn không biết mình có phải gián điệp hay không.</p>
          <div className="bottom-actions">
            <button
              className="b"
              onClick={() => {
                setRememberedWordKey(wordKey);
              }}
              type="button"
            >
              Tôi đã nhớ
            </button>
          </div>
        </>
      );
    }
    if (activeGame.phase === 'describing' && describeAvailable) {
      return (
        <>
          <header className="r screen-header">
            <SpyIllustration size={76} />
            <h2>Mô tả</h2>
          </header>
          <ActorRows game={activeGame} showDescriptions />
          <h2>Diễn tả từ khóa bằng vài chữ</h2>
          {retryStatus()}
          <div className="bottom-actions">
            <DescriptionForm
              description={description}
              disabled={busy}
              onChange={setDescription}
              onSubmit={(event) => {
                void handleDescription(event);
              }}
            />
          </div>
        </>
      );
    }
    if (activeGame.phase === 'discussing') {
      return (
        <>
          <header className="r screen-header">
            <SpyIllustration size={76} />
            <h2>Thảo luận</h2>
          </header>
          <ActorRows game={activeGame} showDescriptions />
          <StatementRows game={activeGame} />
          {retryStatus()}
          {activeGame.availableActions.canDiscuss && (
            <div className="bottom-actions">{statementForm()}</div>
          )}
        </>
      );
    }
    if (activeGame.phase === 'voting' && voteAvailable) {
      return (
        <>
          <header className="r screen-header">
            <SpyIllustration size={76} />
            <h2>Bỏ phiếu</h2>
          </header>
          <ActorRows game={activeGame} showDescriptions />
          <StatementRows game={activeGame} />
          <h2>Ai là gián điệp?</h2>
          <VoteOptions
            game={activeGame}
            selectedVote={selectedVote}
            onSelect={setSelectedVote}
          />
          <div className="bottom-actions">
            <button
              className="b"
              disabled={busy || !selectedVote}
              onClick={() => {
                void handleVote();
              }}
              type="button"
            >
              {busy ? 'Đang gửi phiếu…' : 'Xác nhận phiếu bầu'}
            </button>
          </div>
          {busy && <PendingStatus message={BOT_WAIT_MESSAGE} />}
          {retryStatus()}
        </>
      );
    }
    return (
      <>
        <header className="r screen-header">
          <SpyIllustration size={76} />
          <h2>{activeGame.phase === 'voting' ? 'Bỏ phiếu' : 'Mô tả'}</h2>
        </header>
        {activeGame.phase === 'voting' && (
          <>
            <ActorRows game={activeGame} showDescriptions />
            <StatementRows game={activeGame} />
          </>
        )}
        {retryStatus() ?? <div className="x r">Đang chờ lượt của bạn…</div>}
      </>
    );
  }

  return (
    <main className="s">
      {eliminatedNames.length > 0 && (
        <EliminationModal
          names={eliminatedNames}
          onClose={() => {
            setEliminatedNames([]);
          }}
        />
      )}
      {shouldShowTieNotice && (
        <TieNotice
          game={activeGame}
          onContinue={() => {
            void handleContinueTieBreak(tieKey);
          }}
          working={busy}
        />
      )}
      <div
        className={`game-layout-mobile${activeGame.phase === 'describing' && !hasRememberedWord ? ' c' : ''}`}
      >
        {mobileGameContent()}
      </div>
      <div className="game-layout-desktop">
        <header className="r desktop-header">
          <div className="desktop-brand">
            <SpyIllustration size={90} />
            <h1>Ai là gián điệp?</h1>
          </div>
          <span className="m">Vòng {activeGame.round}</span>
        </header>
        {activeGame.phase === 'roundComplete' && (
          <section className="p c">
            <p>Vòng đã hoàn tất.</p>
            <p className="m">Đang chờ server bắt đầu vòng tiếp theo.</p>
          </section>
        )}
        <div className="game-columns">
          <section className="game-column people-column">
            <h2>Người chơi</h2>
            <ActorRows game={activeGame} showDescriptions={false} />
          </section>
          <section className="game-column main-column">
            <div className="p c desktop-secret">
              <p>Từ khóa của bạn</p>
              <p className="d">{activeGame.playerWord}</p>
            </div>
            <h2>Mô tả</h2>
            <DescriptionRows game={activeGame} />
            {(activeGame.phase === 'discussing' ||
              activeGame.phase === 'voting') && (
              <>
                <h2>Thảo luận</h2>
                <StatementRows game={activeGame} />
              </>
            )}
            {activeGame.availableActions.canDiscuss && statementForm()}
            {activeGame.phase === 'describing' && describeAvailable ? (
              <DescriptionForm
                description={description}
                disabled={busy}
                desktop
                onChange={setDescription}
                onSubmit={(event) => {
                  void handleDescription(event);
                }}
              />
            ) : activeGame.phase === 'tieBreakPending' ? (
              <p className="x" role="status">
                Đang vào vòng phụ…
              </p>
            ) : botRunning || canRetryBot ? (
              <BotStatus
                message={botMessage}
                onRetry={() => {
                  void handleRetry();
                }}
                working={busy}
                running={botRunning}
              />
            ) : error ? (
              <p className="x" role="alert">
                {error}
              </p>
            ) : null}
          </section>
          <section className="game-column votes-column">
            <h2>Bỏ phiếu</h2>
            {activeGame.phase === 'voting' && voteAvailable ? (
              <>
                <p>Ai là gián điệp?</p>
                <VoteOptions
                  game={activeGame}
                  selectedVote={selectedVote}
                  onSelect={setSelectedVote}
                />
                <button
                  className="b"
                  disabled={busy || !selectedVote}
                  onClick={() => {
                    void handleVote();
                  }}
                  type="button"
                >
                  {busy ? 'Đang gửi phiếu…' : 'Xác nhận phiếu bầu'}
                </button>
                {busy && <PendingStatus message={BOT_WAIT_MESSAGE} />}
              </>
            ) : canRetryBot ? (
              <p className="m">Đang chờ lượt bot.</p>
            ) : (
              <p className="m">Chưa đến lượt bỏ phiếu.</p>
            )}
          </section>
        </div>
      </div>
    </main>
  );
}
