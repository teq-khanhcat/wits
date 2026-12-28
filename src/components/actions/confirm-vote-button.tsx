export function ConfirmVoteButton({
  busy,
  selectedVote,
  onConfirm,
}: {
  busy: boolean;
  selectedVote: string;
  onConfirm: () => void;
}) {
  return (
    <button
      className="b"
      disabled={busy || !selectedVote}
      onClick={onConfirm}
      type="button"
    >
      {busy ? 'Đang gửi phiếu…' : 'Xác nhận phiếu bầu'}
    </button>
  );
}
