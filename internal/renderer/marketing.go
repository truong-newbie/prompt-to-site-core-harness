package renderer

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type MarketingConfig struct {
	CustomSlug         string `json:"customSlug,omitempty"`
	MetaPixelID        string `json:"metaPixelId,omitempty"`
	TiktokPixelID      string `json:"tiktokPixelId,omitempty"`
	GA4MeasurementID   string `json:"ga4MeasurementId,omitempty"`
	ZaloURL            string `json:"zaloUrl,omitempty"`
	MessengerURL       string `json:"messengerUrl,omitempty"`
	CountdownEnabled   bool   `json:"countdownEnabled,omitempty"`
	CountdownLabel     string `json:"countdownLabel,omitempty"`
	CountdownEndAt     string `json:"countdownEndAt,omitempty"`
	OGTitle            string `json:"ogTitle,omitempty"`
	OGDescription      string `json:"ogDescription,omitempty"`
	OGImage            string `json:"ogImage,omitempty"`
	PopupEnabled       bool   `json:"popupEnabled,omitempty"`
	PopupTitle         string `json:"popupTitle,omitempty"`
	PopupOffer         string `json:"popupOffer,omitempty"`
	PopupDelaySec      int    `json:"popupDelaySec,omitempty"`
	SocialToastEnabled bool   `json:"socialToastEnabled,omitempty"`
	ABTestEnabled      bool   `json:"abTestEnabled,omitempty"`
	ABHeadlineB        string `json:"abHeadlineB,omitempty"`
	ABSubheadlineB     string `json:"abSubheadlineB,omitempty"`
	ABPrimaryCtaB      string `json:"abPrimaryCtaB,omitempty"`
}

type FontOption struct {
	ID         string
	CSSFamily  string
	GoogleHref string
}

var fontCatalog = []FontOption{
	{
		ID:         "plus-jakarta",
		CSSFamily:  "'Plus Jakarta Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		GoogleHref: "https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap",
	},
	{
		ID:         "be-vietnam",
		CSSFamily:  "'Be Vietnam Pro', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		GoogleHref: "https://fonts.googleapis.com/css2?family=Be+Vietnam+Pro:wght@400;500;600;700;800&display=swap",
	},
	{
		ID:         "inter",
		CSSFamily:  "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		GoogleHref: "https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&display=swap",
	},
	{
		ID:         "playfair",
		CSSFamily:  "'Playfair Display', Georgia, 'Times New Roman', serif",
		GoogleHref: "https://fonts.googleapis.com/css2?family=Playfair+Display:wght@600;700;800&family=Plus+Jakarta+Sans:wght@400;500;600;700&display=swap",
	},
}

func ResolveFontOption(fontID string) FontOption {
	for _, f := range fontCatalog {
		if f.ID == fontID {
			return f
		}
	}
	return fontCatalog[0]
}

var (
	metaPixelRe   = regexp.MustCompile(`^\d{10,20}$`)
	tiktokPixelRe = regexp.MustCompile(`^[A-Z0-9]{10,30}$`)
	ga4IDRe       = regexp.MustCompile(`^(G|AW)-[A-Z0-9]{6,15}$`)
	zaloPhoneRe   = regexp.MustCompile(`^(0|84)\d{8,10}$`)
	zaloURLRe     = regexp.MustCompile(`(?i)^https://zalo\.me/([a-zA-Z0-9._-]{3,50})/?$`)
	mMeRe         = regexp.MustCompile(`(?i)^https://m\.me/([a-zA-Z0-9._-]{2,80})/?$`)
	messengerRe   = regexp.MustCompile(`(?i)^https://(?:www\.)?messenger\.com/t/([a-zA-Z0-9._-]{2,80})/?$`)
	pageSlugRe    = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,60}$`)
	httpsImgRe    = regexp.MustCompile(`(?i)^https://\S{4,480}$`)
)

func safeShort(s string, maxRunes int) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return ""
	}
	r := []rune(t)
	if len(r) > maxRunes {
		return string(r[:maxRunes])
	}
	return t
}

func normalizeZaloURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	digits := strings.NewReplacer(" ", "", ".", "", "-", "", "+", "").Replace(s)
	if zaloPhoneRe.MatchString(digits) {
		return "https://zalo.me/" + digits
	}
	if m := zaloURLRe.FindStringSubmatch(s); len(m) == 2 {
		return "https://zalo.me/" + m[1]
	}
	return ""
}

func normalizeMessengerURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if m := mMeRe.FindStringSubmatch(s); len(m) == 2 {
		return "https://m.me/" + m[1]
	}
	if m := messengerRe.FindStringSubmatch(s); len(m) == 2 {
		return "https://m.me/" + m[1]
	}
	if pageSlugRe.MatchString(s) {
		return "https://m.me/" + s
	}
	return ""
}

func NormalizeMarketingConfig(in *MarketingConfig) *MarketingConfig {
	if in == nil {
		return nil
	}
	out := &MarketingConfig{}
	if metaPixelRe.MatchString(strings.TrimSpace(in.MetaPixelID)) {
		out.MetaPixelID = strings.TrimSpace(in.MetaPixelID)
	}
	tt := strings.ToUpper(strings.TrimSpace(in.TiktokPixelID))
	if tiktokPixelRe.MatchString(tt) {
		out.TiktokPixelID = tt
	}
	ga4 := strings.ToUpper(strings.TrimSpace(in.GA4MeasurementID))
	if ga4IDRe.MatchString(ga4) {
		out.GA4MeasurementID = ga4
	}
	out.ZaloURL = normalizeZaloURL(in.ZaloURL)
	out.MessengerURL = normalizeMessengerURL(in.MessengerURL)

	if in.CountdownEnabled && strings.TrimSpace(in.CountdownEndAt) != "" {
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(in.CountdownEndAt)); err == nil {
			out.CountdownEnabled = true
			out.CountdownEndAt = t.UTC().Format(time.RFC3339Nano)
			out.CountdownLabel = safeShort(in.CountdownLabel, 80)
		}
	}
	out.OGTitle = safeShort(in.OGTitle, 120)
	out.OGDescription = safeShort(in.OGDescription, 220)
	if httpsImgRe.MatchString(strings.TrimSpace(in.OGImage)) {
		out.OGImage = strings.TrimSpace(in.OGImage)
	}
	if in.PopupEnabled {
		out.PopupEnabled = true
		delay := in.PopupDelaySec
		if delay == 0 {
			delay = 12
		}
		if delay < 3 {
			delay = 3
		}
		if delay > 60 {
			delay = 60
		}
		out.PopupDelaySec = delay
		out.PopupTitle = safeShort(in.PopupTitle, 90)
		out.PopupOffer = safeShort(in.PopupOffer, 180)
	}
	out.SocialToastEnabled = in.SocialToastEnabled
	if in.ABTestEnabled && safeShort(in.ABHeadlineB, 140) != "" {
		out.ABTestEnabled = true
		out.ABHeadlineB = safeShort(in.ABHeadlineB, 140)
		out.ABSubheadlineB = safeShort(in.ABSubheadlineB, 280)
		out.ABPrimaryCtaB = safeShort(in.ABPrimaryCtaB, 50)
	}
	return out
}

func BuildPixelSnippet(m *MarketingConfig) string {
	if m == nil {
		return ""
	}
	var parts []string
	var trackCalls []string

	if m.MetaPixelID != "" && metaPixelRe.MatchString(m.MetaPixelID) {
		idBytes, _ := json.Marshal(m.MetaPixelID)
		parts = append(parts, fmt.Sprintf(`<script>
!function(f,b,e,v,n,t,s){if(f.fbq)return;n=f.fbq=function(){n.callMethod?
n.callMethod.apply(n,arguments):n.queue.push(arguments)};if(!f._fbq)f._fbq=n;
n.push=n;n.loaded=!0;n.version='2.0';n.queue=[];t=b.createElement(e);t.async=!0;
t.src=v;s=b.getElementsByTagName(e)[0];s.parentNode.insertBefore(t,s)}(window,document,'script','https://connect.facebook.net/en_US/fbevents.js');
fbq('init', %s);
fbq('track', 'PageView');
</script>`, string(idBytes)))
		trackCalls = append(trackCalls, "if(typeof fbq==='function'){var _eid=info&&info.event_id;fbq('track','Lead',info||{},_eid?{eventID:_eid}:undefined);}")
	}

	if m.TiktokPixelID != "" && tiktokPixelRe.MatchString(m.TiktokPixelID) {
		idBytes, _ := json.Marshal(m.TiktokPixelID)
		parts = append(parts, fmt.Sprintf(`<script>
!function(w,d,t){w.TiktokAnalyticsObject=t;var ttq=w[t]=w[t]||[];ttq.methods=["page","track","identify","instances","debug","on","off","once","ready","alias","group","enableCookie","disableCookie"];ttq.setAndDefer=function(t,e){t[e]=function(){t.push([e].concat(Array.prototype.slice.call(arguments,0)))}};for(var i=0;i<ttq.methods.length;i++)ttq.setAndDefer(ttq,ttq.methods[i]);ttq.instance=function(t){for(var e=ttq._i[t]||[],n=0;n<ttq.methods.length;n++)ttq.setAndDefer(e,ttq.methods[n]);return e};ttq.load=function(e,n){var i="https://analytics.tiktok.com/i18n/pixel/events.js";ttq._i=ttq._i||{};ttq._i[e]=[];ttq._i[e]._u=i;ttq._t=ttq._t||{};ttq._t[e]=+new Date;ttq._o=ttq._o||{};ttq._o[e]=n||{};var o=document.createElement("script");o.type="text/javascript";o.async=!0;o.src=i+"?sdkid="+e+"&lib="+t;var a=document.getElementsByTagName("script")[0];a.parentNode.insertBefore(o,a)};ttq.load(%s);ttq.page();}(window,document,'ttq');
</script>`, string(idBytes)))
		trackCalls = append(trackCalls, "if(window.ttq&&typeof window.ttq.track==='function'){window.ttq.track('SubmitForm',info||{});}")
	}

	if m.GA4MeasurementID != "" && ga4IDRe.MatchString(m.GA4MeasurementID) {
		idRaw := url.QueryEscape(m.GA4MeasurementID)
		idBytes, _ := json.Marshal(m.GA4MeasurementID)
		parts = append(parts, fmt.Sprintf(`<script async src="https://www.googletagmanager.com/gtag/js?id=%s"></script>
<script>
window.dataLayer=window.dataLayer||[];
function gtag(){dataLayer.push(arguments);}
gtag('js', new Date());
gtag('config', %s);
</script>`, idRaw, string(idBytes)))
		trackCalls = append(trackCalls, "if(typeof gtag==='function'){gtag('event','generate_lead',info||{});}")
	}

	if len(parts) == 0 {
		return ""
	}
	parts = append(parts, fmt.Sprintf(`<script>
window.__p2sTrackLead = function(info){
  try {
    %s
  } catch (e) {}
};
</script>`, strings.Join(trackCalls, "\n    ")))
	return strings.Join(parts, "\n")
}
