package skills

import (
	"embed"
	"hash/fnv"
	"regexp"
	"strings"
)

//go:embed prompts/industries/*.txt
var industryPlaybookFS embed.FS

type keywordRule struct {
	term         string
	weight       int
	wordBoundary bool
	re           *regexp.Regexp
}

type IndustrySpec struct {
	ID          string
	Keywords    []keywordRule
	ImageIDs    []string
	SocialProof []any
	Preset      TemplateBlockConfig
}

// VerifiedImageCatalog lưu 40 URL ảnh Unsplash đã được kiểm chứng HTTP 200 theo 10 ngành.
var VerifiedImageCatalog = map[string]string{
	// Spa & Thẩm mỹ
	"spa_1": "https://images.unsplash.com/photo-1570172619644-dfd03ed5d881?auto=format&fit=crop&w=1200&q=80",
	"spa_2": "https://images.unsplash.com/photo-1540555700478-4be289fbecef?auto=format&fit=crop&w=1200&q=80",
	"spa_3": "https://images.unsplash.com/photo-1519823551278-64ac92734fb1?auto=format&fit=crop&w=1200&q=80",
	"spa_4": "https://images.unsplash.com/photo-1600334089648-b0d9d3028eb2?auto=format&fit=crop&w=1200&q=80",
	// Nha khoa & Phòng khám
	"dental_1": "https://images.unsplash.com/photo-1629909613654-28e377c37b09?auto=format&fit=crop&w=1200&q=80",
	"dental_2": "https://images.unsplash.com/photo-1588776814546-1ffcf47267a5?auto=format&fit=crop&w=1200&q=80",
	"dental_3": "https://images.unsplash.com/photo-1606811841689-23dfddce3e95?auto=format&fit=crop&w=1200&q=80",
	"dental_4": "https://images.unsplash.com/photo-1579684385127-1ef15d508118?auto=format&fit=crop&w=1200&q=80",
	// Khóa học & EdTech
	"course_1": "https://images.unsplash.com/photo-1522202176988-66273c2fd55f?auto=format&fit=crop&w=1200&q=80",
	"course_2": "https://images.unsplash.com/photo-1531482615713-2afd69097998?auto=format&fit=crop&w=1200&q=80",
	"course_3": "https://images.unsplash.com/photo-1524178232363-1fb2b075b655?auto=format&fit=crop&w=1200&q=80",
	"course_4": "https://images.unsplash.com/photo-1516321318423-f06f85e504b3?auto=format&fit=crop&w=1200&q=80",
	// Cà phê & F&B
	"coffee_1": "https://images.unsplash.com/photo-1509042239860-f550ce710b93?auto=format&fit=crop&w=1200&q=80",
	"coffee_2": "https://images.unsplash.com/photo-1447933601403-0c6688de566e?auto=format&fit=crop&w=1200&q=80",
	"coffee_3": "https://images.unsplash.com/photo-1501339847302-ac426a4a7cbb?auto=format&fit=crop&w=1200&q=80",
	"coffee_4": "https://images.unsplash.com/photo-1495474472287-4d71bcdd2085?auto=format&fit=crop&w=1200&q=80",
	// Thời trang & Boutique
	"fashion_1": "https://images.unsplash.com/photo-1483985988355-763728e1935b?auto=format&fit=crop&w=1200&q=80",
	"fashion_2": "https://images.unsplash.com/photo-1490481651871-ab68de25d43d?auto=format&fit=crop&w=1200&q=80",
	"fashion_3": "https://images.unsplash.com/photo-1515886657613-9f3515b0c78f?auto=format&fit=crop&w=1200&q=80",
	"fashion_4": "https://images.unsplash.com/photo-1469334031218-e382a71b716b?auto=format&fit=crop&w=1200&q=80",
	// Mỹ phẩm & Skincare
	"cosmetics_1": "https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=1200&q=80",
	"cosmetics_2": "https://images.unsplash.com/photo-1596462502278-27bfdc403348?auto=format&fit=crop&w=1200&q=80",
	"cosmetics_3": "https://images.unsplash.com/photo-1522335789203-aabd1fc54bc9?auto=format&fit=crop&w=1200&q=80",
	"cosmetics_4": "https://images.unsplash.com/photo-1571781926291-c477ebfd024b?auto=format&fit=crop&w=1200&q=80",
	// Bất động sản
	"realestate_1": "https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?auto=format&fit=crop&w=1200&q=80",
	"realestate_2": "https://images.unsplash.com/photo-1600596542815-ffad4c1539a9?auto=format&fit=crop&w=1200&q=80",
	"realestate_3": "https://images.unsplash.com/photo-1512917774080-9991f1c4c750?auto=format&fit=crop&w=1200&q=80",
	"realestate_4": "https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=1200&q=80",
	// Nội thất & Kiến trúc
	"interior_1": "https://images.unsplash.com/photo-1616486338812-3dadae4b4ace?auto=format&fit=crop&w=1200&q=80",
	"interior_2": "https://images.unsplash.com/photo-1556911220-bff31c812dba?auto=format&fit=crop&w=1200&q=80",
	"interior_3": "https://images.unsplash.com/photo-1618221195710-dd6b41faaea6?auto=format&fit=crop&w=1200&q=80",
	"interior_4": "https://images.unsplash.com/photo-1503387762-592deb58ef4e?auto=format&fit=crop&w=1200&q=80",
	// Du lịch & Khách sạn
	"travel_1": "https://images.unsplash.com/photo-1566073771259-6a8506099945?auto=format&fit=crop&w=1200&q=80",
	"travel_2": "https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=1200&q=80",
	"travel_3": "https://images.unsplash.com/photo-1582719508461-905c673771fd?auto=format&fit=crop&w=1200&q=80",
	"travel_4": "https://images.unsplash.com/photo-1520250497591-112f2f40a3f4?auto=format&fit=crop&w=1200&q=80",
	// Doanh nghiệp B2B, Phần mềm, Tài chính & Ô tô
	"b2b_1": "https://images.unsplash.com/photo-1552664730-d307ca884978?auto=format&fit=crop&w=1200&q=80",
	"b2b_2": "https://images.unsplash.com/photo-1460925895917-afdab827c52f?auto=format&fit=crop&w=1200&q=80",
	"b2b_3": "https://images.unsplash.com/photo-1497366216548-37526070297c?auto=format&fit=crop&w=1200&q=80",
	"b2b_4": "https://images.unsplash.com/photo-1551288049-bebda4e38f71?auto=format&fit=crop&w=1200&q=80",
}

var verifiedImageURLSet = func() map[string]bool {
	m := make(map[string]bool, len(VerifiedImageCatalog))
	for _, u := range VerifiedImageCatalog {
		m[u] = true
	}
	return m
}()

func kw(term string, weight int, wb bool) keywordRule {
	var re *regexp.Regexp
	if wb {
		re = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])` + regexp.QuoteMeta(term) + `(?:$|[^\p{L}\p{N}])`)
	}
	return keywordRule{term: strings.ToLower(term), weight: weight, wordBoundary: wb, re: re}
}

var industrySpecs = []IndustrySpec{
	{
		ID: "dental",
		Keywords: []keywordRule{
			kw("nha khoa", 4, false),
			kw("niềng răng", 4, false),
			kw("răng sứ", 4, false),
			kw("implant", 3, true),
			kw("phòng khám răng", 4, false),
			kw("chỉnh nha", 3, false),
			kw("tẩy trắng răng", 3, false),
			kw("phòng khám", 2, false),
		},
		ImageIDs: []string{"dental_1", "dental_2", "dental_3", "dental_4"},
		SocialProof: []any{
			map[string]any{"value": "15.000+", "label": "Ca niềng & phục hình"},
			map[string]any{"value": "10 năm", "label": "Bảo hành chính hãng"},
			map[string]any{"value": "0%", "label": "Trả góp linh hoạt"},
			map[string]any{"value": "99%", "label": "Khách hàng hài lòng"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Nha Khoa Elite Smile",
			Tagline:             "NHA KHOA CHUẨN QUỐC TẾ — AN TÂM TỪNG NỤ CƯỜI",
			Headline:            "Kiến Tạo Nụ Cười Đều Đẹp & Ăn Nhai Chắc Khỏe Không Đau Sau 48 Giờ",
			Subheadline:         "Bác sĩ chuyên khoa RHM trực tiếp thăm khám cùng máy scan 3D, hợp đồng bảo hành chính hãng 10 năm và hỗ trợ trả góp 0%.",
			DiscountText:        "Tặng gói chụp phim CT ConeBeam 3D trị giá 1.500.000đ & ưu đãi 30% hôm nay",
			PrimaryColorHex:     "#0284c7",
			AccentColorHex:      "#0d9488",
			HeroImage:           VerifiedImageCatalog["dental_1"],
			Hotline:             "0902668899",
			HeroVariant:         "split-image",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "lead-form-split",
			Features: []FeatureItem{
				{Title: "Bác Sĩ Chuyên Khoa RHM", Desc: "Trên 12 năm kinh nghiệm chỉnh nha và cấy ghép, trực tiếp lập phác đồ 1:1.", Icon: "🩺"},
				{Title: "Scan 3D Không Đau — Vô Trùng", Desc: "Trang thiết bị nhập khẩu chuẩn châu Âu, phòng vô trùng khép kín Bộ Y Tế.", Icon: "🔬"},
				{Title: "Bảo Hành Minh Bạch & Trả Góp 0%", Desc: "Ký hợp đồng cam kết kết quả rõ ràng, không phát sinh chi phí phụ.", Icon: "🛡️"},
			},
			Pricing: []PricingItem{
				{Name: "Khám & Tẩy Trắng Laser", Price: "1.490.000đ", OriginalPrice: "2.500.000đ", Desc: "Chụp phim CT 3D + lấy cao răng & tẩy trắng công nghệ lạnh"},
				{Name: "Răng Sứ / Niềng Tiêu Chuẩn", Price: "18.900.000đ", OriginalPrice: "26.000.000đ", Desc: "Bảo hành chính hãng 10 năm + trả góp 0% lãi suất", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Thẩm Mỹ Toàn Hàm VIP", Price: "39.000.000đ", OriginalPrice: "52.000.000đ", Desc: "Thiết kế nụ cười DSD cá nhân hóa & chăm sóc trọn đời"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Chị Minh Anh (29 tuổi, TP.HCM)", Role: "Trưởng nhóm Nhân sự", Comment: "Mình chụp phim 3D xem trước kết quả rồi mới làm, nhẹ nhàng không đau chút nào.", Rating: 5},
				{Name: "Anh Hoàng Việt (36 tuổi, Hà Nội)", Role: "Kiến trúc sư", Comment: "Chi phí báo trọn gói từ đầu, bác sĩ dặn dò và tái khám rất kỹ.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Bọc răng sứ hoặc trồng Implant có đau không?", Answer: "Phòng khám dùng gây tê nhẹ không đau và thiết bị siêu âm giúp hồi phục nhanh sau 24-48 giờ."},
				{Question: "Có hỗ trợ trả góp 0% không?", Answer: "Có, hỗ trợ trả góp 0% qua thẻ tín dụng hoặc chia theo từng giai đoạn điều trị."},
			},
		},
	},
	{
		ID: "spa",
		Keywords: []keywordRule{
			kw("thẩm mỹ", 4, false),
			kw("chăm sóc da", 4, false),
			kw("da liễu", 4, false),
			kw("giảm béo", 3, false),
			kw("trị mụn", 3, false),
			kw("trẻ hóa", 3, false),
			kw("spa", 3, true),
			kw("massage", 2, true),
			kw("triệt lông", 3, false),
			kw("nâng cơ", 3, false),
		},
		ImageIDs: []string{"spa_1", "spa_2", "spa_3", "spa_4"},
		SocialProof: []any{
			map[string]any{"value": "12.000+", "label": "Khách hàng phục vụ"},
			map[string]any{"value": "98%", "label": "Đánh giá hài lòng"},
			map[string]any{"value": "15 năm", "label": "Kinh nghiệm bác sĩ"},
			map[string]any{"value": "100%", "label": "Cam kết bằng văn bản"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Lumina Spa & Clinic",
			Tagline:             "CHĂM SÓC SẮC ĐẸP CHUẨN Y KHOA",
			Headline:            "Trẻ Hóa Làn Da & Lấy Lại Tự Tin Chỉ Sau 1 Liệu Trình",
			Subheadline:         "Công nghệ nhập khẩu chính hãng, bác sĩ chuyên khoa trực tiếp thăm khám, cam kết hiệu quả bằng văn bản.",
			DiscountText:        "Ưu đãi đặc biệt: Giảm 50% cho 30 khách hàng đăng ký hôm nay",
			PrimaryColorHex:     "#1d4ed8",
			AccentColorHex:      "#0284c7",
			HeroImage:           VerifiedImageCatalog["spa_1"],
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
		},
	},
	{
		ID: "cosmetics",
		Keywords: []keywordRule{
			kw("mỹ phẩm", 4, false),
			kw("skincare", 4, true),
			kw("serum", 3, true),
			kw("kem chống nắng", 4, false),
			kw("kem dưỡng", 3, false),
			kw("sữa rửa mặt", 3, false),
			kw("trị nám", 3, false),
			kw("son môi", 3, false),
		},
		ImageIDs: []string{"cosmetics_1", "cosmetics_2", "cosmetics_3", "cosmetics_4"},
		SocialProof: []any{
			map[string]any{"value": "45.000+", "label": "Sản phẩm đã bán"},
			map[string]any{"value": "14 ngày", "label": "Hoàn tiền nếu kích ứng"},
			map[string]any{"value": "4.9/5★", "label": "Khách mua lại"},
			map[string]any{"value": "100%", "label": "Phiếu công bố Bộ Y Tế"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "LumiSkin Botanicals",
			Tagline:             "DƯỢC MỸ PHẨM THUẦN CHAY — AN LÀNH CHO DA VIỆT",
			Headline:            "Phục Hồi Làn Da Sáng Khỏe & Mờ Thâm Nám Rõ Rệt Sau 14 Ngày",
			Subheadline:         "Công thức hoạt chất tinh khiết được kiểm nghiệm lâm sàng, tặng chuyên viên soi da online 1:1 và hoàn tiền 100% nếu kích ứng.",
			DiscountText:        "Ưu đãi ra mắt: Giảm 30% Combo Phục Hồi & Tặng Sữa Rửa Mặt dịu nhẹ",
			PrimaryColorHex:     "#0f766e",
			AccentColorHex:      "#14b8a6",
			HeroImage:           VerifiedImageCatalog["cosmetics_1"],
			Hotline:             "0907554433",
			HeroVariant:         "editorial-luxury",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "urgency-banner",
			Features: []FeatureItem{
				{Title: "Hoạt Chất Tinh Sạch Đạt Chuẩn", Desc: "Không paraben, không cồn khô hay hương liệu gây bí bách da nhạy cảm.", Icon: "🌿"},
				{Title: "Hiệu Quả Trên Nền Da Việt", Desc: "Kết cấu thẩm thấu nhanh, không nhờn rít trong khí hậu nhiệt đới ẩm.", Icon: "💧"},
				{Title: "Hoàn Tiền 100% Trong 14 Ngày", Desc: "Cam kết chính hãng kèm tem chống giả và chuyên viên đồng hành mỗi tuần.", Icon: "🛡️"},
			},
			Pricing: []PricingItem{
				{Name: "Chai Lẻ Dùng Thử", Price: "390.000đ", OriginalPrice: "520.000đ", Desc: "Serum phục hồi 30ml + hướng dẫn routine cá nhân"},
				{Name: "Combo Sáng Da 2 Bước", Price: "689.000đ", OriginalPrice: "990.000đ", Desc: "Serum + Kem dưỡng khóa ẩm + Freeship toàn quốc", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Routine Toàn Diện 4 Món", Price: "1.190.000đ", OriginalPrice: "1.750.000đ", Desc: "Đủ chu trình sáng/tối + tặng máy massage nâng cơ"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Bạn Khánh Linh (25 tuổi, TP.HCM)", Role: "Content Creator", Comment: "Da mình nhạy cảm dùng rất êm, sau 2 tuần vết thâm mụn dịu hẳn.", Rating: 5},
				{Name: "Chị Thanh Tâm (32 tuổi, Đà Nẵng)", Role: "Kế toán trưởng", Comment: "Thấm nhanh không bết dính, buổi sáng bôi kem chống nắng rất mượt.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Da nhạy cảm hoặc mẹ bầu có dùng được không?", Answer: "Bảng thành phần lành tính không retinoids hay paraben, an toàn cho da nhạy cảm."},
				{Question: "Nếu không hợp da có được hoàn tiền không?", Answer: "Có, hỗ trợ đổi trả hoàn tiền 100% trong vòng 14 ngày nếu có kích ứng."},
			},
		},
	},
	{
		ID: "course",
		Keywords: []keywordRule{
			kw("khóa học", 4, false),
			kw("khoá học", 4, false),
			kw("đào tạo", 3, false),
			kw("học viện", 3, false),
			kw("lớp học", 3, false),
			kw("học bổng", 3, false),
			kw("lập trình", 3, false),
			kw("edtech", 3, true),
			kw("mentor", 2, true),
			kw("ielts", 3, true),
			kw("tiếng anh", 3, false),
			kw("python", 3, true),
			kw("ai", 2, true),
		},
		ImageIDs: []string{"course_1", "course_2", "course_3", "course_4"},
		SocialProof: []any{
			map[string]any{"value": "8.500+", "label": "Học viên tốt nghiệp"},
			map[string]any{"value": "5x", "label": "Tăng hiệu suất công việc"},
			map[string]any{"value": "1:1", "label": "Mentor sửa đồ án"},
			map[string]any{"value": "96%", "label": "Áp dụng ngay sau khóa"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "NextGen Academy",
			Tagline:             "ĐÀO TẠO KỸ NĂNG THỰC CHIẾN CÙNG CHUYÊN GIA",
			Headline:            "Làm Chủ Kỹ Năng Thực Chiến & Tăng Thu Nhập Sau 30 Ngày",
			Subheadline:         "Lộ trình thực hành 1:1 trên dự án thật, kèm cặp trực tiếp và hỗ trợ việc làm.",
			DiscountText:        "Học bổng ưu đãi 40% cho 20 học viên đăng ký sớm",
			PrimaryColorHex:     "#1d4ed8",
			AccentColorHex:      "#0284c7",
			HeroImage:           VerifiedImageCatalog["course_1"],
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
		},
	},
	{
		ID: "coffee",
		Keywords: []keywordRule{
			kw("cà phê", 4, false),
			kw("trà sữa", 4, false),
			kw("rang mộc", 4, false),
			kw("đồ uống", 3, false),
			kw("quán ăn", 3, false),
			kw("nhà hàng", 3, false),
			kw("bánh ngọt", 3, false),
			kw("coffee", 3, true),
			kw("cafe", 3, true),
			kw("espresso", 3, true),
			kw("f&b", 3, false),
		},
		ImageIDs: []string{"coffee_1", "coffee_2", "coffee_3", "coffee_4"},
		SocialProof: []any{
			map[string]any{"value": "100%", "label": "Hạt chín cây tuyển chọn"},
			map[string]any{"value": "4.9/5★", "label": "Điểm đánh giá"},
			map[string]any{"value": "50.000+", "label": "Đơn giao toàn quốc"},
			map[string]any{"value": "24h", "label": "Rang mới mỗi ngày"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Mộc Roast Coffee",
			Tagline:             "CÀ PHÊ RANG MỘC NGUYÊN CHẤT TỪ ĐÀ LẠT",
			Headline:            "Đậm Vị Cà Phê Nguyên Bản Đánh Thức Ngày Mới",
			Subheadline:         "100% hạt Arabica & Robusta tuyển chọn, rang mới mỗi tuần, giao nhanh trong 2 giờ.",
			DiscountText:        "Ưu đãi ra mắt: Mua 1 tặng 1 cho đơn đầu tiên",
			PrimaryColorHex:     "#78350f",
			AccentColorHex:      "#d97706",
			HeroImage:           VerifiedImageCatalog["coffee_1"],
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
		},
	},
	{
		ID: "fashion",
		Keywords: []keywordRule{
			kw("thời trang", 4, false),
			kw("bộ sưu tập", 3, false),
			kw("váy lụa", 4, false),
			kw("áo dài", 3, false),
			kw("boutique", 3, true),
			kw("váy", 2, true),
			kw("đầm", 2, true),
			kw("lụa", 2, true),
			kw("vest", 2, true),
			kw("giày dép", 3, false),
			kw("túi xách", 3, false),
		},
		ImageIDs: []string{"fashion_1", "fashion_2", "fashion_3", "fashion_4"},
		SocialProof: []any{
			map[string]any{"value": "25.000+", "label": "Sản phẩm đã bán"},
			map[string]any{"value": "7 ngày", "label": "Đổi size tận nơi"},
			map[string]any{"value": "4.9/5★", "label": "Khách hàng yêu thích"},
			map[string]any{"value": "100%", "label": "Chất liệu tuyển chọn"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Mây Boutique",
			Tagline:             "THỜI TRANG THIẾT KẾ TỐI GIẢN CHO NÀNG HIỆN ĐẠI",
			Headline:            "Tôn Dáng Thanh Lịch Với Bộ Sưu Tập Lụa Tơ Tằm Phiên Bản Giới Hạn",
			Subheadline:         "Chất liệu lụa tự nhiên thoáng mát giữ phom chuẩn Việt, 100% ảnh thật studio, đổi size tận nhà trong 7 ngày.",
			DiscountText:        "Ưu đãi BST mới: Giảm 25% & Freeship khi đặt từ 2 sản phẩm",
			PrimaryColorHex:     "#be185d",
			AccentColorHex:      "#db2777",
			HeroImage:           VerifiedImageCatalog["fashion_1"],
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
		},
	},
	{
		ID: "realestate",
		Keywords: []keywordRule{
			kw("bất động sản", 4, false),
			kw("căn hộ", 4, false),
			kw("chung cư", 4, false),
			kw("biệt thự", 4, false),
			kw("nhà phố", 3, false),
			kw("đất nền", 3, false),
			kw("shophouse", 3, true),
			kw("penthouse", 3, true),
			kw("sổ hồng", 3, false),
			kw("dự án", 2, false),
			kw("bds", 3, true),
		},
		ImageIDs: []string{"realestate_1", "realestate_2", "realestate_3", "realestate_4"},
		SocialProof: []any{
			map[string]any{"value": "100%", "label": "Pháp lý sổ hồng lâu dài"},
			map[string]any{"value": "0%", "label": "Lãi suất hỗ trợ 24 tháng"},
			map[string]any{"value": "8%", "label": "Chiết khấu thanh toán sớm"},
			map[string]any{"value": "7.5%/năm", "label": "Tỷ suất cho thuê kỳ vọng"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "The Riverside Residences",
			Tagline:             "KHU ĐÔ THỊ SINH THÁI VIEW SÔNG TRUNG TÂM",
			Headline:            "Sở Hữu Căn Hộ View Sông Trung Tâm Với Vốn Tự Có Chỉ Từ 450 Triệu",
			Subheadline:         "Pháp lý sổ hồng lâu dài, ngân hàng hỗ trợ lãi suất 0% trong 24 tháng và nhận ngay bảng tính dòng tiền cho thuê thực tế.",
			DiscountText:        "Chiết khấu 8% & Tặng gói nội thất 120 triệu cho 15 suất giữ chỗ sớm",
			PrimaryColorHex:     "#0f172a",
			AccentColorHex:      "#b45309",
			HeroImage:           VerifiedImageCatalog["realestate_1"],
			Hotline:             "0903999888",
			HeroVariant:         "dark-spotlight",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "comparison-highlight",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "lead-form-split",
			Features: []FeatureItem{
				{Title: "Vị Trí Kết Nối Vàng", Desc: "Liền kề tuyến metro & đại lộ trung tâm, chỉ 10 phút di chuyển vào lõi đô thị.", Icon: "📍"},
				{Title: "Pháp Lý Chuẩn Sổ Hồng", Desc: "Giấy phép xây dựng & văn bản đủ điều kiện bán hàng minh bạch từ chủ đầu tư.", Icon: "📜"},
				{Title: "Thanh Toán Giãn Nhẹ 1%/Tháng", Desc: "Hỗ trợ ân hạn nợ gốc 24 tháng, tối ưu dòng vốn cho nhà đầu tư và gia đình trẻ.", Icon: "🏦"},
			},
			Pricing: []PricingItem{
				{Name: "Căn 1PN+ (48–54m²)", Price: "2,15 Tỷ", OriginalPrice: "2,35 Tỷ", Desc: "Phù hợp chuyên gia trẻ & khai thác cho thuê 14–16 triệu/tháng"},
				{Name: "Căn 2PN Góc View Sông", Price: "3,25 Tỷ", OriginalPrice: "3,60 Tỷ", Desc: "2 mặt thoáng, tặng gói nội thất bếp châu Âu 120 triệu", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Căn 3PN / Duplex VIP", Price: "4,90 Tỷ", OriginalPrice: "5,45 Tỷ", Desc: "Thang máy riêng, chỗ đậu ô tô định danh trọn đời"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Anh Đức Thịnh (41 tuổi, TP.HCM)", Role: "Nhà đầu tư BĐS", Comment: "Mình chọn vì pháp lý rõ ràng và chủ đầu tư bàn giao các phân khu trước đúng hạn.", Rating: 5},
				{Name: "Chị Bảo Ngọc (34 tuổi, Hà Nội)", Role: "Quản lý Tài chính", Comment: "Lịch thanh toán nhẹ nên gia đình không bị áp lực dòng tiền hàng tháng.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Dự án đã có giấy phép và pháp lý sổ hồng chưa?", Answer: "Đã hoàn thiện đầy đủ pháp lý đầu tư và cam kết cấp sổ hồng sở hữu lâu dài."},
				{Question: "Chính sách vay ngân hàng áp dụng thế nào?", Answer: "Hỗ trợ vay tối đa 70% giá trị căn hộ với lãi suất 0% và ân hạn nợ gốc trong 24 tháng."},
			},
		},
	},
	{
		ID: "interior",
		Keywords: []keywordRule{
			kw("nội thất", 4, false),
			kw("kiến trúc", 4, false),
			kw("thi công", 3, false),
			kw("thiết kế nhà", 4, false),
			kw("tủ bếp", 3, false),
			kw("showroom nội thất", 4, false),
			kw("bản vẽ 3d", 3, false),
			kw("cải tạo nhà", 3, false),
		},
		ImageIDs: []string{"interior_1", "interior_2", "interior_3", "interior_4"},
		SocialProof: []any{
			map[string]any{"value": "380+", "label": "Công trình đã bàn giao"},
			map[string]any{"value": "21 ngày", "label": "Hoàn thiện chuẩn 3D"},
			map[string]any{"value": "5 năm", "label": "Bảo hành kết cấu gỗ"},
			map[string]any{"value": "0đ", "label": "Chi phí phát sinh"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Atelier Mộc Kiến",
			Tagline:             "THIẾT KẾ & THI CÔNG NỘI THẤT TRỌN GÓI TẠI XƯỞNG",
			Headline:            "Thiết Kế & Thi Công Nội Thất Trọn Gói Chuẩn Bản Vẽ 3D Trong 21 Ngày",
			Subheadline:         "Xưởng sản xuất trực tiếp dùng ván An Cường chính hãng giúp tiết kiệm 25%, cam kết hợp đồng không phát sinh và bảo hành 5 năm.",
			DiscountText:        "Miễn 100% phí thiết kế 3D trị giá 15.000.000đ khi ký thi công trong tháng này",
			PrimaryColorHex:     "#44403c",
			AccentColorHex:      "#d97706",
			HeroImage:           VerifiedImageCatalog["interior_1"],
			Hotline:             "0904223344",
			HeroVariant:         "editorial-luxury",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "lead-form-split",
			Features: []FeatureItem{
				{Title: "Chuẩn Xác 99% Bản Vẽ 3D", Desc: "Kiến trúc sư trực tiếp khảo sát, đo đạc thực tế trước khi sản xuất CNC.", Icon: "📐"},
				{Title: "Xưởng Trực Tiếp — Không Trung Gian", Desc: "Sử dụng gỗ An Cường và phụ kiện Hafele chính hãng có CO/CQ rõ ràng.", Icon: "🪚"},
				{Title: "Cam Kết Không Đội Vốn", Desc: "Bảng bóc tách khối lượng chi tiết từng hạng mục, phạt chậm tiến độ trong hợp đồng.", Icon: "🛡️"},
			},
			Pricing: []PricingItem{
				{Name: "Gói Thiết Kế 3D", Price: "180.000đ/m²", OriginalPrice: "250.000đ/m²", Desc: "Full hồ sơ phối cảnh 3D + bản vẽ kỹ thuật điện nước"},
				{Name: "Trọn Gói Căn Hộ 2PN", Price: "139.000.000đ", OriginalPrice: "175.000.000đ", Desc: "Phòng khách + bếp + 2 phòng ngủ (Miễn 100% phí 3D)", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Biệt Thự / Gỗ Tự Nhiên", Price: "Từ 320.000.000đ", OriginalPrice: "390.000.000đ", Desc: "Gỗ óc chó / sồi Mỹ nhập khẩu & hệ thống Smarthome"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Anh Quang Huy (35 tuổi, Hà Nội)", Role: "Kỹ sư Xây dựng", Comment: "Mình rất kỹ phần mộng và phụ kiện nhưng nhận nhà thấy đường keo sắc nét đúng bản vẽ.", Rating: 5},
				{Name: "Chị Lan Phương (31 tuổi, TP.HCM)", Role: "Giảng viên", Comment: "Đúng 20 ngày xong gọn sạch sẽ, không phát sinh thêm đồng nào ngoài hợp đồng.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Xưởng có cam kết đúng loại gỗ An Cường trong hợp đồng không?", Answer: "Có, khách hàng kiểm tra tem ván thực tế tại công trình trước khi lắp đặt."},
				{Question: "Chính sách bảo hành sau bàn giao ra sao?", Answer: "Bảo hành 5 năm phần kết cấu gỗ và bảo trì trọn đời định kỳ 6 tháng/lần."},
			},
		},
	},
	{
		ID: "travel",
		Keywords: []keywordRule{
			kw("du lịch", 4, false),
			kw("khách sạn", 4, false),
			kw("nghỉ dưỡng", 4, false),
			kw("resort", 4, true),
			kw("homestay", 4, true),
			kw("villa", 3, true),
			kw("tour", 3, true),
			kw("du thuyền", 4, false),
			kw("đặt phòng", 3, false),
			kw("vé máy bay", 3, false),
		},
		ImageIDs: []string{"travel_1", "travel_2", "travel_3", "travel_4"},
		SocialProof: []any{
			map[string]any{"value": "22.000+", "label": "Du khách đã phục vụ"},
			map[string]any{"value": "30%", "label": "Tiết kiệm hơn đặt lẻ"},
			map[string]any{"value": "4.9/5★", "label": "Đánh giá chuyến đi"},
			map[string]any{"value": "24/7", "label": "Hỗ trợ suốt hành trình"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Azure Horizon Travel",
			Tagline:             "COMBO NGHỈ DƯỠNG & TOUR THIẾT KẾ RIÊNG",
			Headline:            "Kỳ Nghỉ 3N2Đ Trọn Gói Resort 5 Sao View Biển — Xách Vali Lên Và Đi",
			Subheadline:         "Bao gồm vé khứ hồi, xe đưa đón sân bay, buffet sáng và lịch trình trải nghiệm tinh tuyển; cam kết không phụ thu phát sinh.",
			DiscountText:        "Giảm 25% & Tặng bữa tối BBQ hải sản cho nhóm từ 4 khách đặt hôm nay",
			PrimaryColorHex:     "#0369a1",
			AccentColorHex:      "#0ea5e9",
			HeroImage:           VerifiedImageCatalog["travel_1"],
			Hotline:             "0905112233",
			HeroVariant:         "video-lead",
			FeaturesVariant:     "bento-grid",
			PricingVariant:      "featured-ribbon",
			TestimonialsVariant: "metric-cards",
			CtaVariant:          "urgency-banner",
			Features: []FeatureItem{
				{Title: "Lịch Trình Tự Do — Không Ép Mua Sắm", Desc: "Thiết kế nhịp nghỉ thư giãn, kết hợp điểm check-in bản địa ít đông đúc.", Icon: "🌴"},
				{Title: "Combo Trọn Gói Tiết Kiệm 30%", Desc: "Giá vé + phòng resort 5 sao tốt hơn so với tự đặt từng dịch vụ riêng lẻ.", Icon: "✈️"},
				{Title: "Dời Ngày Miễn Phí Trước 7 Ngày", Desc: "Hỗ trợ xuất hóa đơn VAT cho công ty và chăm sóc 24/7 suốt kỳ nghỉ.", Icon: "🛎️"},
			},
			Pricing: []PricingItem{
				{Name: "Combo 2N1Đ Cuối Tuần", Price: "2.490.000đ", OriginalPrice: "3.300.000đ", Desc: "Phòng Deluxe + Buffet sáng + Đưa đón 2 chiều"},
				{Name: "Trọn Gói 3N2Đ Nghỉ Dưỡng", Price: "4.690.000đ", OriginalPrice: "6.400.000đ", Desc: "Vé khứ hồi + Resort 5 sao + Tour đảo & bữa tối BBQ", Badge: "BÁN CHẠY NHẤT"},
				{Name: "Villa Riêng / Team Building", Price: "14.900.000đ", OriginalPrice: "19.500.000đ", Desc: "Villa 4 phòng ngủ hồ bơi riêng cho gia đình hoặc đoàn công ty"},
			},
			Testimonials: []TestimonialItem{
				{Name: "Gia đình anh Tuấn Kiệt (TP.HCM)", Role: "Kỳ nghỉ Phú Quốc", Comment: "Từ xe đón sân bay tới phòng view biển đều chuẩn như tư vấn, các bé rất thích.", Rating: 5},
				{Name: "Chị Mai Hương (Hà Nội)", Role: "HR Team Outing", Comment: "Đặt cho đoàn 28 người mà khâu vé, ăn uống và gala dinner rất mượt.", Rating: 5},
			},
			FAQ: []FAQItem{
				{Question: "Nếu công việc đột xuất có được đổi ngày bay/phòng không?", Answer: "Hỗ trợ dời ngày miễn phí 1 lần trước giờ khởi hành từ 7 ngày trở lên."},
				{Question: "Giá đã bao gồm thuế phí và phụ thu cuối tuần chưa?", Answer: "Báo giá minh bạch trọn gói thuế phí trước khi xác nhận giữ suất."},
			},
		},
	},
	{
		ID: "b2b",
		Keywords: []keywordRule{
			kw("doanh nghiệp", 3, false),
			kw("phần mềm", 4, false),
			kw("tự động hóa", 4, false),
			kw("giải pháp số", 4, false),
			kw("tài chính", 3, false),
			kw("bảo hiểm", 3, false),
			kw("ô tô", 3, false),
			kw("kế toán", 3, false),
			kw("b2b", 4, true),
			kw("saas", 4, true),
			kw("crm", 4, true),
			kw("erp", 4, true),
		},
		ImageIDs: []string{"b2b_1", "b2b_2", "b2b_3", "b2b_4"},
		SocialProof: []any{
			map[string]any{"value": "500+", "label": "Doanh nghiệp tin dùng"},
			map[string]any{"value": "99%", "label": "Đúng tiến độ cam kết"},
			map[string]any{"value": "15 phút", "label": "Hỗ trợ kỹ thuật"},
			map[string]any{"value": "24/7", "label": "Đồng hành vận hành"},
		},
		Preset: TemplateBlockConfig{
			BrandName:           "Việt Phát Solutions",
			Tagline:             "GIẢI PHÁP SỐ & TĂNG TRƯỞNG DOANH NGHIỆP BỀN VỮNG",
			Headline:            "Chuẩn Hóa Vận Hành & Nhân Đôi Tỷ Lệ Chốt Đơn Cho Doanh Nghiệp Trong 14 Ngày",
			Subheadline:         "Triển khai trọn gói hệ thống tự động hóa, đo lường hiệu quả thời gian thực và cam kết SLA đồng hành 24/7.",
			DiscountText:        "Ưu đãi doanh nghiệp: Tặng gói tư vấn lộ trình & setup trị giá 5.000.000đ",
			PrimaryColorHex:     "#0f172a",
			AccentColorHex:      "#2563eb",
			HeroImage:           VerifiedImageCatalog["b2b_1"],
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
		},
	},
}

var industryByID = func() map[string]IndustrySpec {
	m := make(map[string]IndustrySpec, len(industrySpecs))
	for _, spec := range industrySpecs {
		m[spec.ID] = spec
	}
	return m
}()

func normalizeIndustryKey(raw string) string {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" || key == "general" {
		return "general"
	}
	if _, ok := industryByID[key]; ok {
		return key
	}
	return "general"
}

func industryPlaybookFor(industry string) string {
	key := normalizeIndustryKey(industry)
	if key == "general" {
		key = "b2b"
	}
	data, err := industryPlaybookFS.ReadFile("prompts/industries/" + key + ".txt")
	if err != nil {
		data, _ = industryPlaybookFS.ReadFile("prompts/industries/b2b.txt")
	}
	return string(data)
}

func industryImageIDsList(industry string) string {
	key := normalizeIndustryKey(industry)
	if key == "general" {
		key = "b2b"
	}
	spec := industryByID[key]
	return strings.Join(spec.ImageIDs, ", ")
}

// DetectIndustry phân loại ngành theo từ khóa chuẩn xác, dùng word-boundary cho từ ngắn như "ai", "spa", "b2b".
func DetectIndustry(prompt string) string {
	lower := strings.ToLower(prompt)
	best := "general"
	bestScore := 0

	for _, spec := range industrySpecs {
		score := 0
		for _, r := range spec.Keywords {
			matched := false
			if r.wordBoundary && r.re != nil {
				matched = r.re.MatchString(lower)
			} else {
				matched = strings.Contains(lower, r.term)
			}
			if matched {
				score += r.weight
			}
		}
		if score > bestScore {
			best = spec.ID
			bestScore = score
		}
	}
	return best
}

func presetForIndustry(industry string) TemplateBlockConfig {
	key := normalizeIndustryKey(industry)
	if key == "general" {
		return industryByID["b2b"].Preset
	}
	return industryByID[key].Preset
}

func socialProofForIndustry(industry string) []any {
	key := normalizeIndustryKey(industry)
	if key == "general" {
		return industryByID["b2b"].SocialProof
	}
	return industryByID[key].SocialProof
}

var safeDataImageRe = regexp.MustCompile(`(?i)^data:image/(?:jpeg|png|webp);base64,`)

// resolveIndustryImage ánh xạ imageId từ LLM sang URL đã kiểm chứng HTTP 200.
// Tuyệt đối không dùng URL lạ do AI tự bịa bên ngoài kho đã kiểm chứng (trừ /uploads/ hoặc data:image/(jpeg|png|webp);base64,).
func resolveIndustryImage(industry, imageID, rawURL, prompt string) string {
	id := strings.ToLower(strings.TrimSpace(imageID))
	if u, ok := VerifiedImageCatalog[id]; ok {
		return u
	}
	trimmed := strings.TrimSpace(rawURL)
	if verifiedImageURLSet[trimmed] {
		return trimmed
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "/uploads/") || safeDataImageRe.MatchString(trimmed) {
		return trimmed
	}
	key := normalizeIndustryKey(industry)
	if key == "general" {
		key = "b2b"
	}
	pool := industryByID[key].ImageIDs
	if len(pool) == 0 {
		return VerifiedImageCatalog["b2b_1"]
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.TrimSpace(prompt)))
	picked := pool[int(h.Sum32())%len(pool)]
	return VerifiedImageCatalog[picked]
}

var (
	explicitBrandRe = regexp.MustCompile(`(?i)(?:thương hiệu|hãng|cho|dự án)\s+([^\n,.;:!?]{2,56})`)
	leadingEntityRe = regexp.MustCompile(`^(?i)(?:quán|tiệm|thương hiệu|hãng|dự án|công ty|shop|boutique|cửa hàng|trung tâm)\s+`)
	brandSplitRe    = regexp.MustCompile(`(?i)\s+(?:giảm\s+\d|mua\s+\d|ưu đãi|tặng\s+|có\s+form|chuyên\s+|rang\s+xay|giá\s+|với\s+|gồm\s+|trong\s+\d|tại\s+|cho\s+|học bổng)`)
	brandLeadTrimRe = regexp.MustCompile(`^(?i)(?:(?:tạo|viết|làm|xây dựng)\s+(?:một\s+)?)?(?:landing\s+page|trang(?:\s+web)?|website)\s+(?:(?:bán|giới thiệu|mở bán|đặt phòng|nhượng quyền|bộ sưu tập|thiết kế(?:\s+nhà)?|thi công)\s+)*(?:(?:cà phê|thời trang(?:\s+nữ)?|mỹ phẩm(?:\s+thiên nhiên)?|kem chống nắng(?:\s+kiềm dầu)?|nội thất|du lịch|khóa học|căn hộ|áo dài(?:\s+lụa)?|trà sữa|nha khoa|thẩm mỹ(?:\s+viện)?|phòng khám)\s+)*`)
	properNounRunRe = regexp.MustCompile(`(?:^|[^\p{L}\p{N}])(\p{Lu}[\p{L}\p{N}'’&.-]+(?:\s+\p{Lu}[\p{L}\p{N}'’&.-]+){0,3})`)
)

func cleanExtractedBrand(cand string) string {
	if loc := brandSplitRe.FindStringIndex(cand); loc != nil {
		cand = cand[:loc[0]]
	}
	cand = strings.Trim(cand, ` "'“”‘’:-,`)
	lower := strings.ToLower(cand)
	genericTerms := map[string]bool{
		"landing page": true, "spa": true, "nha khoa": true, "khóa học": true,
		"cà phê": true, "thời trang": true, "mỹ phẩm": true, "bất động sản": true,
		"nội thất": true, "du lịch": true, "doanh nghiệp": true, "phần mềm": true,
		"khách hàng": true, "gia đình": true, "người mới": true, "người đi làm": true,
		"nhà đầu tư": true, "nữ": true, "nam": true,
		"da nhạy cảm": true, "da dầu": true, "da khô": true, "dân văn phòng": true,
		"mẹ bầu": true, "học sinh": true, "sinh viên": true, "thuê căn hộ": true,
		"b2b": true, "saas": true, "crm": true, "erp": true, "ai": true,
		"ielts": true, "seo": true, "roi": true, "vip": true, "edtech": true,
		"resort": true, "villa": true, "homestay": true, "boutique": true,
	}
	if cand == "" || genericTerms[lower] {
		return ""
	}
	if runes := []rune(cand); len(runes) < 2 || len(runes) > 45 {
		return ""
	}
	return cand
}

// extractBrandFromPrompt trích tên thương hiệu cụ thể từ câu lệnh tiếng Việt để Smart Engine không đè bằng tên mẫu.
func extractBrandFromPrompt(prompt string) string {
	// 1. Ưu tiên marker tường minh cuối cùng ("cho ...", "thương hiệu ...", "dự án ...")
	matches := explicitBrandRe.FindAllStringSubmatch(prompt, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		raw := strings.TrimSpace(matches[i][1])
		raw = leadingEntityRe.ReplaceAllString(raw, "")
		if cleaned := cleanExtractedBrand(raw); cleaned != "" {
			return cleaned
		}
	}

	// 2. Fallback: bắt cụm danh từ riêng viết hoa sau phần mở đầu ngành hàng (VD: "cà phê The Mộc rang xay", "thời trang nữ L'AURA Boutique")
	tail := strings.TrimSpace(brandLeadTrimRe.ReplaceAllString(prompt, ""))
	if tail != "" && tail != strings.TrimSpace(prompt) {
		if m := properNounRunRe.FindStringSubmatch(tail); len(m) >= 2 {
			if cleaned := cleanExtractedBrand(m[1]); cleaned != "" {
				return cleaned
			}
		}
	}
	return ""
}
