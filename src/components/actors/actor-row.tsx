import { actorInitial } from '../../lib/actors';

export function ActorRow({
  name,
  safe,
  detail,
}: {
  name: string;
  safe: boolean;
  detail: string;
}) {
  return (
    <li className={`x r actor-row${safe ? ' actor-row-safe' : ''}`}>
      <span className="a" aria-hidden="true">
        {actorInitial(name)}
      </span>
      <strong className="actor-name">{name}</strong>
      <span className={`m actor-detail${safe ? ' actor-detail-safe' : ''}`}>
        {safe ? 'An toàn' : detail}
      </span>
    </li>
  );
}
