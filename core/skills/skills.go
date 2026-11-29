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

//go:embed prompts/patch_block.txt
var patchBlockPrompt string

//go:embed prompts/ab_variant.txt
var abVariantPrompt string

//go:embed prompts/marketing_kit.txt
var marketingKitPrompt string

//go:embed prompts/industry_spa.txt
var industrySpaPlaybook string

//go:embed prompts/industry_course.txt
var industryCoursePlaybook string

//go:embed prompts/industry_coffee.txt
var industryCoffeePlaybook string

//go:embed prompts/industry_fashion.txt
var industryFashionPlaybook string

//go:embed prompts/industry_b2b.txt
var industryB2BPlaybook string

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

func industryPlaybookFor(industry string) string {
	switch industry {
	case "spa":
		return industrySpaPlaybook
	case "course":
		return industryCoursePlaybook
	case "coffee":
		return industryCoffeePlaybook
	case "fashion":
		return industryFashionPlaybook
	default:
		return industryB2BPlaybook
	}
}

func DetectIndustry(prompt string) string {
	lower := strings.ToLower(prompt)
	rules := []struct {
		ind   string
		terms []string
	}{
		{"coffee", []string{"cà phê", "cafe", "coffee", "trà sữa", "f&b", "đồ uống", "nhà hàng"}},
		{"course", []string{"khóa học", "khoá học", "đào tạo", "học viện", "lớp học", "kỹ năng", "học bổng", "python", "ai"}},
		{"fashion", []string{"thời trang", "váy", "đầm", "boutique", "bộ sưu tập", "mỹ phẩm", "lụa", "áo", "quần"}},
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
			BrandName:           "Mộc Roast Coffee",
			Tagline:             "CÀ PHÊ RANG MỘC NGUYÊN CHẤT TỪ ĐÀ LẠT",
			Headline:            "Đậm Vị Cà Phê Nguyên Bản Đánh Thức Ngày Mới",
			Subheadline:         "100% hạt Arabica & Robusta tuyển chọn, rang mới mỗi tuần, giao nhanh trong 2 giờ.",
			DiscountText:        "Ưu đãi ra mắt: Mua 1 tặng 1 cho đơn đầu tiên",
			PrimaryColorHex:     "#78350f",
			AccentColorHex:      "#d97706",
			HeroImage:           "https://images.unsplash.com/photo-1509042239860-f550ce710b93?auto=format&fit=crop&w=1200&q=80",
			Hotline:             "0908123456",
			HeroVariant:         "split-image",
			FeaturesVariant:     "three-col-cards",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "urgency-banner",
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
			BrandName:           "NextGen Academy",
			Tagline:             "ĐÀO TẠO KỸ NĂNG THỰC CHIẾN CÙNG CHUYÊN GIA",
			Headline:            "Làm Chủ Kỹ Năng Thực Chiến & Tăng Thu Nhập Sau 30 Ngày",
			Subheadline:         "Lộ trình thực hành 1:1 trên dự án thật, kèm cặp trực tiếp và hỗ trợ việc làm.",
			DiscountText:        "Học bổng ưu đãi 40% cho 20 học viên đăng ký sớm",
			PrimaryColorHex:     "#1d4ed8",
			AccentColorHex:      "#0284c7",
			HeroImage:           "https://images.unsplash.com/photo-1522202176988-66273c2fd55f?auto=format&fit=crop&w=1200&q=80",
			Hotline:             "0909888777",
			HeroVariant:         "video-lead",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "lead-form-split",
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
	case "fashion":
		return TemplateBlockConfig{
			BrandName:           "Mây Boutique",
			Tagline:             "THỜI TRANG THIẾT KẾ TỐI GIẢN CHO NÀNG HIỆN ĐẠI",
			Headline:            "Tôn Dáng Thanh Lịch Với Bộ Sưu Tập Lụa Tơ Tằm Phiên Bản Giới Hạn",
			Subheadline:         "Chất liệu lụa tự nhiên thoáng mát giữ phom chuẩn Việt, 100% ảnh thật studio, đổi size tận nhà trong 7 ngày.",
			DiscountText:        "Ưu đãi BST mới: Giảm 25% & Freeship khi đặt từ 2 sản phẩm",
			PrimaryColorHex:     "#be185d",
			AccentColorHex:      "#db2777",
			HeroImage:           "https://images.unsplash.com/photo-1483985988655-57238e11b7e0?auto=format&fit=crop&w=1200&q=80",
			Hotline:             "0912345678",
			HeroVariant:         "editorial-luxury",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "urgency-banner",
			Features: []FeatureItem{
				{Title: "Chất Liệu Lụa & Linen Cao Cấp", Desc: "Mềm mịn, ít nhăn, thấm hút tốt cho khí hậu Việt Nam.", Icon: "🪡"},
				{Title: "Phom Dáng Chuẩn Người Việt", Desc: "Cắt may tỉ mỉ giúp che khuyết điểm và tôn đường nét tự nhiên.", Icon: "✨"},
				{Title: "Đổi Size Tận Nhà 7 Ngày", Desc: "Được kiểm tra hàng trước khi thanh toán, đổi size hoàn toàn miễn phí.", Icon: "📦"},
			},
			Pricing: []PricingItem{
				{Name: "1 Sản Phẩm Lẻ", Price: "690.000đ", OriginalPrice: "890.000đ", Desc: "Chọn size S / M / L / XL, tặng túi vải bảo quản"},
				{Name: "Combo 2 Thiết Kế Tự Chọn", Price: "1.190.000đ", OriginalPrice: "1.780.000đ", Desc: "Tiết kiệm 33% + Freeship hỏa tốc toàn quốc", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Set Quà Tặng VIP 3 Món", Price: "1.690.000đ", OriginalPrice: "2.590.000đ", Desc: "Kèm hộp quà cao cấp & thiệp viết tay theo yêu cầu"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Chị Thảo Vy (27 tuổi, TP.HCM)", Role: "Chuyên viên Marketing", Comment: "Vải lụa mát nhẹ bất ngờ, mặc đi làm hay đi tiệc đều rất sang.", Rating: 5},
				{Name: "Chị Hải Yến (33 tuổi, Hà Nội)", Role: "Kiến trúc sư", Comment: "Mình đổi từ size M sang L chỉ trong 1 ngày, đóng gói rất chỉn chu.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Mặc không vừa size có đổi được không?", Answer: "Shop hỗ trợ shipper qua đổi size tận nhà trong 7 ngày hoàn toàn miễn phí."},
				{Question: "Sản phẩm ngoài đời có giống hình chụp không?", Answer: "100% ảnh thật tại studio; bạn được mở kiểm tra hàng trước khi thanh toán."},
			},
		}
	case "general":
		return TemplateBlockConfig{
			BrandName:           "Việt Phát Solutions",
			Tagline:             "GIẢI PHÁP SỐ & TĂNG TRƯỞNG DOANH NGHIỆP BỀN VỮNG",
			Headline:            "Chuẩn Hóa Vận Hành & Nhân Đôi Tỷ Lệ Chốt Đơn Cho Doanh Nghiệp Trong 14 Ngày",
			Subheadline:         "Triển khai trọn gói hệ thống tự động hóa, đo lường hiệu quả thời gian thực và cam kết SLA đồng hành 24/7.",
			DiscountText:        "Ưu đãi doanh nghiệp: Tặng gói tư vấn lộ trình & setup trị giá 5.000.000đ",
			PrimaryColorHex:     "#0f172a",
			AccentColorHex:      "#2563eb",
			HeroImage:           "https://images.unsplash.com/photo-1552664730-d307ca884978?auto=format&fit=crop&w=1200&q=80",
			Hotline:             "0903456789",
			HeroVariant:         "video-lead",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "lead-form-split",
			Features: []FeatureItem{
				{Title: "Triển Khai Nhanh Trong Ngày", Desc: "Quy trình bàn giao chuẩn hóa, không làm gián đoạn đội ngũ hiện tại.", Icon: "⚡"},
				{Title: "Đo Lường ROI Thời Gian Thực", Desc: "Dashboard theo dõi chi phí, leads và doanh thu minh bạch từng ngày.", Icon: "📊"},
				{Title: "Cam Kết SLA & Bảo Hành", Desc: "Đội ngũ kỹ sư hỗ trợ trực tiếp trong 15 phút, xuất đầy đủ hóa đơn VAT.", Icon: "🛡️"},
			},
			Pricing: []PricingItem{
				{Name: "Gói Khởi Động", Price: "4.900.000đ", OriginalPrice: "6.500.000đ", Desc: "Phù hợp đội ngũ 5–15 nhân sự cần chuẩn hóa nhanh"},
				{Name: "Gói Tăng Trưởng", Price: "11.900.000đ", OriginalPrice: "16.000.000đ", Desc: "Tự động hóa đa kênh + kết nối CRM & báo cáo", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Gói Enterprise", Price: "Liên hệ báo giá", OriginalPrice: "", Desc: "Hạ tầng riêng biệt, tích hợp ERP và SLA cam kết riêng"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Anh Quốc Bảo (38 tuổi, TP.HCM)", Role: "Giám đốc điều hành", Comment: "Sau 2 tuần triển khai, tỷ lệ bỏ sót khách hàng giảm về 0.", Rating: 5},
				{Name: "Chị Phương Linh (34 tuổi, Hà Nội)", Role: "Trưởng phòng Kinh doanh", Comment: "Báo cáo rõ ràng, đội ngũ hỗ trợ cực kỳ nhanh nhẹn.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Thời gian triển khai hoàn chỉnh mất bao lâu?", Answer: "Từ 3 đến 14 ngày tùy quy mô tích hợp, có lộ trình từng mốc rõ ràng."},
				{Question: "Có xuất hóa đơn VAT và ký hợp đồng pháp nhân không?", Answer: "Có, đầy đủ hợp đồng, biên bản nghiệm thu và hóa đơn VAT điện tử."},
			},
		}
	default: // "spa"
		return TemplateBlockConfig{
			BrandName:           "Lumina Spa & Clinic",
			Tagline:             "CHĂM SÓC SẮC ĐẸP CHUẨN Y KHOA",
			Headline:            "Trẻ Hóa Làn Da & Lấy Lại Tự Tin Chỉ Sau 1 Liệu Trình",
			Subheadline:         "Công nghệ nhập khẩu chính hãng, bác sĩ chuyên khoa trực tiếp thăm khám, cam kết hiệu quả bằng văn bản.",
			DiscountText:        "Ưu đãi đặc biệt: Giảm 50% cho 30 khách hàng đăng ký hôm nay",
			PrimaryColorHex:     "#1d4ed8",
			AccentColorHex:      "#0284c7",
			HeroImage:           "https://images.unsplash.com/photo-1570172619644-dfd03ed5d881?auto=format&fit=crop&w=1200&q=80",
			Hotline:             "0901234567",
			HeroVariant:         "editorial-luxury",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "urgency-banner",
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
	return out
}

func socialProofForIndustry(industry string) []map[string]any {
	switch industry {
	case "coffee":
		return []map[string]any{
			{"value": "100%", "label": "Hạt chín cây tuyển chọn"},
			{"value": "4.9/5★", "label": "Điểm đánh giá"},
			{"value": "50.000+", "label": "Đơn giao toàn quốc"},
			{"value": "24h", "label": "Rang mới mỗi ngày"},
		}
	case "course":
		return []map[string]any{
			{"value": "8.500+", "label": "Học viên tốt nghiệp"},
			{"value": "5x", "label": "Tăng hiệu suất công việc"},
			{"value": "1:1", "label": "Mentor sửa đồ án"},
			{"value": "96%", "label": "Áp dụng ngay sau khóa"},
		}
	case "fashion":
		return []map[string]any{
			{"value": "25.000+", "label": "Sản phẩm đã bán"},
			{"value": "7 ngày", "label": "Đổi size tận nơi"},
			{"value": "4.9/5★", "label": "Khách hàng yêu thích"},
			{"value": "100%", "label": "Chất liệu tuyển chọn"},
		}
	case "general":
		return []map[string]any{
			{"value": "500+", "label": "Doanh nghiệp tin dùng"},
			{"value": "99%", "label": "Đúng tiến độ cam kết"},
			{"value": "15 phút", "label": "Hỗ trợ kỹ thuật"},
			{"value": "24/7", "label": "Đồng hành vận hành"},
		}
	default:
		return []map[string]any{
			{"value": "12.000+", "label": "Khách hàng phục vụ"},
			{"value": "98%", "label": "Đánh giá hài lòng"},
			{"value": "15 năm", "label": "Kinh nghiệm bác sĩ"},
			{"value": "100%", "label": "Cam kết bằng văn bản"},
		}
	}
}

func MigrateConfigV1ToV2(cfg TemplateBlockConfig, industry string) renderer.BlockDocumentV2 {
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
					"bulletPoints": []map[string]string{
						{"text": "Tư vấn 1:1 miễn phí theo đúng nhu cầu thực tế"},
						{"text": "Báo giá minh bạch, không phát sinh phụ phí"},
						{"text": "Ưu đãi giữ chỗ ngay khi đăng ký hôm nay"},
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
			cfg = NormalizeConfig(obj, fallback)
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

	playbook := industryPlaybookFor(ind)

	switch stage {
	case "blueprint":
		stagePrompt := "Bạn là chuyên gia CRO Landing Page Việt Nam. Chỉ trả về DUY NHẤT 1 JSON object chứa thông tin định vị thương hiệu & Hero: brandName, tagline, headline, subheadline, discountText, primaryColorHex, accentColorHex, hotline, heroVariant (split-image|centered-banner|dark-spotlight|editorial-luxury|video-lead), featuresVariant (three-col-cards|alternating-rows|icon-list|bento-grid), pricingVariant (three-tier-cards|comparison-highlight|featured-ribbon), testimonialsVariant (two-col-quotes|compact-stars-grid|metric-cards), ctaVariant (lead-form-centered|lead-form-split|urgency-banner). Không giải thích, không markdown.\n" + playbook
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
				cfg = NormalizeConfig(obj, fallback)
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
		safeBrand := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(doc.Theme.BrandName, "\n", " "), "\r", " "))
		if runes := []rune(safeBrand); len(runes) > 80 {
			safeBrand = string(runes[:80])
		}
		stagePrompt := fmt.Sprintf("Bạn là chuyên gia CRO Landing Page Việt Nam cho thương hiệu \"%s\". Chỉ trả về DUY NHẤT 1 JSON object gồm: {\"socialProof\": [{\"value\": \"...\", \"label\": \"...\"} (4 mục)], \"featuresHeading\": \"...\", \"features\": [{\"title\": \"...\", \"desc\": \"...\", \"icon\": \"emoji\"} (3 mục)]}. Không giải thích, không markdown.\n%s", safeBrand, playbook)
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
					var normSP []map[string]any
					if b, mErr := json.Marshal(rawSP); mErr == nil {
						var items []struct {
							Value string `json:"value"`
							Label string `json:"label"`
						}
						if json.Unmarshal(b, &items) == nil {
							for _, it := range items {
								if len(normSP) >= 4 {
									break
								}
								if strings.TrimSpace(it.Value) != "" && strings.TrimSpace(it.Label) != "" {
									normSP = append(normSP, map[string]any{"value": strings.TrimSpace(it.Value), "label": strings.TrimSpace(it.Label)})
								}
							}
						}
					}
					if len(normSP) > 0 {
						if idx := findBlockIdx(&doc, "blk_social"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normSP
						}
					}
				}
				if rawFeats, ok := obj["features"]; ok {
					var normFeats []map[string]any
					if b, mErr := json.Marshal(rawFeats); mErr == nil {
						var items []FeatureItem
						if json.Unmarshal(b, &items) == nil {
							for _, f := range items {
								if len(normFeats) >= 6 {
									break
								}
								if strings.TrimSpace(f.Title) != "" && strings.TrimSpace(f.Desc) != "" {
									icon := strings.TrimSpace(f.Icon)
									if icon == "" {
										icon = "✨"
									}
									normFeats = append(normFeats, map[string]any{"title": strings.TrimSpace(f.Title), "desc": strings.TrimSpace(f.Desc), "icon": icon})
								}
							}
						}
					}
					if len(normFeats) > 0 {
						if idx := findBlockIdx(&doc, "blk_features"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normFeats
							if h, ok := obj["featuresHeading"].(string); ok && strings.TrimSpace(h) != "" {
								doc.Blocks[idx].Props["heading"] = strings.TrimSpace(h)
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
		safeBrand := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(doc.Theme.BrandName, "\n", " "), "\r", " "))
		if runes := []rune(safeBrand); len(runes) > 80 {
			safeBrand = string(runes[:80])
		}
		stagePrompt := fmt.Sprintf("Bạn là chuyên gia CRO Landing Page Việt Nam cho thương hiệu \"%s\". Chỉ trả về DUY NHẤT 1 JSON object gồm: {\"pricing\": [{\"name\": \"...\", \"price\": \"...\", \"originalPrice\": \"...\", \"desc\": \"...\", \"badge\": \"...\"} (3 gói)], \"testimonials\": [{\"name\": \"...\", \"role\": \"...\", \"comment\": \"...\", \"rating\": 5} (2-3 đánh giá)], \"faq\": [{\"question\": \"...\", \"answer\": \"...\"} (2-3 câu)], \"ctaHeading\": \"...\", \"ctaSubheading\": \"...\"}. Không giải thích, không markdown.\n%s", safeBrand, playbook)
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
					var normPricing []map[string]any
					if b, mErr := json.Marshal(rawPricing); mErr == nil {
						var items []PricingItem
						if json.Unmarshal(b, &items) == nil {
							for _, p := range items {
								if len(normPricing) >= 4 {
									break
								}
								if strings.TrimSpace(p.Name) != "" && strings.TrimSpace(p.Price) != "" {
									normPricing = append(normPricing, map[string]any{
										"name":          strings.TrimSpace(p.Name),
										"price":         strings.TrimSpace(p.Price),
										"originalPrice": strings.TrimSpace(p.OriginalPrice),
										"desc":          strings.TrimSpace(p.Desc),
										"badge":         strings.TrimSpace(p.Badge),
									})
								}
							}
						}
					}
					if len(normPricing) > 0 {
						if idx := findBlockIdx(&doc, "blk_pricing"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normPricing
						}
					}
				}
				if rawTestis, ok := obj["testimonials"]; ok {
					var normTestis []map[string]any
					if b, mErr := json.Marshal(rawTestis); mErr == nil {
						var items []TestimonialItem
						if json.Unmarshal(b, &items) == nil {
							for _, t := range items {
								if len(normTestis) >= 4 {
									break
								}
								if strings.TrimSpace(t.Name) != "" && strings.TrimSpace(t.Comment) != "" {
									rating := t.Rating
									if rating < 1 || rating > 5 {
										rating = 5
									}
									normTestis = append(normTestis, map[string]any{
										"name":    strings.TrimSpace(t.Name),
										"role":    strings.TrimSpace(t.Role),
										"comment": strings.TrimSpace(t.Comment),
										"rating":  rating,
									})
								}
							}
						}
					}
					if len(normTestis) > 0 {
						if idx := findBlockIdx(&doc, "blk_testimonials"); idx >= 0 {
							if doc.Blocks[idx].Props == nil {
								doc.Blocks[idx].Props = map[string]any{}
							}
							doc.Blocks[idx].Props["items"] = normTestis
						}
					}
				}
				if rawFaqs, ok := obj["faq"]; ok {
					var normFaqs []map[string]any
					if b, mErr := json.Marshal(rawFaqs); mErr == nil {
						var items []FAQItem
						if json.Unmarshal(b, &items) == nil {
							for _, q := range items {
								if len(normFaqs) >= 6 {
									break
								}
								if strings.TrimSpace(q.Question) != "" && strings.TrimSpace(q.Answer) != "" {
									normFaqs = append(normFaqs, map[string]any{
										"question": strings.TrimSpace(q.Question),
										"answer":   strings.TrimSpace(q.Answer),
									})
								}
							}
						}
					}
					if len(normFaqs) > 0 {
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
					if h, ok := obj["ctaHeading"].(string); ok && strings.TrimSpace(h) != "" {
						doc.Blocks[idx].Props["heading"] = strings.TrimSpace(h)
					}
					if sh, ok := obj["ctaSubheading"].(string); ok && strings.TrimSpace(sh) != "" {
						doc.Blocks[idx].Props["subheading"] = strings.TrimSpace(sh)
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
				doc.Blocks[targetIdx].Props[k] = v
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
			// Custom prompt fallback: phản ánh tinh gọn yêu cầu người dùng vào phụ đề/nhãn khối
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
