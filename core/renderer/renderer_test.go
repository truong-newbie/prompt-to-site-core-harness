package renderer

import (
	"strings"
	"testing"
)

func TestRenderer_XSSAndCSSInjectionAndSafeURL(t *testing.T) {
	doc := BlockDocumentV2{
		SchemaVersion: 2,
		Theme: BlockTheme{
			BrandName:       `<script>alert(1)</script>Brand`,
			PrimaryColorHex: `#000; } body { display:none }`,
			AccentColorHex:  `#2563eb`,
			FontFamily:      "plus-jakarta",
		},
		Blocks: []BlockItem{
			{
				ID:      "blk_navbar",
				Type:    "navbar",
				Variant: "cta-bar",
				Visible: true,
				Props: map[string]any{
					"brandName": `<img src=x onerror=alert(1)>`,
					"hotline":   "0901234567",
				},
			},
			{
				ID:      "blk_hero",
				Type:    "hero",
				Variant: "split-image",
				Visible: true,
				Props: map[string]any{
					"headline":    `Tiêu đề {{meta.title}} <script>evil()</script>`,
					"subheadline": "Mô tả an toàn",
					"heroImage":   "javascript:alert(1)",
					"primaryCta":  "Đăng ký",
				},
			},
			{
				ID:      "blk_footer",
				Type:    "footer",
				Variant: "clean-business",
				Visible: true,
				Props: map[string]any{
					"brandName": "SafeBrand",
				},
			},
		},
		Marketing: &MarketingConfig{
			MetaPixelID:  "123456789012",
			ZaloURL:      "0901234567",
			OGTitle:      "OG Custom",
			PopupEnabled: true,
		},
	}

	html := RenderBlockDocumentHTML(doc, RenderOptions{
		PrivacyURL:   "/s/abc12345/chinh-sach",
		CanonicalURL: "https://filebridge.click",
	})

	if strings.Contains(html, "{&lt;") || strings.Contains(html, "{https://") {
		t.Fatal("triple-brace {{{...}}} token was corrupted into escaped braces")
	}
	if !strings.Contains(html, "{{meta.title}}") {
		t.Fatal("expected literal {{meta.title}} in user content to stay un-evaluated")
	}
	if strings.Contains(html, "<script>alert(1)</script>") || strings.Contains(html, "<script>evil()</script>") {
		t.Fatal("XSS script tag was not escaped")
	}
	if strings.Contains(html, "<img src=x onerror=alert(1)>") {
		t.Fatal("XSS img onerror was not escaped")
	}
	if strings.Contains(html, "javascript:alert(1)") {
		t.Fatal("javascript: URL was not sanitized")
	}
	if strings.Contains(html, "display:none") {
		t.Fatal("CSS injection in PrimaryColorHex was not blocked")
	}
	if !strings.Contains(html, "#1d4ed8") {
		t.Fatal("expected fallback primary color #1d4ed8 when hex is invalid")
	}
	if !strings.Contains(html, "/s/abc12345/chinh-sach") {
		t.Fatal("expected /s/abc12345/chinh-sach privacy URL to be preserved")
	}
	if !strings.Contains(html, "https://filebridge.click") {
		t.Fatal("expected canonicalUrl in og:url")
	}
	if !strings.Contains(html, "123456789012") {
		t.Fatal("expected MetaPixelID in rendered HTML when DisablePixels=false")
	}

	// DisablePixels=true must suppress pixel snippet
	previewHTML := RenderBlockDocumentHTML(doc, RenderOptions{
		PrivacyURL:    "/chinh-sach",
		DisablePixels: true,
		EditMode:      true,
		ReadOnly:      true,
	})
	if strings.Contains(previewHTML, "fbevents.js") {
		t.Fatal("expected DisablePixels=true to suppress Meta pixel script")
	}
	if strings.Contains(previewHTML, `class="antialiased pb-16 md:pb-0 edit-mode-active`) {
		t.Fatal("expected ReadOnly=true to suppress edit-mode-active on <body>")
	}
	if !strings.Contains(previewHTML, "var READ_ONLY = true === true;") {
		t.Fatal("expected ReadOnly=true to set READ_ONLY flag in template runtime")
	}
	if !strings.Contains(previewHTML, "data-p2s-anchor-bound") {
		t.Fatal("expected srcdoc anchor interception handler in rendered HTML")
	}
	if !strings.Contains(previewHTML, "/chinh-sach") {
		t.Fatal("expected /chinh-sach relative privacy URL to be preserved")
	}

	// safeURL direct checks
	if safeURL("/uploads/banner.png") != "/uploads/banner.png" {
		t.Fatal("expected /uploads/ path to be allowed")
	}
	if safeURL("http://insecure.example.com/a.jpg") != "#" {
		t.Fatal("expected plain http:// URL to be blocked")
	}
}

func TestRenderer_AllSixPremiumVariantsAndXSS(t *testing.T) {
	variants := []struct {
		typ     string
		variant string
		props   map[string]any
	}{
		{"hero", "editorial-luxury", map[string]any{"badge": "<script>1</script>", "headline": "Luxury", "subheadline": "Sub", "heroImage": "javascript:alert(1)", "primaryCta": "Go", "secondaryCta": "Price", "trustNote": "5*", "cardTitle": "T", "cardSubtitle": "S"}},
		{"hero", "video-lead", map[string]any{"badge": "B", "headline": "Video", "subheadline": "Sub", "heroImage": "https://example.com/a.jpg", "primaryCta": "Go", "secondaryCta": "Price", "trustNote": "5*", "cardTitle": "T", "cardSubtitle": "S", "hotline": "0901234567"}},
		{"features", "bento-grid", map[string]any{"eyebrow": "E", "heading": "H", "items": []map[string]any{{"icon": "⚡", "title": "<script>x</script>", "desc": "D"}}}},
		{"pricing", "featured-ribbon", map[string]any{"eyebrow": "E", "heading": "H", "subheading": "S", "items": []map[string]any{{"name": "Pro", "price": "499k", "originalPrice": "999k", "desc": "D", "badge": "HOT"}}}},
		{"testimonials", "metric-cards", map[string]any{"eyebrow": "E", "heading": "H", "items": []map[string]any{{"name": "An", "role": "CEO", "comment": "<img src=x onerror=alert(1)>", "rating": 5}}}},
		{"cta", "urgency-banner", map[string]any{"heading": "Order", "subheading": "Fast", "discountText": "-50%", "hotline": "0901234567", "submitText": "Send", "privacyNotice": "Safe"}},
	}

	for _, tc := range variants {
		doc := BlockDocumentV2{
			SchemaVersion: 2,
			Theme:         BlockTheme{BrandName: "TestBrand", PrimaryColorHex: "#1d4ed8", AccentColorHex: "#0284c7"},
			Blocks:        []BlockItem{{ID: "blk_" + tc.typ, Type: tc.typ, Variant: tc.variant, Visible: true, Props: tc.props}},
		}
		out := RenderBlockDocumentHTML(doc, RenderOptions{EditMode: true, PrivacyURL: "/chinh-sach"})
		if len(out) == 0 || !strings.Contains(out, "blk_"+tc.typ) {
			t.Fatalf("variant %s/%s failed to render", tc.typ, tc.variant)
		}
		if strings.Contains(out, "<script>1</script>") || strings.Contains(out, "<script>x</script>") || strings.Contains(out, "<img src=x onerror=alert(1)>") || strings.Contains(out, "javascript:alert(1)") {
			t.Fatalf("variant %s/%s failed XSS check", tc.typ, tc.variant)
		}
	}
}

func TestRenderer_OpenGraphFallbackAndLocale(t *testing.T) {
	doc := BlockDocumentV2{
		SchemaVersion: 2,
		Theme:         BlockTheme{BrandName: "Spa Mây", PrimaryColorHex: "#1d4ed8", AccentColorHex: "#0284c7"},
		Blocks: []BlockItem{
			{
				ID:      "blk_hero",
				Type:    "hero",
				Variant: "split-image",
				Visible: true,
				Props: map[string]any{
					"headline":    "Chăm sóc da chuyên sâu",
					"subheadline": "Giảm 40% tuần khai trương",
					"heroImage":   "data:image/png;base64,AAAA",
				},
			},
		},
	}
	html := RenderBlockDocumentHTML(doc, RenderOptions{CanonicalURL: "https://prompttosite.online/s/spamay"})
	for _, want := range []string{
		`<meta property="og:locale" content="vi_VN">`,
		`<meta property="og:site_name" content="Spa Mây">`,
		`<meta property="og:title" content="Spa Mây — Chăm sóc da chuyên sâu">`,
		`<meta property="og:description" content="Giảm 40% tuần khai trương">`,
		`<meta property="og:image" content="https://prompttosite.online/opengraph-image">`,
		`<meta property="og:image:width" content="1200">`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected %s in rendered HTML", want)
		}
	}
}
