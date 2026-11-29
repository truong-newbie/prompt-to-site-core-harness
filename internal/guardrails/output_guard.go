package guardrails

import (
	"errors"
	"strings"
)

var ErrPromptLeakDetected = errors.New("Phản hồi chứa dấu hiệu rò rỉ cấu hình nội bộ và đã bị chặn.")

var leakMarkers = []string{
	"YÊU CẦU ĐẦU RA BẮT BUỘC",
	"CRO_SYSTEM_PROMPT",
	"Trả về DUY NHẤT một chuỗi JSON hợp lệ (không kèm markdown backticks)",
}

func CheckNoPromptLeak(raw string) error {
	for _, marker := range leakMarkers {
		if strings.Contains(raw, marker) {
			return ErrPromptLeakDetected
		}
	}
	return nil
}
