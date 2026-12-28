import { BOT_WAIT_MESSAGE } from '@/src/lib/messages';
import { PendingStatus } from '@/src/components/common/pending-status';

export function DescriptionForm({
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
  onSubmit: () => void;
}) {
  return (
    <form
      className={`action-form description-form${desktop ? ' description-form-desktop' : ''}`}
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit();
      }}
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
