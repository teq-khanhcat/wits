import { SpyIllustration } from '@/src/components/common/spy-illustration';

export function EliminatedScreen({
  error,
  busy,
  onRetry,
}: {
  error: string | null;
  busy: boolean;
  onRetry: () => void;
}) {
  return (
    <main aria-live="polite" className="s c result-screen">
      <SpyIllustration size={100} />
      <h1 className="result-title">Bạn đã bị loại</h1>
      <p className="m" role="status">
        {error ? 'Chưa thể chuyển sang ván mới.' : 'Đang chuyển sang ván mới…'}
      </p>
      {error && (
        <>
          <p className="x" role="alert">
            {error}
          </p>
          <button className="b" disabled={busy} onClick={onRetry} type="button">
            Thử lại
          </button>
        </>
      )}
    </main>
  );
}
