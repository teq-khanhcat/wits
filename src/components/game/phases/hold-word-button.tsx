import type { KeyboardEvent } from 'react';

export function HoldWordButton({
  held,
  onHeldChange,
}: {
  held: boolean;
  onHeldChange: (held: boolean) => void;
}) {
  function handleKey(
    event: KeyboardEvent<HTMLButtonElement>,
    pressed: boolean,
  ) {
    if (event.key !== ' ' && event.key !== 'Enter') {
      return;
    }
    if (pressed) {
      event.preventDefault();
    }
    onHeldChange(pressed);
  }

  function release() {
    onHeldChange(false);
  }

  return (
    <button
      aria-label="Nhấn giữ để xem từ"
      aria-pressed={held}
      className="b o hold-word"
      onBlur={release}
      onContextMenu={(event) => {
        event.preventDefault();
      }}
      onDragStart={(event) => {
        event.preventDefault();
      }}
      onKeyDown={(event) => {
        handleKey(event, true);
      }}
      onKeyUp={(event) => {
        handleKey(event, false);
      }}
      onPointerCancel={release}
      onPointerDown={(event) => {
        event.preventDefault();
        onHeldChange(true);
      }}
      onPointerLeave={release}
      onPointerUp={release}
      type="button"
    >
      Nhấn giữ để xem từ
    </button>
  );
}
