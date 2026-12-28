import type { GameView } from '@/src/lib/game-api';
import { SpyIllustration } from '@/src/components/common/spy-illustration';
import { ResultWordCard } from '@/src/components/screens/result-word-card';

export function ResultScreen({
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
        <ResultWordCard title="Dân thường" actors={civilians} />
        <ResultWordCard title="Gián điệp" actors={spies} />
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
