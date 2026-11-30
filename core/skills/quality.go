package skills

import (
	"encoding/json"
	"regexp"
	"strings"
)

var (
	placeholderPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)lorem\s+ipsum`),
		regexp.MustCompile(`(?i)\bcông\s+ty\s+abc\b`),
		regexp.MustCompile(`(?i)\bcompany\s+name\b`),
		regexp.MustCompile(`(?i)\byour\s+(brand|company)\b`),
		regexp.MustCompile(`(?i)\bsample\s+text\b`),
		regexp.MustCompile(`(?i)\bmô\s+tả\s+ngắn\b`),
		regexp.MustCompile(`(?i)\bplaceholder\b`),
		regexp.MustCompile(`(?i)\[(?:tên|mô tả|giá|nội dung|brand|company)[^\]]*\]`),
	}
)

// HasPlaceholderText kiểm tra xem văn bản do AI sinh có bị sót placeholder hoặc câu mẫu thô hay không.
func HasPlaceholderText(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return true
	}
	for _, re := range placeholderPatterns {
		if re.MatchString(trimmed) {
			return true
		}
	}
	return false
}

func clampRunes(s string, maxRunes int) string {
	trimmed := strings.TrimSpace(s)
	if maxRunes > 0 {
		if runes := []rune(trimmed); len(runes) > maxRunes {
			return strings.TrimSpace(string(runes[:maxRunes])) + "…"
		}
	}
	return trimmed
}

func cleanOrFallback(val, fallback string, maxRunes int) string {
	trimmed := strings.TrimSpace(val)
	if HasPlaceholderText(trimmed) {
		return fallback
	}
	return clampRunes(trimmed, maxRunes)
}

// SanitizeConfig loại bỏ placeholder, giới hạn độ dài hợp lý và đảm bảo dữ liệu sạch cho BlockDocumentV2.
func SanitizeConfig(cfg, fallback TemplateBlockConfig) TemplateBlockConfig {
	out := cfg
	out.BrandName = cleanOrFallback(cfg.BrandName, fallback.BrandName, 50)
	out.Tagline = cleanOrFallback(cfg.Tagline, fallback.Tagline, 90)
	out.Headline = cleanOrFallback(cfg.Headline, fallback.Headline, 120)
	out.Subheadline = cleanOrFallback(cfg.Subheadline, fallback.Subheadline, 240)
	out.DiscountText = cleanOrFallback(cfg.DiscountText, fallback.DiscountText, 140)
	out.Hotline = cleanOrFallback(cfg.Hotline, fallback.Hotline, 24)

	cleanFeats := make([]FeatureItem, 0, len(cfg.Features))
	for i, f := range cfg.Features {
		if len(cleanFeats) >= 6 {
			break
		}
		var fb FeatureItem
		if i < len(fallback.Features) {
			fb = fallback.Features[i]
		}
		t := cleanOrFallback(f.Title, fb.Title, 70)
		d := cleanOrFallback(f.Desc, fb.Desc, 180)
		icon := strings.TrimSpace(f.Icon)
		if icon == "" {
			icon = fb.Icon
			if icon == "" {
				icon = "✨"
			}
		}
		if t != "" && d != "" {
			cleanFeats = append(cleanFeats, FeatureItem{Title: t, Desc: d, Icon: icon})
		}
	}
	if len(cleanFeats) > 0 {
		out.Features = cleanFeats
	} else {
		out.Features = fallback.Features
	}

	cleanPricing := make([]PricingItem, 0, len(cfg.Pricing))
	for i, p := range cfg.Pricing {
		if len(cleanPricing) >= 4 {
			break
		}
		var fb PricingItem
		if i < len(fallback.Pricing) {
			fb = fallback.Pricing[i]
		}
		name := cleanOrFallback(p.Name, fb.Name, 50)
		price := cleanOrFallback(p.Price, fb.Price, 40)
		desc := cleanOrFallback(p.Desc, fb.Desc, 160)
		orig := strings.TrimSpace(p.OriginalPrice)
		if orig != "" && HasPlaceholderText(orig) {
			orig = fb.OriginalPrice
		}
		badge := strings.TrimSpace(p.Badge)
		if badge != "" && HasPlaceholderText(badge) {
			badge = fb.Badge
		}
		if name != "" && price != "" {
			cleanPricing = append(cleanPricing, PricingItem{
				Name: name, Price: price, OriginalPrice: clampRunes(orig, 40), Desc: desc, Badge: clampRunes(badge, 32),
			})
		}
	}
	if len(cleanPricing) > 0 {
		out.Pricing = cleanPricing
	} else {
		out.Pricing = fallback.Pricing
	}

	cleanTestis := make([]TestimonialItem, 0, len(cfg.Testimonials))
	for i, tm := range cfg.Testimonials {
		if len(cleanTestis) >= 4 {
			break
		}
		var fb TestimonialItem
		if i < len(fallback.Testimonials) {
			fb = fallback.Testimonials[i]
		}
		name := cleanOrFallback(tm.Name, fb.Name, 60)
		role := cleanOrFallback(tm.Role, fb.Role, 60)
		comment := cleanOrFallback(tm.Comment, fb.Comment, 220)
		rating := tm.Rating
		if rating < 1 || rating > 5 {
			rating = 5
		}
		if name != "" && comment != "" {
			cleanTestis = append(cleanTestis, TestimonialItem{
				Name: name, Role: role, Comment: comment, Rating: rating,
			})
		}
	}
	if len(cleanTestis) > 0 {
		out.Testimonials = cleanTestis
	} else {
		out.Testimonials = fallback.Testimonials
	}

	cleanFaqs := make([]FAQItem, 0, len(cfg.FAQ))
	for i, q := range cfg.FAQ {
		if len(cleanFaqs) >= 6 {
			break
		}
		var fb FAQItem
		if i < len(fallback.FAQ) {
			fb = fallback.FAQ[i]
		}
		ques := cleanOrFallback(q.Question, fb.Question, 140)
		ans := cleanOrFallback(q.Answer, fb.Answer, 260)
		if ques != "" && ans != "" {
			cleanFaqs = append(cleanFaqs, FAQItem{Question: ques, Answer: ans})
		}
	}
	if len(cleanFaqs) > 0 {
		out.FAQ = cleanFaqs
	} else {
		out.FAQ = fallback.FAQ
	}

	return out
}

// Các hàm normalize* trả về []any để renderer.RenderTemplateString kiểm tra arr.([]any) trực tiếp trong bộ nhớ mà không cần round-trip JSON.
func normalizeSocialProofSlice(raw any) []any {
	var out []any
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var items []struct {
		Value string `json:"value"`
		Label string `json:"label"`
	}
	if json.Unmarshal(b, &items) != nil {
		return nil
	}
	for _, it := range items {
		if len(out) >= 4 {
			break
		}
		val := strings.TrimSpace(it.Value)
		lbl := strings.TrimSpace(it.Label)
		if val != "" && lbl != "" && !HasPlaceholderText(val) && !HasPlaceholderText(lbl) {
			out = append(out, map[string]any{
				"value": clampRunes(val, 24),
				"label": clampRunes(lbl, 48),
			})
		}
	}
	return out
}

func normalizeFeatureSlice(raw any) []any {
	var out []any
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var items []FeatureItem
	if json.Unmarshal(b, &items) != nil {
		return nil
	}
	for _, f := range items {
		if len(out) >= 6 {
			break
		}
		t := strings.TrimSpace(f.Title)
		d := strings.TrimSpace(f.Desc)
		icon := strings.TrimSpace(f.Icon)
		if icon == "" {
			icon = "✨"
		}
		if t != "" && d != "" && !HasPlaceholderText(t) && !HasPlaceholderText(d) {
			out = append(out, map[string]any{
				"title": clampRunes(t, 70),
				"desc":  clampRunes(d, 180),
				"icon":  icon,
			})
		}
	}
	return out
}

func normalizePricingSlice(raw any) []any {
	var out []any
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var items []PricingItem
	if json.Unmarshal(b, &items) != nil {
		return nil
	}
	for _, p := range items {
		if len(out) >= 4 {
			break
		}
		name := strings.TrimSpace(p.Name)
		price := strings.TrimSpace(p.Price)
		desc := strings.TrimSpace(p.Desc)
		if desc != "" && HasPlaceholderText(desc) {
			desc = ""
		}
		orig := strings.TrimSpace(p.OriginalPrice)
		if orig != "" && HasPlaceholderText(orig) {
			orig = ""
		}
		badge := strings.TrimSpace(p.Badge)
		if badge != "" && HasPlaceholderText(badge) {
			badge = ""
		}
		if name != "" && price != "" && !HasPlaceholderText(name) && !HasPlaceholderText(price) {
			out = append(out, map[string]any{
				"name":          clampRunes(name, 50),
				"price":         clampRunes(price, 40),
				"originalPrice": clampRunes(orig, 40),
				"desc":          clampRunes(desc, 160),
				"badge":         clampRunes(badge, 32),
			})
		}
	}
	return out
}

func normalizeTestimonialSlice(raw any) []any {
	var out []any
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var items []TestimonialItem
	if json.Unmarshal(b, &items) != nil {
		return nil
	}
	for _, tm := range items {
		if len(out) >= 4 {
			break
		}
		name := strings.TrimSpace(tm.Name)
		role := strings.TrimSpace(tm.Role)
		if role != "" && HasPlaceholderText(role) {
			role = "Khách hàng"
		}
		comment := strings.TrimSpace(tm.Comment)
		rating := tm.Rating
		if rating < 1 || rating > 5 {
			rating = 5
		}
		if name != "" && comment != "" && !HasPlaceholderText(name) && !HasPlaceholderText(comment) {
			out = append(out, map[string]any{
				"name":    clampRunes(name, 60),
				"role":    clampRunes(role, 60),
				"comment": clampRunes(comment, 220),
				"rating":  rating,
			})
		}
	}
	return out
}

func normalizeFAQSlice(raw any) []any {
	var out []any
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var items []FAQItem
	if json.Unmarshal(b, &items) != nil {
		return nil
	}
	for _, q := range items {
		if len(out) >= 6 {
			break
		}
		ques := strings.TrimSpace(q.Question)
		ans := strings.TrimSpace(q.Answer)
		if ques != "" && ans != "" && !HasPlaceholderText(ques) && !HasPlaceholderText(ans) {
			out = append(out, map[string]any{
				"question": clampRunes(ques, 140),
				"answer":   clampRunes(ans, 260),
			})
		}
	}
	return out
}
