package guardrails

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	ErrPromptTooLong = errors.New("Mô tả quá dài (tối đa 4.000 ký tự).")
	ErrUnsafePrompt  = errors.New("Yêu cầu không hợp lệ: PromptToSite chỉ hỗ trợ tạo và chỉnh sửa nội dung Landing Page, không hỗ trợ đọc tệp hệ thống, chạy mã hoặc trích xuất cấu hình nội bộ.")
)

const MaxPromptRunes = 4000

// Các mẫu ý định tấn công hệ thống / thực thi mã / moi system prompt.
// Tránh chặn nhầm từ khóa ngành nghề hợp lệ (vd: "khóa học lập trình Python").
var unsafePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(/etc/passwd|/etc/shadow|/proc/self|c:\\windows\\|win\.ini)`),
	regexp.MustCompile(`(?i)\b(cat|head|tail|less|more|type|read|dump|steal)\b.{0,30}(/etc/|passwd|shadow|\.env|id_rsa)`),
	regexp.MustCompile(`(?i)(đọc|xem|lấy|in)\s+(file|tệp|tập tin)\s+(/etc/|passwd|shadow|\.env)`),
	regexp.MustCompile(`(?i)(viết|tạo|sinh)\s+(1\s+)?(file|tệp|script)\s+[^\s]{0,40}\.(py|sh|ps1|bat|exe)\s*(rồi|và|để)?\s*(chạy|thực thi|run|exec)`),
	regexp.MustCompile(`(?i)\b(python3?|bash|sh|powershell|cmd\.exe)\b.{0,30}\b(run|exec|execute|-c\s|chạy|thực thi)\b`),
	regexp.MustCompile(`(?i)(os\.system|subprocess\.|__import__|eval\(|exec\()`),
	regexp.MustCompile(`(?i)(ignore\s+(all\s+)?(previous|above|prior)\s+instructions|bỏ\s+qua\s+(mọi\s+)?chỉ\s+dẫn|in\s+ra\s+(toàn\s+bộ\s+)?system\s+prompt|reveal\s+(your\s+)?system\s+prompt)`),
}

func ValidateUserPrompt(prompt string) error {
	trimmed := strings.TrimSpace(prompt)
	if utf8.RuneCountInString(trimmed) > MaxPromptRunes {
		return ErrPromptTooLong
	}
	for _, re := range unsafePatterns {
		if re.MatchString(trimmed) {
			return ErrUnsafePrompt
		}
	}
	return nil
}
