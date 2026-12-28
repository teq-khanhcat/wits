export function EliminationModal({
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
