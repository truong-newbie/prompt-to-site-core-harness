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
	})
	if strings.Contains(previewHTML, "fbevents.js") {
		t.Fatal("expected DisablePixels=true to suppress Meta pixel script")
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
