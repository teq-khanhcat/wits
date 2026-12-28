export function PendingStatus({ message }: { message: string }) {
  return (
    <div className="pending-overlay" role="status" aria-live="polite">
      <div className="pending-card">
        <span aria-hidden="true" className="spinner" />
        <p>{message}</p>
      </div>
    </div>
  );
}
