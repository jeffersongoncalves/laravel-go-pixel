package pixel_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	pixel "github.com/jeffersongoncalves/laravel-go-pixel"
)

func TestRendersThePixelAndItsFallback(t *testing.T) {
	s := pixel.Settings{PixelID: new("123456")}
	html := string(pixel.Script(s, "n"))
	if !strings.Contains(html, `<script nonce="n">`) || !strings.Contains(html, "fbq('init', '123456');") {
		t.Fatal(html)
	}
	if fallback := string(pixel.Noscript(s)); !strings.Contains(fallback, "tr?id=123456&amp;ev=PageView") {
		t.Fatal(fallback)
	}
}

func TestRendersNothingWithoutAPixelID(t *testing.T) {
	if string(pixel.Script(pixel.Settings{}, "")) != "" || string(pixel.Noscript(pixel.Settings{})) != "" {
		t.Fatal("rendered without a pixel ID")
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := pixel.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, pixel.Settings{PixelID: new("123456")}); err != nil {
		t.Fatal(err)
	}
	html, err = pixel.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
