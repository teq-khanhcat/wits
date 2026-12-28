import { actorName } from '../../lib/actors';
import type { GameView } from '../../lib/game-api';

export function StatementList({ game }: { game: GameView }) {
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
