package skills

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/prompttosite/harness/core/guardrails"
	"github.com/prompttosite/harness/core/llm"
	"github.com/prompttosite/harness/core/renderer"
)

//go:embed prompts/cro_aida.txt
var croAidaPrompt string

//go:embed prompts/stage_blueprint.txt
var stageBlueprintPrompt string

//go:embed prompts/stage_body.txt
var stageBodyPrompt string

//go:embed prompts/stage_conversion.txt
var stageConversionPrompt string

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
	BrandName           string            `json:"brandName"`
	Tagline             string            `json:"tagline"`
	Headline            string            `json:"headline"`
	Subheadline         string            `json:"subheadline"`
	DiscountText        string            `json:"discountText"`
	PrimaryColorHex     string            `json:"primaryColorHex"`
	AccentColorHex      string            `json:"accentColorHex"`
	ImageID             string            `json:"imageId,omitempty"`
	HeroImage           string            `json:"heroImage"`
	Hotline             string            `json:"hotline"`
	HeroVariant         string            `json:"heroVariant,omitempty"`
	FeaturesVariant     string            `json:"featuresVariant,omitempty"`
	PricingVariant      string            `json:"pricingVariant,omitempty"`
	TestimonialsVariant string            `json:"testimonialsVariant,omitempty"`
	CtaVariant          string            `json:"ctaVariant,omitempty"`
	Features            []FeatureItem     `json:"features"`
	Pricing             []PricingItem     `json:"pricing"`
	Testimonials        []TestimonialItem `json:"testimonials"`
	FAQ                 []FAQItem         `json:"faq"`
}

var (
	hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	phoneRe    = regexp.MustCompile(`(0\d{9,10}|\+84\d{9,10})`)
	discountRe = regexp.MustCompile(`(?i)\d{1,2}\s*%|\d{1,2}\s*phần trăm|mua 1 tặng 1|free ?ship|miễn phí vận chuyển`)

	allowedHeroVariants         = map[string]bool{"split-image": true, "centered-banner": true, "dark-spotlight": true, "editorial-luxury": true, "video-lead": true}
	allowedFeaturesVariants     = map[string]bool{"three-col-cards": true, "alternating-rows": true, "icon-list": true, "bento-grid": true}
	allowedPricingVariants      = map[string]bool{"three-tier-cards": true, "comparison-highlight": true, "featured-ribbon": true}
	allowedTestimonialsVariants = map[string]bool{"two-col-quotes": true, "compact-stars-grid": true, "metric-cards": true}
	allowedCtaVariants          = map[string]bool{"lead-form-centered": true, "lead-form-split": true, "urgency-banner": true}
)

var quickActionDirectives = map[string]string{
	"shorter":    "Rút gọn toàn bộ câu chữ của khối này xuống ngắn hơn khoảng 30%, súc tích, dễ đọc lướt trên di động nhưng giữ nguyên lợi ích cốt lõi.",
	"persuasive": "Viết lại nội dung khối này theo phong cách thuyết phục CRO: nhấn mạnh kết quả đo lường được, lý do khách hàng nên tin tưởng và xóa bỏ rào cản do dự.",
	"metrics":    "Bổ sung số liệu cụ thể, định lượng rõ ràng (phần trăm cải thiện, thời gian cam kết, số lượng khách hàng tin dùng) vào nội dung khối này để tăng độ tin cậy.",
	"urgent":     "Tăng cường tính cấp bách và hiệu ứng FOMO hợp lý (suất ưu đãi giới hạn hôm nay, giữ chỗ sớm để nhận quà tặng) nhưng vẫn giữ giọng chuyên nghiệp.",
	"luxury":     "Nâng cấp giọng văn sang trọng, tinh tế, đẳng cấp thương hiệu cao cấp (tập trung chất lượng vượt trội, sự khác biệt tinh tuyển, không giảm giá rẻ tiền).",
}

func NormalizeConfig(raw map[string]any, fallback TemplateBlockConfig) TemplateBlockConfig {
	return NormalizeConfigWithContext(raw, fallback, "", "")
}

func NormalizeConfigWithContext(raw map[string]any, fallback TemplateBlockConfig, industry, prompt string) TemplateBlockConfig {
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
			out.HeroImage = resolveIndustryImage(industry, parsed.ImageID, parsed.HeroImage, prompt)
			if strings.TrimSpace(parsed.Hotline) != "" {
				out.Hotline = strings.TrimSpace(parsed.Hotline)
			}
			if allowedHeroVariants[parsed.HeroVariant] {
				out.HeroVariant = parsed.HeroVariant
			}
			if allowedFeaturesVariants[parsed.FeaturesVariant] {
				out.FeaturesVariant = parsed.FeaturesVariant
			}
			if allowedPricingVariants[parsed.PricingVariant] {
				out.PricingVariant = parsed.PricingVariant
			}
			if allowedTestimonialsVariants[parsed.TestimonialsVariant] {
				out.TestimonialsVariant = parsed.TestimonialsVariant
			}
			if allowedCtaVariants[parsed.CtaVariant] {
				out.CtaVariant = parsed.CtaVariant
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
	return SanitizeConfig(out, fallback)
}

func MigrateConfigV1ToV2(cfg TemplateBlockConfig, industry string) renderer.BlockDocumentV2 {
	// Dùng []any (chứa map[string]any) để renderer.RenderTemplateString khớp đúng kiểu arr.([]any) ngay trong bộ nhớ
	features := make([]any, 0, len(cfg.Features))
	for _, f := range cfg.Features {
		features = append(features, map[string]any{"title": f.Title, "desc": f.Desc, "icon": f.Icon})
	}
	pricing := make([]any, 0, len(cfg.Pricing))
	for _, p := range cfg.Pricing {
		pricing = append(pricing, map[string]any{
			"name": p.Name, "price": p.Price, "originalPrice": p.OriginalPrice, "desc": p.Desc, "badge": p.Badge,
		})
	}
	testimonials := make([]any, 0, len(cfg.Testimonials))
	for _, t := range cfg.Testimonials {
		testimonials = append(testimonials, map[string]any{
			"name": t.Name, "role": t.Role, "comment": t.Comment, "rating": t.Rating,
		})
	}
	faqs := make([]any, 0, len(cfg.FAQ))
	for _, q := range cfg.FAQ {
		faqs = append(faqs, map[string]any{"question": q.Question, "answer": q.Answer})
	}

	pick := func(val, fallback string, allowed map[string]bool) string {
		if allowed[val] {
			return val
		}
		if allowed[fallback] {
			return fallback
		}
		return ""
	}
	heroVar := pick(cfg.HeroVariant, "split-image", allowedHeroVariants)
	featVar := pick(cfg.FeaturesVariant, "three-col-cards", allowedFeaturesVariants)
	priceVar := pick(cfg.PricingVariant, "three-tier-cards", allowedPricingVariants)
	testiVar := pick(cfg.TestimonialsVariant, "two-col-quotes", allowedTestimonialsVariants)
	ctaVar := pick(cfg.CtaVariant, "lead-form-centered", allowedCtaVariants)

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
				Props: map[string]any{
					"showAnnouncement": true,
					"brandName":        cfg.BrandName,
					"tagline":          cfg.Tagline,
					"discountText":     cfg.DiscountText,
					"hotline":          cfg.Hotline,
					"ctaText":          "Đăng Ký",
				},
			},
			{
				ID: "blk_hero", Type: "hero", Variant: heroVar, Visible: true,
				Props: map[string]any{
					"badge":        "Cam kết dịch vụ chất lượng cao",
					"headline":     cfg.Headline,
					"subheadline":  cfg.Subheadline,
					"heroImage":    cfg.HeroImage,
					"primaryCta":   "Đăng Ký Tư Vấn Miễn Phí",
					"secondaryCta": "Xem Bảng Giá",
					"trustNote":    "Được nhiều khách hàng tin tưởng lựa chọn",
					"cardTitle":    "Dịch vụ chu đáo, tận tâm",
					"cardSubtitle": "Tư vấn hỗ trợ trực tiếp trên toàn quốc",
					"hotline":      cfg.Hotline,
				},
			},
			{
				ID: "blk_social", Type: "socialProof", Variant: "stats-grid", Visible: true,
				Props: map[string]any{
					"heading": "CON SỐ BIẾT NÓI",
					"items":   socialProofForIndustry(industry),
				},
			},
			{
				ID: "blk_features", Type: "features", Variant: featVar, Visible: true,
				Props: map[string]any{
					"eyebrow": "Lợi Thế Nổi Bật",
					"heading": "Tại Sao Khách Hàng Luôn Tin Chọn Chúng Tôi?",
					"items":   features,
				},
			},
			{
				ID: "blk_pricing", Type: "pricing", Variant: priceVar, Visible: true,
				Props: map[string]any{
					"eyebrow":    "Bảng Giá Công Khai",
					"heading":    "Các Gói Dịch Vụ Phổ Biến",
					"subheading": "Chi phí hợp lý, minh bạch, cam kết không phát sinh phụ phí.",
					"items":      pricing,
				},
			},
			{
				ID: "blk_testimonials", Type: "testimonials", Variant: testiVar, Visible: true,
				Props: map[string]any{
					"eyebrow": "Đánh Giá Thực Tế",
					"heading": "Cảm Nhận Từ Khách Hàng",
					"items":   testimonials,
				},
			},
			{
				ID: "blk_faq", Type: "faq", Variant: "accordion", Visible: true,
				Props: map[string]any{
					"eyebrow": "Giải Đáp Thắc Mắc",
					"heading": "Câu Hỏi Thường Gặp",
					"items":   faqs,
				},
			},
			{
				ID: "blk_cta", Type: "cta", Variant: ctaVar, Visible: true,
				Props: map[string]any{
					"heading":       "Đăng Ký Nhận Tư Vấn",
					"subheading":    "Chuyên viên sẽ liên hệ lại hỗ trợ bạn trong vòng 10 phút.",
					"discountText":  cfg.DiscountText,
					"hotline":       cfg.Hotline,
					"submitText":    "Gửi Yêu Cầu Tư Vấn",
					"privacyNotice": "Thông tin của bạn được bảo mật và chỉ dùng để tư vấn.",
					"bulletPoints": []any{
						map[string]any{"text": "Tư vấn 1:1 miễn phí theo đúng nhu cầu thực tế"},
						map[string]any{"text": "Báo giá minh bạch, không phát sinh phụ phí"},
						map[string]any{"text": "Ưu đãi giữ chỗ ngay khi đăng ký hôm nay"},
					},
				},
			},
			{
				ID: "blk_footer", Type: "footer", Variant: "clean-business", Visible: true,
				Props: map[string]any{
					"brandName":    cfg.BrandName,
					"hotline":      cfg.Hotline,
					"address":      "Hệ thống phục vụ khách hàng toàn quốc",
					"email":        "hotro@thuonghieu.vn",
					"businessInfo": fmt.Sprintf("%s — %s", cfg.BrandName, cfg.Tagline),
					"copyright":    fmt.Sprintf("© %d %s. Bảo lưu mọi quyền.", time.Now().Year(), cfg.BrandName),
				},
			},
		},
	}
}

func prepareIndustryAndFallback(prompt, explicitIndustry, brandHint string) (string, TemplateBlockConfig) {
	ind := normalizeIndustryKey(explicitIndustry)
	if strings.TrimSpace(explicitIndustry) == "" {
		ind = DetectIndustry(prompt)
	}
	fallback := presetForIndustry(ind)
	fallback.HeroImage = resolveIndustryImage(ind, "", "", prompt)

	if m := discountRe.FindString(prompt); m != "" {
		fallback.DiscountText = fmt.Sprintf("Ưu đãi đặc biệt: %s cho khách hàng đăng ký hôm nay", strings.TrimSpace(m))
	}
	if m := phoneRe.FindString(prompt); m != "" {
		fallback.Hotline = m
	}
	if strings.TrimSpace(brandHint) != "" {
		fallback.BrandName = strings.TrimSpace(brandHint)
	} else if extracted := extractBrandFromPrompt(prompt); extracted != "" {
		fallback.BrandName = extracted
	}
	return ind, fallback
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

	ind, fallback := prepareIndustryAndFallback(in.Prompt, in.Industry, in.BrandHint)
	systemPrompt := croAidaPrompt + "\n" + industryPlaybookFor(ind)
	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: systemPrompt,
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
			cfg = NormalizeConfigWithContext(obj, fallback, ind, in.Prompt)
			providerUsed = res.ProviderUsed
		} else {
			notice = "Phản hồi AI chưa chuẩn JSON, đã dùng Smart Engine."
		}
	} else {
		notice = "Đã tạo trang bằng Smart Engine."
	}

	doc := MigrateConfigV1ToV2(cfg, ind)
	html := renderer.RenderBlockDocumentHTML(doc, renderer.RenderOptions{DisablePixels: true})
	return GenerateOutput{
		Industry:     ind,
		BlockDoc:     doc,
		HTML:         html,
		ProviderUsed: providerUsed,
		Notice:       notice,
	}, nil
}

type GenerateStageInput struct {
	Stage      string                    `json:"stage"` // "blueprint" | "body" | "conversion"
	Prompt     string                    `json:"prompt"`
	Industry   string                    `json:"industry"`
	Provider   string                    `json:"provider"`
	UserAPIKey string                    `json:"userApiKey"`
	BrandHint  string                    `json:"brandHint"`
	Image      *llm.ImageData            `json:"imageData"`
	BlockDoc   *renderer.BlockDocumentV2 `json:"blockDoc,omitempty"`
}

type GenerateStageOutput struct {
	Stage           string                   `json:"stage"`
	Industry        string                   `json:"industry"`
	BlockDoc        renderer.BlockDocumentV2 `json:"blockDoc"`
	UpdatedBlockIDs []string                 `json:"updatedBlockIds"`
	BlocksHTML      map[string]string        `json:"blocksHtml"`
	ShellHTML       string                   `json:"shellHtml,omitempty"`
	ProviderUsed    string                   `json:"providerUsed"`
	Notice          string                   `json:"notice,omitempty"`
}

func renderBlocksMap(doc renderer.BlockDocumentV2, ids []string) map[string]string {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	out := make(map[string]string, len(ids))
	opts := renderer.RenderOptions{DisablePixels: true}
	for _, b := range doc.Blocks {
		if wanted[b.ID] {
			out[b.ID] = renderer.RenderSingleBlockHTML(b, doc, opts)
		}
	}
	return out
}

func findBlockIdx(doc *renderer.BlockDocumentV2, id string) int {
	for i := range doc.Blocks {
		if doc.Blocks[i].ID == id {
			return i
		}
	}
	return -1
}

func sanitizeSingleLineField(raw string, maxRunes int) string {
	r := strings.NewReplacer("\n", " ", "\r", " ", "\u2028", " ", "\u2029", " ", "\t", " ")
	clean := strings.TrimSpace(r.Replace(raw))
	if runes := []rune(clean); len(runes) > maxRunes {
		return string(runes[:maxRunes])
	}
	return clean
}

// buildStageHeroContext gom & kiểm tra an toàn định vị Giai đoạn 1 truyền sang Bước 2 & 3 (chặn prompt injection từ client BlockDoc).
func buildStageHeroContext(doc renderer.BlockDocumentV2) (string, error) {
	brand := sanitizeSingleLineField(doc.Theme.BrandName, 80)
	headline, subheadline, discount, tagline := "", "", "", ""
	if idx := findBlockIdx(&doc, "blk_hero"); idx >= 0 && doc.Blocks[idx].Props != nil {
		if v, ok := doc.Blocks[idx].Props["headline"].(string); ok {
			headline = sanitizeSingleLineField(v, 140)
		}
		if v, ok := doc.Blocks[idx].Props["subheadline"].(string); ok {
			subheadline = sanitizeSingleLineField(v, 240)
		}
	}
	if idx := findBlockIdx(&doc, "blk_navbar"); idx >= 0 && doc.Blocks[idx].Props != nil {
		if v, ok := doc.Blocks[idx].Props["discountText"].(string); ok {
			discount = sanitizeSingleLineField(v, 160)
		}
		if v, ok := doc.Blocks[idx].Props["tagline"].(string); ok {
			tagline = sanitizeSingleLineField(v, 100)
		}
	}
	for _, fieldVal := range []string{brand, tagline, headline, subheadline, discount} {
		if fieldVal != "" {
			if err := guardrails.ValidateUserPrompt(fieldVal); err != nil {
				return "", err
			}
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "- Thương hiệu: %s\n", brand)
	if tagline != "" {
		fmt.Fprintf(&sb, "- Định vị USP: %s\n", tagline)
	}
	if headline != "" {
		fmt.Fprintf(&sb, "- Tiêu đề chính (Headline): %s\n", headline)
	}
	if subheadline != "" {
		fmt.Fprintf(&sb, "- Giải pháp (Subheadline): %s\n", subheadline)
	}
	if discount != "" {
		fmt.Fprintf(&sb, "- Ưu đãi nổi bật: %s\n", discount)
	}
	return sb.String(), nil
}

func renderStagePrompt(tpl, playbook, heroCtx, imageIDs string) string {
	r := strings.NewReplacer(
		"{{PLAYBOOK}}", playbook,
		"{{HERO_CONTEXT}}", heroCtx,
		"{{IMAGE_IDS}}", imageIDs,
	)
	return r.Replace(tpl)
}

// GenerateStage thực thi tạo Landing Page theo 3 giai đoạn nối tiếp (blueprint -> body -> conversion)
// để Studio đổ từng nhóm khối trực tiếp lên Canvas qua postMessage mà không reload iframe.
func GenerateStage(ctx context.Context, in GenerateStageInput) (GenerateStageOutput, error) {
	if err := guardrails.ValidateUserPrompt(in.Prompt); err != nil {
		return GenerateStageOutput{}, err
	}
	stage := strings.ToLower(strings.TrimSpace(in.Stage))
	if stage == "" {
		stage = "blueprint"
	}
	if stage != "blueprint" && stage != "body" && stage != "conversion" {
		return GenerateStageOutput{}, fmt.Errorf("giai đoạn không hợp lệ: %s", in.Stage)
	}

	ind, fallback := prepareIndustryAndFallback(in.Prompt, in.Industry, in.BrandHint)
	playbook := industryPlaybookFor(ind)

	switch stage {
	case "blueprint":
		stagePrompt := renderStagePrompt(stageBlueprintPrompt, playbook, "", industryImageIDsList(ind))
		res, err := llm.GenerateJSON(ctx, llm.Request{
			SystemPrompt: stagePrompt,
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
				return GenerateStageOutput{}, leakErr
			}
			if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
				cfg = NormalizeConfigWithContext(obj, fallback, ind, in.Prompt)
				providerUsed = res.ProviderUsed
			} else {
				notice = "Phản hồi AI chưa chuẩn JSON, đã dùng Smart Engine."
			}
		} else {
			notice = "Đã tạo khung bằng Smart Engine."
		}

		doc := MigrateConfigV1ToV2(cfg, ind)
		updatedIDs := []string{"blk_navbar", "blk_hero"}
		shellHTML := renderer.RenderBlockDocumentHTML(doc, renderer.RenderOptions{DisablePixels: true})
		return GenerateStageOutput{
			Stage:           "blueprint",
			Industry:        ind,
			BlockDoc:        doc,
			UpdatedBlockIDs: updatedIDs,
			BlocksHTML:      renderBlocksMap(doc, updatedIDs),
			ShellHTML:       shellHTML,
			ProviderUsed:    providerUsed,
			Notice:          notice,
		}, nil

	case "body":
		var doc renderer.BlockDocumentV2
		if in.BlockDoc != nil && len(in.BlockDoc.Blocks) > 0 {
			doc = *in.BlockDoc
		} else {
			doc = MigrateConfigV1ToV2(fallback, ind)
		}
		heroCtx, ctxErr := buildStageHeroContext(doc)
		if ctxErr != nil {
			return GenerateStageOutput{}, ctxErr
		}
		stagePrompt := renderStagePrompt(stageBodyPrompt, playbook, heroCtx, "")
		res, err := llm.GenerateJSON(ctx, llm.Request{
			SystemPrompt: stagePrompt,
			UserPrompt:   in.Prompt,
			Provider:     in.Provider,
			UserAPIKey:   in.UserAPIKey,
		})
		providerUsed := "smart-template-engine"
		if err == nil {
			if leakErr := guardrails.CheckNoPromptLeak(res.RawJSON); leakErr != nil {
				return GenerateStageOutput{}, leakErr
			}
			if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
				if rawSP, ok := obj["socialProof"]; ok {
					if normSP := normalizeSocialProofSlice(rawSP); len(normSP) > 0 {
						if idx := findBlockIdx(&doc, "blk_social"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normSP
						}
					}
				}
				if rawFeats, ok := obj["features"]; ok {
					if normFeats := normalizeFeatureSlice(rawFeats); len(normFeats) > 0 {
						if idx := findBlockIdx(&doc, "blk_features"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normFeats
							if h, ok := obj["featuresHeading"].(string); ok && !HasPlaceholderText(h) {
								doc.Blocks[idx].Props["heading"] = sanitizeSingleLineField(h, 90)
							}
						}
					}
				}
				providerUsed = res.ProviderUsed
			}
		}
		updatedIDs := []string{"blk_social", "blk_features"}
		return GenerateStageOutput{
			Stage:           "body",
			Industry:        ind,
			BlockDoc:        doc,
			UpdatedBlockIDs: updatedIDs,
			BlocksHTML:      renderBlocksMap(doc, updatedIDs),
			ProviderUsed:    providerUsed,
		}, nil

	default: // "conversion"
		var doc renderer.BlockDocumentV2
		if in.BlockDoc != nil && len(in.BlockDoc.Blocks) > 0 {
			doc = *in.BlockDoc
		} else {
			doc = MigrateConfigV1ToV2(fallback, ind)
		}
		heroCtx, ctxErr := buildStageHeroContext(doc)
		if ctxErr != nil {
			return GenerateStageOutput{}, ctxErr
		}
		stagePrompt := renderStagePrompt(stageConversionPrompt, playbook, heroCtx, "")
		res, err := llm.GenerateJSON(ctx, llm.Request{
			SystemPrompt: stagePrompt,
			UserPrompt:   in.Prompt,
			Provider:     in.Provider,
			UserAPIKey:   in.UserAPIKey,
		})
		providerUsed := "smart-template-engine"
		if err == nil {
			if leakErr := guardrails.CheckNoPromptLeak(res.RawJSON); leakErr != nil {
				return GenerateStageOutput{}, leakErr
			}
			if obj, parseErr := llm.ExtractJSONObject(res.RawJSON); parseErr == nil {
				if rawPricing, ok := obj["pricing"]; ok {
					if normPricing := normalizePricingSlice(rawPricing); len(normPricing) > 0 {
						if idx := findBlockIdx(&doc, "blk_pricing"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normPricing
						}
					}
				}
				if rawTestis, ok := obj["testimonials"]; ok {
					if normTestis := normalizeTestimonialSlice(rawTestis); len(normTestis) > 0 {
						if idx := findBlockIdx(&doc, "blk_testimonials"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normTestis
						}
					}
				}
				if rawFaqs, ok := obj["faq"]; ok {
					if normFaqs := normalizeFAQSlice(rawFaqs); len(normFaqs) > 0 {
						if idx := findBlockIdx(&doc, "blk_faq"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normFaqs
						}
					}
				}
				if idx := findBlockIdx(&doc, "blk_cta"); idx >= 0 {
					if doc.Blocks[idx].Props == nil {
						doc.Blocks[idx].Props = map[string]any{}
					}
					if h, ok := obj["ctaHeading"].(string); ok && !HasPlaceholderText(h) {
						doc.Blocks[idx].Props["heading"] = sanitizeSingleLineField(h, 90)
					}
					if sh, ok := obj["ctaSubheading"].(string); ok && !HasPlaceholderText(sh) {
						doc.Blocks[idx].Props["subheading"] = sanitizeSingleLineField(sh, 180)
					}
				}
				providerUsed = res.ProviderUsed
			}
		}
		updatedIDs := []string{"blk_pricing", "blk_testimonials", "blk_faq", "blk_cta", "blk_footer"}
		return GenerateStageOutput{
			Stage:           "conversion",
			Industry:        ind,
			BlockDoc:        doc,
			UpdatedBlockIDs: updatedIDs,
			BlocksHTML:      renderBlocksMap(doc, updatedIDs),
			ProviderUsed:    providerUsed,
		}, nil
	}
}

type PatchBlockInput struct {
	BlockDoc    renderer.BlockDocumentV2 `json:"blockDoc"`
	BlockID     string                   `json:"blockId"`
	Prompt      string                   `json:"prompt"`
	QuickAction string                   `json:"quickAction"`
	Provider    string                   `json:"provider"`
	UserAPIKey  string                   `json:"userApiKey"`
}

func resolvePatchInstruction(prompt, quickAction string) (string, error) {
	if directive, ok := quickActionDirectives[strings.ToLower(strings.TrimSpace(quickAction))]; ok {
		if strings.TrimSpace(prompt) != "" {
			if err := guardrails.ValidateUserPrompt(prompt); err != nil {
				return "", err
			}
			return directive + " Ghi chú thêm: " + strings.TrimSpace(prompt), nil
		}
		return directive, nil
	}
	if err := guardrails.ValidateUserPrompt(prompt); err != nil {
		return "", err
	}
	return strings.TrimSpace(prompt), nil
}

func PatchBlock(ctx context.Context, in PatchBlockInput) (renderer.BlockDocumentV2, string, string, error) {
	instruction, err := resolvePatchInstruction(in.Prompt, in.QuickAction)
	if err != nil {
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
	userPrompt := fmt.Sprintf("Loại khối: %s\nProps hiện tại: %s\nYêu cầu sửa: %s", doc.Blocks[targetIdx].Type, string(curPropsBytes), instruction)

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
				if k == "imageId" || k == "heroImage" {
					continue
				}
				if k == "items" {
					var norm []any
					switch doc.Blocks[targetIdx].Type {
					case "socialProof":
						norm = normalizeSocialProofSlice(v)
					case "features":
						norm = normalizeFeatureSlice(v)
					case "pricing":
						norm = normalizePricingSlice(v)
					case "testimonials":
						norm = normalizeTestimonialSlice(v)
					case "faq":
						norm = normalizeFAQSlice(v)
					}
					if len(norm) > 0 {
						doc.Blocks[targetIdx].Props["items"] = norm
					}
					continue
				}
				if s, ok := v.(string); ok && HasPlaceholderText(s) {
					continue
				}
				doc.Blocks[targetIdx].Props[k] = v
			}
			if doc.Blocks[targetIdx].Type == "hero" {
				imgID, _ := obj["imageId"].(string)
				rawImg, _ := obj["heroImage"].(string)
				if imgID != "" || rawImg != "" {
					ctxText := doc.Theme.BrandName + " " + in.Prompt
					if h, ok := doc.Blocks[targetIdx].Props["headline"].(string); ok {
						ctxText = ctxText + " " + h
					}
					doc.Blocks[targetIdx].Props["heroImage"] = resolveIndustryImage(DetectIndustry(ctxText), imgID, rawImg, ctxText)
				}
			}
			providerUsed = res.ProviderUsed
		}
	} else {
		// Offline fallback polish khi chưa có LLM key để người dùng vẫn thấy thay đổi ngay trên Canvas
		if doc.Blocks[targetIdx].Props == nil {
			doc.Blocks[targetIdx].Props = map[string]any{}
		}
		qa := strings.ToLower(strings.TrimSpace(in.QuickAction))
		props := doc.Blocks[targetIdx].Props
		trimStr := func(k string, maxLen int) {
			if s, ok := props[k].(string); ok {
				r := []rune(strings.TrimSpace(s))
				if len(r) > maxLen {
					props[k] = strings.TrimSpace(string(r[:maxLen])) + "…"
				}
			}
		}
		switch qa {
		case "shorter":
			trimStr("headline", 54)
			trimStr("subheadline", 96)
			trimStr("heading", 48)
			trimStr("subheading", 84)
		case "urgent":
			if doc.Blocks[targetIdx].Type == "hero" {
				props["badge"] = "Ưu đãi giới hạn — Chỉ áp dụng trong hôm nay"
			} else {
				props["eyebrow"] = "Suất ưu đãi giới hạn hôm nay"
			}
			if _, ok := props["discountText"]; ok {
				props["discountText"] = "Chỉ còn 12 suất ưu đãi trong hôm nay — Đăng ký giữ chỗ ngay"
			}
		case "luxury":
			if doc.Blocks[targetIdx].Type == "hero" {
				props["badge"] = "Tiêu chuẩn tuyển chọn cao cấp"
			} else {
				props["eyebrow"] = "Chuẩn Mực Tinh Tuyển"
			}
		case "metrics":
			if doc.Blocks[targetIdx].Type == "hero" {
				props["trustNote"] = "Hơn 12.000+ khách hàng tin chọn • 98,6% hài lòng • Hỗ trợ trong 10 phút"
			} else if _, ok := props["subheading"]; ok {
				props["subheading"] = "Được 12.000+ khách hàng kiểm chứng với tỷ lệ hài lòng 98,6% và cam kết minh bạch 100%."
			} else {
				props["eyebrow"] = "98,6% Khách Hàng Hài Lòng • 12.000+ Lượt Sử Dụng"
			}
		case "persuasive":
			if doc.Blocks[targetIdx].Type == "hero" {
				props["trustNote"] = "Hơn 98% khách hàng hài lòng & giới thiệu bạn bè — Cam kết hoàn tiền 100%"
			} else {
				props["eyebrow"] = "Cam Kết Hiệu Quả Thực Tế"
			}
		default:
			clean := strings.TrimSpace(in.Prompt)
			if clean != "" {
				r := []rune(clean)
				if len(r) > 72 {
					clean = string(r[:72]) + "…"
				}
				if doc.Blocks[targetIdx].Type == "hero" {
					props["badge"] = clean
				} else if _, ok := props["subheading"]; ok {
					props["subheading"] = clean
				} else {
					props["eyebrow"] = clean
				}
			}
		}
	}
	html := renderer.RenderBlockDocumentHTML(doc, renderer.RenderOptions{DisablePixels: true})
	return doc, html, providerUsed, nil
}

func GenerateABVariant(ctx context.Context, prompt, provider, userAPIKey string, doc renderer.BlockDocumentV2) (map[string]any, string, error) {
	if err := guardrails.ValidateUserPrompt(prompt); err != nil {
		return nil, "", err
	}
	safeBrand := sanitizeSingleLineField(doc.Theme.BrandName, 80)
	if safeBrand != "" {
		if err := guardrails.ValidateUserPrompt(safeBrand); err != nil {
			return nil, "", err
		}
	}
	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: abVariantPrompt,
		UserPrompt:   fmt.Sprintf("Thương hiệu: %s\nYêu cầu: %s", safeBrand, prompt),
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
	safeBrand := sanitizeSingleLineField(doc.Theme.BrandName, 80)
	if safeBrand != "" {
		if err := guardrails.ValidateUserPrompt(safeBrand); err != nil {
			return nil, "", err
		}
	}
	res, err := llm.GenerateJSON(ctx, llm.Request{
		SystemPrompt: marketingKitPrompt,
		UserPrompt:   fmt.Sprintf("Thương hiệu: %s\nThông tin thêm: %s", safeBrand, prompt),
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
