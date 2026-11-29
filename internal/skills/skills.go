package skills

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/prompttosite/harness/internal/guardrails"
	"github.com/prompttosite/harness/internal/llm"
	"github.com/prompttosite/harness/internal/renderer"
)

//go:embed prompts/cro_aida.txt
var croAidaPrompt string

//go:embed prompts/patch_block.txt
var patchBlockPrompt string

//go:embed prompts/ab_variant.txt
var abVariantPrompt string

//go:embed prompts/marketing_kit.txt
var marketingKitPrompt string

type FeatureItem struct {
	Title string `json:"title"`
	Desc  string `json:"desc"`
	Icon  string `json:"icon"`
}

type PricingItem struct {
	Name          string `json:"name"`
	Price         string `json:"price"`
	OriginalPrice string `json:"originalPrice,omitempty"`
	Desc          string `json:"desc"`
	Badge         string `json:"badge,omitempty"`
}

type TestimonialItem struct {
	Name    string `json:"name"`
	Role    string `json:"role"`
	Comment string `json:"comment"`
	Rating  int    `json:"rating"`
}

type FAQItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type TemplateBlockConfig struct {
	BrandName       string            `json:"brandName"`
	Tagline         string            `json:"tagline"`
	Headline        string            `json:"headline"`
	Subheadline     string            `json:"subheadline"`
	DiscountText    string            `json:"discountText"`
	PrimaryColorHex string            `json:"primaryColorHex"`
	AccentColorHex  string            `json:"accentColorHex"`
	HeroImage       string            `json:"heroImage"`
	Hotline         string            `json:"hotline"`
	HeroVariant     string            `json:"heroVariant,omitempty"`
	FeaturesVariant string            `json:"featuresVariant,omitempty"`
	Features        []FeatureItem     `json:"features"`
	Pricing         []PricingItem     `json:"pricing"`
	Testimonials    []TestimonialItem `json:"testimonials"`
	FAQ             []FAQItem         `json:"faq"`
}

var (
	hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	phoneRe    = regexp.MustCompile(`(0\d{9,10}|\+84\d{9,10})`)
	discountRe = regexp.MustCompile(`(?i)\d{1,2}\s*%|\d{1,2}\s*phần trăm|mua 1 tặng 1|free ?ship|miễn phí vận chuyển`)
)

func DetectIndustry(prompt string) string {
	lower := strings.ToLower(prompt)
	rules := []struct {
		ind   string
		terms []string
	}{
		{"coffee", []string{"cà phê", "cafe", "coffee", "trà sữa", "f&b", "đồ uống", "nhà hàng"}},
		{"course", []string{"khóa học", "khoá học", "đào tạo", "học viện", "lớp học", "kỹ năng", "học bổng", "python", "ai"}},
		{"fashion", []string{"thời trang", "váy", "đầm", "boutique", "bộ sưu tập", "mỹ phẩm"}},
		{"spa", []string{"spa", "thẩm mỹ", "giảm béo", "chăm sóc da", "nha khoa", "trị mụn", "massage"}},
	}
	best := "general"
	bestScore := 0
	for _, r := range rules {
		score := 0
		for _, t := range r.terms {
			if strings.Contains(lower, t) {
				score++
			}
		}
		if score > bestScore {
			best = r.ind
			bestScore = score
		}
	}
	return best
}

func presetForIndustry(industry string) TemplateBlockConfig {
	switch industry {
	case "coffee":
		return TemplateBlockConfig{
			BrandName:       "Mộc Roast Coffee",
			Tagline:         "CÀ PHÊ RANG MỘC NGUYÊN CHẤT TỪ ĐÀ LẠT",
			Headline:        "Đậm Vị Cà Phê Nguyên Bản Đánh Thức Ngày Mới",
			Subheadline:     "100% hạt Arabica & Robusta tuyển chọn, rang mới mỗi tuần, giao nhanh trong 2 giờ.",
			DiscountText:    "Ưu đãi ra mắt: Mua 1 tặng 1 cho đơn đầu tiên",
			PrimaryColorHex: "#78350f",
			AccentColorHex:  "#d97706",
			HeroImage:       "https://images.unsplash.com/photo-1509042239860-f550ce710b93?auto=format&fit=crop&w=1200&q=80",
			Hotline:         "0908123456",
			HeroVariant:     "split-image",
			FeaturesVariant: "three-col-cards",
			Features: []FeatureItem{
				{Title: "100% Hạt Rang Mộc", Desc: "Không tẩm hương liệu, giữ trọn hương vị nguyên bản từ nông trại.", Icon: "☕"},
				{Title: "Rang Mới Mỗi Tuần", Desc: "Đóng gói van một chiều giúp giữ hương thơm lâu dài.", Icon: "🔥"},
				{Title: "Giao Nhanh 2 Giờ", Desc: "Đổi trả miễn phí nếu không hài lòng về chất lượng.", Icon: "⚡"},
			},
			Pricing: []PricingItem{
				{Name: "Gói Dùng Thử 250g", Price: "149.000đ", OriginalPrice: "199.000đ", Desc: "Phù hợp pha phin & Espresso tại nhà"},
				{Name: "Combo Tiết Kiệm 1kg", Price: "449.000đ", OriginalPrice: "590.000đ", Desc: "Tặng kèm 1 phin nhôm cao cấp", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Gói Văn Phòng 3kg", Price: "1.190.000đ", OriginalPrice: "1.590.000đ", Desc: "Giao định kỳ hàng tháng, xuất hóa đơn VAT"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Anh Minh Quân (32 tuổi, TP.HCM)", Role: "Chủ văn phòng thiết kế", Comment: "Cà phê thơm đúng vị mộc, giao rất nhanh.", Rating: 5},
				{Name: "Chị Thu Hà (28 tuổi, Hà Nội)", Role: "Nhân viên ngân hàng", Comment: "Uống buổi sáng tỉnh táo mà không bị say.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Có xay sẵn theo cỡ phin hoặc máy pha không?", Answer: "Có, bạn chỉ cần ghi chú cách pha khi đặt hàng."},
				{Question: "Giao hàng mất bao lâu?", Answer: "Nội thành HN/HCM giao trong 2 giờ, tỉnh khác 1-3 ngày."},
			},
		}
	case "course":
		return TemplateBlockConfig{
			BrandName:       "NextGen Academy",
			Tagline:         "ĐÀO TẠO KỸ NĂNG THỰC CHIẾN CÙNG CHUYÊN GIA",
			Headline:        "Làm Chủ Kỹ Năng Thực Chiến & Tăng Thu Nhập Sau 30 Ngày",
			Subheadline:     "Lộ trình thực hành 1:1 trên dự án thật, kèm cặp trực tiếp và hỗ trợ việc làm.",
			DiscountText:    "Học bổng ưu đãi 40% cho 20 học viên đăng ký sớm",
			PrimaryColorHex: "#1d4ed8",
			AccentColorHex:  "#0284c7",
			HeroImage:       "https://images.unsplash.com/photo-1522202176988-66273c2fd55f?auto=format&fit=crop&w=1200&q=80",
			Hotline:         "0909888777",
			HeroVariant:     "split-image",
			FeaturesVariant: "three-col-cards",
			Features: []FeatureItem{
				{Title: "Thực Hành Dự Án Thật", Desc: "80% thời lượng thực chiến trên bài toán doanh nghiệp.", Icon: "💻"},
				{Title: "Mentor Kèm 1:1", Desc: "Giải đáp trực tiếp mỗi tuần, sửa bài chi tiết.", Icon: "🎯"},
				{Title: "Cam Kết Đầu Ra", Desc: "Hỗ trợ hoàn thiện hồ sơ và kết nối tuyển dụng.", Icon: "🏆"},
			},
			Pricing: []PricingItem{
				{Name: "Gói Tự Học", Price: "1.990.000đ", OriginalPrice: "3.200.000đ", Desc: "Toàn bộ video bài giảng & tài liệu"},
				{Name: "Gói Chuyên Sâu", Price: "4.490.000đ", OriginalPrice: "7.500.000đ", Desc: "Kèm Mentor 1:1 & đồ án tốt nghiệp", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Gói Doanh Nghiệp", Price: "12.900.000đ", OriginalPrice: "18.000.000đ", Desc: "Đào tạo riêng theo nhu cầu team"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Hoàng Nam (26 tuổi, Hà Nội)", Role: "Product Analyst", Comment: "Khóa học đi thẳng vào thực tế, mình áp dụng được ngay.", Rating: 5},
				{Name: "Lan Anh (29 tuổi, Đà Nẵng)", Role: "Marketing Lead", Comment: "Mentor hỗ trợ rất nhiệt tình.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Người mới chưa có nền tảng có học được không?", Answer: "Hoàn toàn được, lộ trình đi từ cơ bản tới nâng cao."},
				{Question: "Có được học lại nếu bận không?", Answer: "Bạn được truy cập video trọn đời và học bù khóa sau."},
			},
		}
	default:
		return TemplateBlockConfig{
			BrandName:       "Lumina Spa & Clinic",
			Tagline:         "CHĂM SÓC SẮC ĐẸP CHUẨN Y KHOA",
			Headline:        "Trẻ Hóa Làn Da & Lấy Lại Tự Tin Chỉ Sau 1 Liệu Trình",
			Subheadline:     "Công nghệ nhập khẩu chính hãng, bác sĩ chuyên khoa trực tiếp thăm khám, cam kết hiệu quả bằng văn bản.",
			DiscountText:    "Ưu đãi đặc biệt: Giảm 50% cho 30 khách hàng đăng ký hôm nay",
			PrimaryColorHex: "#1d4ed8",
			AccentColorHex:  "#0284c7",
			HeroImage:       "https://images.unsplash.com/photo-1570172619644-dfd03ed5d881?auto=format&fit=crop&w=1200&q=80",
			Hotline:         "0901234567",
			HeroVariant:     "split-image",
			FeaturesVariant: "three-col-cards",
			Features: []FeatureItem{
				{Title: "Công Nghệ Chuẩn Y Khoa", Desc: "Thiết bị được kiểm định an toàn, không xâm lấn, không cần nghỉ dưỡng.", Icon: "✨"},
				{Title: "Phác Đồ Cá Nhân Hóa", Desc: "Thăm khám 1:1 và thiết kế liệu trình riêng theo tình trạng thực tế.", Icon: "🛡️"},
				{Title: "Cam Kết Minh Bạch", Desc: "Báo giá trọn gói từ đầu, không phát sinh chi phí ẩn.", Icon: "💎"},
			},
			Pricing: []PricingItem{
				{Name: "Gói Trải Nghiệm", Price: "499.000đ", OriginalPrice: "1.200.000đ", Desc: "Thăm khám & trải nghiệm 1 buổi chuyên sâu"},
				{Name: "Liệu Trình Toàn Diện", Price: "3.900.000đ", OriginalPrice: "7.800.000đ", Desc: "5 buổi chuyên sâu + bộ chăm sóc tại nhà", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Gói VIP Thành Viên", Price: "8.900.000đ", OriginalPrice: "15.000.000đ", Desc: "Chăm sóc định kỳ 12 tháng + bảo hành kết quả"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Chị Minh Thư (31 tuổi, TP.HCM)", Role: "Kinh doanh tự do", Comment: "Làm xong thấy nhẹ nhàng, không đau và da sáng hẳn lên.", Rating: 5},
				{Name: "Chị Ngọc Mai (35 tuổi, Hà Nội)", Role: "Quản lý nhân sự", Comment: "Nhân viên tư vấn rất có tâm, không chèo kéo.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Liệu trình có đau hay cần nghỉ dưỡng không?", Answer: "Không xâm lấn, bạn có thể sinh hoạt bình thường ngay sau khi làm."},
				{Question: "Chi phí có phát sinh thêm không?", Answer: "Cam kết báo giá trọn gói trước khi thực hiện."},
			},
		}
	}
}

func NormalizeConfig(raw map[string]any, fallback TemplateBlockConfig) TemplateBlockConfig {
	out := fallback
	b, err := json.Marshal(raw)
	if err == nil {
		var parsed TemplateBlockConfig
		if json.Unmarshal(b, &parsed) == nil {
			if strings.TrimSpace(parsed.BrandName) != "" {
				out.BrandName = strings.TrimSpace(parsed.BrandName)
			}
			if strings.TrimSpace(parsed.Tagline) != "" {
				out.Tagline = strings.TrimSpace(parsed.Tagline)
			}
			if strings.TrimSpace(parsed.Headline) != "" {
				out.Headline = strings.TrimSpace(parsed.Headline)
			}
			if strings.TrimSpace(parsed.Subheadline) != "" {
				out.Subheadline = strings.TrimSpace(parsed.Subheadline)
			}
			if strings.TrimSpace(parsed.DiscountText) != "" {
				out.DiscountText = strings.TrimSpace(parsed.DiscountText)
			}
			if hexColorRe.MatchString(strings.TrimSpace(parsed.PrimaryColorHex)) {
				out.PrimaryColorHex = strings.TrimSpace(parsed.PrimaryColorHex)
			}
			if hexColorRe.MatchString(strings.TrimSpace(parsed.AccentColorHex)) {
				out.AccentColorHex = strings.TrimSpace(parsed.AccentColorHex)
			}
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(parsed.HeroImage)), "https://") {
				out.HeroImage = strings.TrimSpace(parsed.HeroImage)
			}
			if strings.TrimSpace(parsed.Hotline) != "" {
				out.Hotline = strings.TrimSpace(parsed.Hotline)
			}
			if parsed.HeroVariant == "split-image" || parsed.HeroVariant == "centered-banner" || parsed.HeroVariant == "dark-spotlight" {
				out.HeroVariant = parsed.HeroVariant
			}
			if parsed.FeaturesVariant == "three-col-cards" || parsed.FeaturesVariant == "alternating-rows" || parsed.FeaturesVariant == "icon-list" {
				out.FeaturesVariant = parsed.FeaturesVariant
			}
			if len(parsed.Features) > 0 {
				out.Features = parsed.Features
			}
			if len(parsed.Pricing) > 0 {
				out.Pricing = parsed.Pricing
			}
			if len(parsed.Testimonials) > 0 {
				out.Testimonials = parsed.Testimonials
			}
			if len(parsed.FAQ) > 0 {
				out.FAQ = parsed.FAQ
			}
		}
	}
	return out
}

func MigrateConfigV1ToV2(cfg TemplateBlockConfig) renderer.BlockDocumentV2 {
	features := make([]map[string]any, 0, len(cfg.Features))
	for _, f := range cfg.Features {
		features = append(features, map[string]any{"title": f.Title, "desc": f.Desc, "icon": f.Icon})
	}
	pricing := make([]map[string]any, 0, len(cfg.Pricing))
	for _, p := range cfg.Pricing {
		pricing = append(pricing, map[string]any{
			"name": p.Name, "price": p.Price, "originalPrice": p.OriginalPrice, "desc": p.Desc, "badge": p.Badge,
		})
	}
	testimonials := make([]map[string]any, 0, len(cfg.Testimonials))
	for _, t := range cfg.Testimonials {
		testimonials = append(testimonials, map[string]any{
			"name": t.Name, "role": t.Role, "comment": t.Comment, "rating": t.Rating,
		})
	}
	faqs := make([]map[string]any, 0, len(cfg.FAQ))
	for _, q := range cfg.FAQ {
		faqs = append(faqs, map[string]any{"question": q.Question, "answer": q.Answer})
	}

	heroVar := cfg.HeroVariant
	if heroVar == "" {
		heroVar = "split-image"
	}
	featVar := cfg.FeaturesVariant
	if featVar == "" {
		featVar = "three-col-cards"
	}

	return renderer.BlockDocumentV2{
		SchemaVersion: 2,
		Theme: renderer.BlockTheme{
			BrandName:       cfg.BrandName,
			PrimaryColorHex: cfg.PrimaryColorHex,
			AccentColorHex:  cfg.AccentColorHex,
			FontFamily:      "plus-jakarta",
		},
		Blocks: []renderer.BlockItem{
			{
				ID: "blk_navbar", Type: "navbar", Variant: "cta-bar", Visible: true,
				Props: map[string]any{"brandName": cfg.BrandName, "tagline": cfg.Tagline, "discountText": cfg.DiscountText, "hotline": cfg.Hotline},
			},
			{
				ID: "blk_hero", Type: "hero", Variant: heroVar, Visible: true,
				Props: map[string]any{"headline": cfg.Headline, "subheadline": cfg.Subheadline, "heroImage": cfg.HeroImage, "primaryCta": "Đăng Ký Tư Vấn Ngay", "hotline": cfg.Hotline},
			},
			{
				ID: "blk_features", Type: "features", Variant: featVar, Visible: true,
				Props: map[string]any{"sectionTitle": "Lợi Thế Khác Biệt", "items": features},
			},
			{
				ID: "blk_pricing", Type: "pricing", Variant: "three-tier-cards", Visible: true,
				Props: map[string]any{"sectionTitle": "Bảng Giá Ưu Đãi", "items": pricing},
			},
			{
				ID: "blk_testimonials", Type: "testimonials", Variant: "two-col-quotes", Visible: true,
				Props: map[string]any{"sectionTitle": "Khách Hàng Nói Gì", "items": testimonials},
			},
			{
				ID: "blk_faq", Type: "faq", Variant: "accordion", Visible: true,
				Props: map[string]any{"sectionTitle": "Câu Hỏi Thường Gặp", "items": faqs},
			},
			{
				ID: "blk_cta", Type: "cta", Variant: "lead-form-centered", Visible: true,
				Props: map[string]any{"heading": "Đăng Ký Nhận Ưu Đãi Ngay Hôm Nay", "discountText": cfg.DiscountText, "submitLabel": "Gửi Đăng Ký Ngay"},
			},
			{
				ID: "blk_footer", Type: "footer", Variant: "clean-business", Visible: true,
				Props: map[string]any{"brandName": cfg.BrandName, "hotline": cfg.Hotline},
			},
		},
	}
}

type GenerateInput struct {
	Prompt     string         `json:"prompt"`
	Industry   string         `json:"industry"`
	Provider   string         `json:"provider"`
	UserAPIKey string         `json:"userApiKey"`
	BrandHint  string         `json:"brandHint"`
	Image      *llm.ImageData `json:"imageData"`
}

type GenerateOutput struct {
	Industry     string                   `json:"industry"`
	BlockDoc     renderer.BlockDocumentV2 `json:"blockDoc"`
	HTML         string                   `json:"html"`
	ProviderUsed string                   `json:"providerUsed"`
	Notice       string                   `json:"notice,omitempty"`
}

func GenerateAIDA(ctx context.Context, in GenerateInput) (GenerateOutput, error) {
	if err := guardrails.ValidateUserPrompt(in.Prompt); err != nil {
		return GenerateOutput{}, err
	}

	ind := strings.TrimSpace(in.Industry)
	if ind == "" {
		ind = DetectIndustry(in.Prompt)
	}
	fallback := presetForIndustry(ind)
	if m := discountRe.FindString(in.Prompt); m != "" {
		fallback.DiscountText = fmt.Sprintf("Ưu đãi đặc biệt: %s cho khách hàng đăng ký hôm nay", strings.TrimSpace(m))
	}
	if m := phoneRe.FindString(in.Prompt); m != "" {
		fallback.Hotline = m
	}
	if strings.TrimSpace(in.BrandHint) != "" {
		fallback.BrandName = strings.TrimSpace(in.BrandHint)
	}

	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: croAidaPrompt,
		UserPrompt:   in.Prompt,
		Image:        in.Image,
		Provider:     in.Provider,
		UserAPIKey:   in.UserAPIKey,
	})

	cfg := fallback
	providerUsed := "smart-template-engine"
	notice := ""
	if err == nil {
		if leakErr := guardrails.CheckNoPromptLeak(res.RawJSON); leakErr != nil {
			return GenerateOutput{}, leakErr
		}
		if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
			cfg = NormalizeConfig(obj, fallback)
			providerUsed = res.ProviderUsed
		} else {
			notice = "Phản hồi AI chưa chuẩn JSON, đã dùng Smart Engine."
		}
	} else {
		notice = "Đã tạo trang bằng Smart Engine."
	}

	doc := MigrateConfigV1ToV2(cfg)
	html := renderer.RenderBlockDocumentHTML(doc, renderer.RenderOptions{DisablePixels: true})
	return GenerateOutput{
		Industry:     ind,
		BlockDoc:     doc,
		HTML:         html,
		ProviderUsed: providerUsed,
		Notice:       notice,
	}, nil
}

type PatchBlockInput struct {
	BlockDoc   renderer.BlockDocumentV2 `json:"blockDoc"`
	BlockID    string                   `json:"blockId"`
	Prompt     string                   `json:"prompt"`
	Provider   string                   `json:"provider"`
	UserAPIKey string                   `json:"userApiKey"`
}

func PatchBlock(ctx context.Context, in PatchBlockInput) (renderer.BlockDocumentV2, string, string, error) {
	if err := guardrails.ValidateUserPrompt(in.Prompt); err != nil {
		return in.BlockDoc, "", "", err
	}
	doc := in.BlockDoc
	targetIdx := -1
	for i, b := range doc.Blocks {
		if b.ID == in.BlockID {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		return doc, "", "", fmt.Errorf("không tìm thấy khối %s", in.BlockID)
	}

	curPropsBytes, _ := json.Marshal(doc.Blocks[targetIdx].Props)
	userPrompt := fmt.Sprintf("Loại khối: %s\nProps hiện tại: %s\nYêu cầu sửa: %s", doc.Blocks[targetIdx].Type, string(curPropsBytes), in.Prompt)

	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: patchBlockPrompt,
		UserPrompt:   userPrompt,
		Provider:     in.Provider,
		UserAPIKey:   in.UserAPIKey,
	})
	providerUsed := "smart-template-engine"
	if err == nil {
		if leakErr := guardrails.CheckNoPromptLeak(res.RawJSON); leakErr != nil {
			return doc, "", "", leakErr
		}
		if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
			if doc.Blocks[targetIdx].Props == nil {
				doc.Blocks[targetIdx].Props = map[string]any{}
			}
			for k, v := range obj {
				doc.Blocks[targetIdx].Props[k] = v
			}
			providerUsed = res.ProviderUsed
		}
	}
	html := renderer.RenderBlockDocumentHTML(doc, renderer.RenderOptions{DisablePixels: true})
	return doc, html, providerUsed, nil
}

func GenerateABVariant(ctx context.Context, prompt, provider, userAPIKey string, doc renderer.BlockDocumentV2) (map[string]any, string, error) {
	if err := guardrails.ValidateUserPrompt(prompt); err != nil {
		return nil, "", err
	}
	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: abVariantPrompt,
		UserPrompt:   fmt.Sprintf("Thương hiệu: %s\nYêu cầu: %s", doc.Theme.BrandName, prompt),
		Provider:     provider,
		UserAPIKey:   userAPIKey,
	})
	if err == nil {
		if leakErr := guardrails.CheckNoPromptLeak(res.RawJSON); leakErr != nil {
			return nil, "", leakErr
		}
		if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
			return obj, res.ProviderUsed, nil
		}
	}
	return map[string]any{
		"variants": []map[string]string{
			{"label": "Biến thể A (Lợi ích)", "headline": doc.Theme.BrandName + " — Giải pháp tối ưu chi phí & hiệu quả", "subheadline": "Cam kết rõ ràng, triển khai nhanh chóng.", "primaryCta": "Nhận Tư Vấn Ngay"},
			{"label": "Biến thể B (Khan hiếm)", "headline": "Chỉ còn 15 suất ưu đãi đặc biệt từ " + doc.Theme.BrandName, "subheadline": "Đăng ký giữ suất hôm nay để nhận quà tặng kèm.", "primaryCta": "Giữ Suất Ưu Đãi"},
		},
	}, "smart-template-engine", nil
}

func GenerateMarketingKit(ctx context.Context, prompt, provider, userAPIKey string, doc renderer.BlockDocumentV2) (map[string]any, string, error) {
	if err := guardrails.ValidateUserPrompt(prompt); err != nil {
		return nil, "", err
	}
	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: marketingKitPrompt,
		UserPrompt:   fmt.Sprintf("Thương hiệu: %s\nThông tin thêm: %s", doc.Theme.BrandName, prompt),
		Provider:     provider,
		UserAPIKey:   userAPIKey,
	})
	if err == nil {
		if leakErr := guardrails.CheckNoPromptLeak(res.RawJSON); leakErr != nil {
			return nil, "", leakErr
		}
		if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
			return obj, res.ProviderUsed, nil
		}
	}
	return map[string]any{
		"posts": []map[string]string{
			{"channel": "Facebook Ads", "hook": "Đừng bỏ lỡ ưu đãi mới nhất từ " + doc.Theme.BrandName, "body": "Giải pháp được hàng nghìn khách hàng tin chọn. Đăng ký ngay để nhận tư vấn miễn phí.", "cta": "Xem chi tiết & Đăng ký"},
			{"channel": "TikTok / Reels", "hook": "3 lý do bạn nên thử " + doc.Theme.BrandName + " ngay hôm nay", "body": "Nhanh gọn, minh bạch và bảo hành rõ ràng.", "cta": "Bấm link bên dưới"},
			{"channel": "Google Search", "hook": doc.Theme.BrandName + " Chính Hãng — Ưu Đãi Hôm Nay", "body": "Đăng ký tư vấn 1:1 trong 30 giây, hỗ trợ tận nơi.", "cta": "Đăng Ký Ngay"},
		},
	}, "smart-template-engine", nil
}
