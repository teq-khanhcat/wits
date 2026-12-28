export function ResultWordCard({
  title,
  actors,
}: {
  title: string;
  actors: { id: string; name: string; word: string }[];
}) {
  return (
    <section className="x result-word">
      <h2>{title}</h2>
      <p className="d">{actors[0]?.word ?? '—'}</p>
      <div className="result-actors">
        {actors.map((actor) => (
          <p key={actor.id}>
            {actor.name} — {title}
          </p>
        ))}
      </div>
    </section>
  );
}
