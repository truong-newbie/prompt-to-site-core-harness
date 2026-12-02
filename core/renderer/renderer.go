package renderer

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const DefaultPublicOGImage = "https://prompttosite.online/opengraph-image"

func resolvePublicOGImage(marketing *MarketingConfig, heroImage string) string {
	if marketing != nil {
		if candidate := strings.TrimSpace(marketing.OGImage); strings.HasPrefix(strings.ToLower(candidate), "https://") {
			return candidate
		}
	}
	trimmedHero := strings.TrimSpace(heroImage)
	if strings.HasPrefix(strings.ToLower(trimmedHero), "https://") {
		return trimmedHero
	}
	if appURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_APP_URL")), "/"); strings.HasPrefix(strings.ToLower(appURL), "https://") {
		return appURL + "/opengraph-image"
	}
	return DefaultPublicOGImage
}

type BlockItem struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Variant string         `json:"variant"`
	Visible bool           `json:"visible"`
	Props   map[string]any `json:"props"`
}

type BlockTheme struct {
	BrandName         string `json:"brandName"`
	PrimaryColorHex   string `json:"primaryColorHex"`
	AccentColorHex    string `json:"accentColorHex"`
	FontFamily        string `json:"fontFamily,omitempty"`
	HidePlatformBadge bool   `json:"hidePlatformBadge,omitempty"`
}

type BlockDocumentV2 struct {
	SchemaVersion int              `json:"schemaVersion"`
	Theme         BlockTheme       `json:"theme"`
	Blocks        []BlockItem      `json:"blocks"`
	Marketing     *MarketingConfig `json:"marketing,omitempty"`
}

type RenderOptions struct {
	EditMode          bool
	ReadOnly          bool
	LeadEndpoint      string
	PrivacyURL        string
	HidePlatformBadge *bool
	CanonicalURL      string
	DisablePixels     bool
}

var (
	shellTemplate  = loadShellTemplate()
	blockTemplates = loadBlockTemplates()

	eachRe        = regexp.MustCompile(`\{\{#each\s+([\w.]+)\}\}([\s\S]*?)\{\{\/each\}\}`)
	ifOpenRe      = regexp.MustCompile(`\{\{#if\s+([\w.]+)\}\}`)
	tokenRe       = regexp.MustCompile(`\{\{\{([\w.]+)\}\}\}|\{\{((?:tel|url|stars|initial):)?([\w.@]+)\}\}`)
	safeAnchorRe  = regexp.MustCompile(`^#[a-zA-Z0-9_-]*$`)
	safeDataImgRe = regexp.MustCompile(`(?i)^data:image\/(jpeg|png|webp);base64,`)
	safeHexRe     = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	nonTelRe      = regexp.MustCompile(`[^\d+]`)
)

func EscapeHTML(value any) string {
	s := toString(value)
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if x == math.Trunc(x) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func telHref(v any) string {
	return nonTelRe.ReplaceAllString(toString(v), "")
}

func safeURL(v any) string {
	s := strings.TrimSpace(toString(v))
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "/uploads/") ||
		strings.HasPrefix(lower, "/s/") ||
		lower == "/chinh-sach" ||
		strings.HasPrefix(lower, "tel:") ||
		strings.HasPrefix(lower, "mailto:") ||
		safeAnchorRe.MatchString(s) ||
		safeDataImgRe.MatchString(s) {
		return s
	}
	return "#"
}

func safeHexColor(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	if safeHexRe.MatchString(trimmed) {
		return trimmed
	}
	return fallback
}

func starsStr(v any) string {
	n := 5
	switch x := v.(type) {
	case float64:
		n = int(math.Round(x))
	case int:
		n = x
	case string:
		if parsed, err := strconv.ParseFloat(x, 64); err == nil {
			n = int(math.Round(parsed))
		}
	}
	if n < 1 {
		n = 1
	}
	if n > 5 {
		n = 5
	}
	return strings.Repeat("★", n) + strings.Repeat("☆", 5-n)
}

func initialStr(v any) string {
	s := strings.TrimSpace(toString(v))
	if s == "" {
		return "P"
	}
	r, _ := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return "P"
	}
	return string(r)
}

func jsLiteral(v any) string {
	b, _ := json.Marshal(v)
	s := string(b)
	s = strings.ReplaceAll(s, "<", `\u003c`)
	s = strings.ReplaceAll(s, "|", "")
	return s
}

func resolvePath(ctx map[string]any, pathStr string) any {
	if pathStr == "@index" {
		return ctx["@index"]
	}
	parts := strings.Split(pathStr, ".")
	var cur any = ctx
	for _, p := range parts {
		if cur == nil {
			return nil
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

func isTruthy(val any) bool {
	if val == nil {
		return false
	}
	switch x := val.(type) {
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case int:
		return x != 0
	case []any:
		return len(x) > 0
	default:
		return true
	}
}

func renderIfBlocks(tpl string, ctx map[string]any) string {
	out := tpl
	for pass := 0; pass < 5; pass++ {
		changed := false
		// Tìm {{#if ...}} ở lớp trong cùng (không chứa {{#if bên trong trước {{/if}})
		var b strings.Builder
		pos := 0
		for {
			loc := ifOpenRe.FindStringSubmatchIndex(out[pos:])
			if loc == nil {
				b.WriteString(out[pos:])
				break
			}
			openStart := pos + loc[0]
			openEnd := pos + loc[1]
			pathStr := out[pos+loc[2] : pos+loc[3]]

			closeIdx := strings.Index(out[openEnd:], "{{/if}}")
			if closeIdx == -1 {
				b.WriteString(out[pos:])
				break
			}
			body := out[openEnd : openEnd+closeIdx]
			if strings.Contains(body, "{{#if ") {
				// Có if lồng bên trong: ghi tới openEnd rồi tiếp tục tìm lớp trong cùng
				b.WriteString(out[pos:openEnd])
				pos = openEnd
				continue
			}

			changed = true
			b.WriteString(out[pos:openStart])
			parts := strings.SplitN(body, "{{else}}", 2)
			thenPart := parts[0]
			elsePart := ""
			if len(parts) == 2 {
				elsePart = parts[1]
			}
			if isTruthy(resolvePath(ctx, pathStr)) {
				b.WriteString(thenPart)
			} else {
				b.WriteString(elsePart)
			}
			pos = openEnd + closeIdx + len("{{/if}}")
		}
		out = b.String()
		if !changed {
			break
		}
	}
	return out
}

func RenderTemplateString(tpl string, ctx map[string]any) string {
	// 1. {{#each path}}...{{/each}}
	out := eachRe.ReplaceAllStringFunc(tpl, func(m string) string {
		sub := eachRe.FindStringSubmatch(m)
		if len(sub) < 3 {
			return ""
		}
		arrRaw := resolvePath(ctx, sub[1])
		arr, ok := arrRaw.([]any)
		if !ok {
			return ""
		}
		var sb strings.Builder
		for idx, item := range arr {
			childCtx := make(map[string]any, len(ctx)+2)
			for k, v := range ctx {
				childCtx[k] = v
			}
			childCtx["item"] = item
			childCtx["@index"] = idx
			sb.WriteString(RenderTemplateString(sub[2], childCtx))
		}
		return sb.String()
	})

	// 2. {{#if path}}...{{else}}...{{/if}}
	out = renderIfBlocks(out, ctx)

	// 3. Thay thế {{{raw}}} và {{helper:path}} / {{path}} trong CÙNG 1 lượt
	// (tránh varRe khớp nhầm bên trong {{{...}}} và ngăn tái thực thi {{...}} từ user props trong blocksHtml)
	out = tokenRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := tokenRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return ""
		}
		if sub[1] != "" {
			return toString(resolvePath(ctx, sub[1]))
		}
		prefix, pathStr := sub[2], sub[3]
		val := resolvePath(ctx, pathStr)
		switch prefix {
		case "tel:":
			return EscapeHTML(telHref(val))
		case "url:":
			return EscapeHTML(safeURL(val))
		case "stars:":
			return EscapeHTML(starsStr(val))
		case "initial:":
			return EscapeHTML(initialStr(val))
		default:
			return EscapeHTML(val)
		}
	})

	return out
}

func RenderSingleBlockHTML(block BlockItem, doc BlockDocumentV2, opts RenderOptions) string {
	if !block.Visible {
		return ""
	}
	variants, ok := blockTemplates[block.Type]
	if !ok || len(variants) == 0 {
		return ""
	}
	tpl, ok := variants[block.Variant]
	if !ok {
		for _, v := range variants {
			tpl = v
			break
		}
	}
	showPlatformBadge := !doc.Theme.HidePlatformBadge
	if opts.HidePlatformBadge != nil {
		showPlatformBadge = !*opts.HidePlatformBadge
	}
	ce := "false"
	if opts.EditMode {
		ce = "true"
	}
	privacyURL := opts.PrivacyURL
	if privacyURL == "" {
		privacyURL = "#orderSection"
	}

	props := block.Props
	if props == nil {
		props = map[string]any{}
	}

	return RenderTemplateString(tpl, map[string]any{
		"block": map[string]any{"id": block.ID, "type": block.Type, "variant": block.Variant},
		"props": props,
		"theme": map[string]any{
			"brandName":         doc.Theme.BrandName,
			"primaryColorHex":   doc.Theme.PrimaryColorHex,
			"accentColorHex":    doc.Theme.AccentColorHex,
			"brandInitial":      initialStr(doc.Theme.BrandName),
			"showPlatformBadge": showPlatformBadge,
		},
		"runtime": map[string]any{
			"ce":         ce,
			"privacyUrl": privacyURL,
		},
	})
}

func RenderBlockDocumentHTML(doc BlockDocumentV2, opts RenderOptions) string {
	var navProps, heroProps, footerProps map[string]any
	for _, b := range doc.Blocks {
		switch b.Type {
		case "navbar":
			navProps = b.Props
		case "hero":
			heroProps = b.Props
		case "footer":
			footerProps = b.Props
		}
	}

	brandName := toString(navProps["brandName"])
	if brandName == "" {
		brandName = doc.Theme.BrandName
	}
	if brandName == "" {
		brandName = "PromptToSite"
	}
	tagline := toString(navProps["tagline"])
	heroHeadline := toString(heroProps["headline"])
	title := brandName
	if tagline != "" {
		title = brandName + " - " + tagline
	} else if heroHeadline != "" {
		title = brandName + " — " + heroHeadline
	}
	description := toString(heroProps["subheadline"])
	if description == "" {
		description = brandName
	}
	hotline := toString(navProps["hotline"])
	if hotline == "" {
		hotline = toString(footerProps["hotline"])
	}

	var renderedBlocks []string
	for _, b := range doc.Blocks {
		if h := RenderSingleBlockHTML(b, doc, opts); h != "" {
			renderedBlocks = append(renderedBlocks, h)
		}
	}

	bodyEditClass := ""
	if opts.EditMode && !opts.ReadOnly {
		bodyEditClass = "edit-mode-active"
	}
	leadEndpoint := opts.LeadEndpoint
	if leadEndpoint == "" {
		leadEndpoint = "/api/leads"
	}
	primary := safeHexColor(doc.Theme.PrimaryColorHex, "#1d4ed8")
	accent := safeHexColor(doc.Theme.AccentColorHex, "#0284c7")

	marketing := NormalizeMarketingConfig(doc.Marketing)
	ogTitle := title
	ogDescription := description
	ogImage := resolvePublicOGImage(marketing, toString(heroProps["heroImage"]))
	if marketing != nil {
		if marketing.OGTitle != "" {
			ogTitle = marketing.OGTitle
		}
		if marketing.OGDescription != "" {
			ogDescription = marketing.OGDescription
		}
	}
	ogURL := strings.TrimSpace(opts.CanonicalURL)
	pixelSnippet := ""
	if !opts.EditMode && !opts.DisablePixels && marketing != nil {
		pixelSnippet = BuildPixelSnippet(marketing)
	}
	fontOpt := ResolveFontOption(doc.Theme.FontFamily)

	var abConfig any = nil
	if !opts.EditMode && !opts.DisablePixels && marketing != nil && marketing.ABTestEnabled && marketing.ABHeadlineB != "" {
		abConfig = map[string]any{
			"enabled":      true,
			"headlineB":    marketing.ABHeadlineB,
			"subheadlineB": marketing.ABSubheadlineB,
			"primaryCtaB":  marketing.ABPrimaryCtaB,
		}
	}

	privacyURL := opts.PrivacyURL
	if privacyURL == "" {
		privacyURL = "#orderSection"
	}

	marketingMap := map[string]any{
		"hasZalo":            false,
		"zaloUrl":            "",
		"hasMessenger":       false,
		"messengerUrl":       "",
		"hasAnyChat":         false,
		"countdownEnabled":   false,
		"countdownLabel":     "Ưu đãi kết thúc sau",
		"countdownEndAt":     "",
		"popupEnabled":       false,
		"popupTitle":         "Ưu đãi đặc biệt từ " + brandName,
		"popupOffer":         "Đăng ký ngay hôm nay để nhận tư vấn 1:1 và giữ suất ưu đãi tốt nhất.",
		"popupDelaySec":      12,
		"socialToastEnabled": false,
		"privacyUrl":         privacyURL,
	}
	if marketing != nil {
		marketingMap["hasZalo"] = marketing.ZaloURL != ""
		marketingMap["zaloUrl"] = marketing.ZaloURL
		marketingMap["hasMessenger"] = marketing.MessengerURL != ""
		marketingMap["messengerUrl"] = marketing.MessengerURL
		marketingMap["hasAnyChat"] = marketing.ZaloURL != "" || marketing.MessengerURL != ""
		marketingMap["countdownEnabled"] = marketing.CountdownEnabled && marketing.CountdownEndAt != ""
		if marketing.CountdownLabel != "" {
			marketingMap["countdownLabel"] = marketing.CountdownLabel
		}
		marketingMap["countdownEndAt"] = marketing.CountdownEndAt
		marketingMap["popupEnabled"] = marketing.PopupEnabled
		if marketing.PopupTitle != "" {
			marketingMap["popupTitle"] = marketing.PopupTitle
		}
		if marketing.PopupOffer != "" {
			marketingMap["popupOffer"] = marketing.PopupOffer
		}
		if marketing.PopupDelaySec > 0 {
			marketingMap["popupDelaySec"] = marketing.PopupDelaySec
		}
		marketingMap["socialToastEnabled"] = marketing.SocialToastEnabled
	}

	return RenderTemplateString(shellTemplate, map[string]any{
		"meta": map[string]any{
			"title":          title,
			"description":    description,
			"hotline":        hotline,
			"ogTitle":        ogTitle,
			"ogDescription":  ogDescription,
			"ogImage":        ogImage,
			"ogUrl":          ogURL,
			"googleFontHref": fontOpt.GoogleHref,
			"fontCss":        fontOpt.CSSFamily,
		},
		"theme": map[string]any{
			"brandName":       brandName,
			"primaryColorHex": primary,
			"accentColorHex":  accent,
		},
		"marketing": marketingMap,
		"runtime": map[string]any{
			"bodyEditClass":  bodyEditClass,
			"leadEndpointJs": jsLiteral(leadEndpoint),
			"brandNameJs":    jsLiteral(brandName),
			"abConfigJs":     jsLiteral(abConfig),
			"readOnlyJs":     jsLiteral(opts.ReadOnly),
			"pixelSnippet":   pixelSnippet,
		},
		"blocksHtml": strings.Join(renderedBlocks, "\n"),
	})
}
