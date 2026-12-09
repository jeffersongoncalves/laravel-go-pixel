// Package pixel renders the Meta (Facebook) Pixel for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same pixel group as the PHP package.
// [Render] returns the HTML for your layout.
package pixel

import (
	"context"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the pixel settings group.
type Settings struct {
	// PixelID is the Meta Pixel ID. Empty = no script.
	PixelID *string `json:"pixel_id"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "pixel" }

// Script returns the Meta Pixel base code with a PageView, or "" without a pixel ID.
func Script(s Settings, nonce string) template.HTML {
	id := deref(s.PixelID)
	if id == "" {
		return ""
	}
	return template.HTML(`<!-- Facebook Pixel Code -->
<script` + nonceAttribute(nonce) + `>
    !function(f,b,e,v,n,t,s)
    {if(f.fbq)return;n=f.fbq=function(){n.callMethod?
        n.callMethod.apply(n,arguments):n.queue.push(arguments)};
        if(!f._fbq)f._fbq=n;n.push=n;n.loaded=!0;n.version='2.0';
        n.queue=[];t=b.createElement(e);t.async=!0;
        t.src=v;s=b.getElementsByTagName(e)[0];
        s.parentNode.insertBefore(t,s)}(window, document,'script',
        'https://connect.facebook.net/en_US/fbevents.js');
    fbq('init', '` + e(id) + `');
    fbq('track', 'PageView');
</script>
<!-- End Facebook Pixel Code -->`)
}

// Noscript returns the <noscript> image fallback, or "" without a pixel ID. Leave it out when
// a cookie banner holds the pixel until consent.
func Noscript(s Settings) template.HTML {
	id := deref(s.PixelID)
	if id == "" {
		return ""
	}
	return template.HTML(`<noscript><img height="1" width="1" style="display:none" src="https://www.facebook.com/tr?id=` + e(id) + `&amp;ev=PageView&amp;noscript=1"/></noscript>`)
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
