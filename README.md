![Laravel Go Pixel](banners/laravel-go-pixel.png)

# Laravel Go Pixel

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-pixel?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pixel/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-pixel/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pixel/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-pixel?style=flat-square)](LICENSE.md)

[Meta (Facebook) Pixel](https://www.facebook.com/business/tools/meta-pixel) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-pixel](https://github.com/jeffersongoncalves/laravel-pixel). The settings live in the same `settings` rows (group `pixel`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-pixel
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import pixel "github.com/jeffersongoncalves/laravel-go-pixel"

err := settings.Save(ctx, pixel.Settings{PixelID: new("1234567890")})

// in your layout's <head>; "" without a pixel ID
html, err := pixel.Render(r)

s, err := settings.Get[pixel.Settings](r)
fallback := pixel.Noscript(s) // right after <body>
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `pixel.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

The `<noscript>` image can't wait for consent: leave it out when a cookie banner holds the pixel until the visitor agrees, as the PHP package does.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `pixel_id` | `nil` | Meta Pixel ID. Empty renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
