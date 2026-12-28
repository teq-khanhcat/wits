import { GameApiError } from '@/src/lib/game-api';

const API_ERROR_MESSAGES: Record<string, string> = {
  'actor-not-alive': 'Người chơi này không còn trong ván.',
  bot_invalid_proposal: 'Bot gửi hành động không hợp lệ. Hãy thử lại.',
  bot_unavailable: 'Bot chưa thể hoàn thành lượt. Hãy thử lại.',
  bot_turn_in_progress: 'Các bot đang xử lý ván này. Vui lòng chờ.',
  'duplicate-action': 'Hành động này đã được gửi.',
  game_not_found: 'Không tìm thấy ván chơi hiện tại.',
  'ineligible-voter': 'Bạn không đủ điều kiện bỏ phiếu ở lượt này.',
  internal_error: 'Máy chủ chưa thể xử lý yêu cầu. Vui lòng thử lại.',
  'invalid-phase': 'Ván chơi đã chuyển sang giai đoạn khác.',
  'invalid-statement': 'Phát biểu phải là một dòng, tối đa 150 ký tự.',
  invalid_request: 'Thông tin gửi lên không hợp lệ.',
  request_timeout:
    'Máy chủ phản hồi quá lâu. Hãy tải lại ván chơi hoặc thử lại.',
  invalid_response: 'Máy chủ trả về phản hồi không hợp lệ.',
  no_pending_bot_turn: 'Hiện không có lượt bot nào cần thử lại.',
  'not-your-turn': 'Chưa đến lượt hành động của bạn.',
  'self-vote': 'Bạn không thể bỏ phiếu cho chính mình.',
  unsupported_media_type: 'Định dạng yêu cầu không được hỗ trợ.',
  'votes-incomplete': 'Chưa đủ phiếu để phân xử.',
};

export function errorMessage(error: unknown): string {
  if (error instanceof TypeError) {
    return 'Không thể kết nối máy chủ trò chơi. Vui lòng kiểm tra kết nối và thử lại.';
  }
  if (error instanceof GameApiError) {
    return API_ERROR_MESSAGES[error.code] ?? error.message;
  }
  return error instanceof Error
    ? error.message
    : 'Không thể hoàn tất yêu cầu. Vui lòng thử lại.';
}

export function isBotFailure(error: unknown): error is GameApiError {
  return (
    error instanceof GameApiError &&
    (error.code === 'bot_unavailable' ||
      error.code === 'bot_rate_limited' ||
      error.code === 'bot_quota_exceeded' ||
      error.code === 'bot_invalid_proposal')
  );
}
