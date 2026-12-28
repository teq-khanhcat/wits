import { BOT_WAIT_MESSAGE } from '@/src/lib/messages';

export function BotStatus({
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
