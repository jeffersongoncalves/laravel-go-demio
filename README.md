![Laravel Go Demio](banners/laravel-go-demio.png)

# Laravel Go Demio

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-demio?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-demio/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-demio/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-demio/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-demio?style=flat-square)](LICENSE.md)

Demio API v1 client for [Laravel for Go](https://go.laravel.com): webinar events and dates, registrations and participants.

Go port of [jeffersongoncalves/laravel-demio](https://github.com/jeffersongoncalves/laravel-demio). A 401 is `demio.ErrAuthentication`; any other refused call is a `*demio.APIError` (the body's `message` or `error`, the status and the whole body) instead of a `null`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-demio
```

```go
import "github.com/jeffersongoncalves/laravel-go-demio"

laravel.Options{
	Packages: []laravel.Package{demio.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `DEMIO_API_KEY` | | Sent as `Api-Key` |
| `DEMIO_API_SECRET` | | Sent as `Api-Secret` |
| `DEMIO_BASE_URL` | `https://my.demio.com/api/v1` | API base URL |
| `DEMIO_TIMEOUT` | `8` | Request timeout in seconds |

## Usage

`Events` and `Participants` return a slice whether Demio answers with an array or an object keyed `"0"`, `"1"`...

```go
d := demio.From(r)

d.Ping(r)
events, err := d.Events(r, "upcoming") // "" for all
event, err := d.Event(r, "42")
d.EventDate(r, "42", "7")

reg, err := d.RegisterFor(r, demio.Registration{EventID: "42", Name: "Ann", Email: "ann@acme.com"})
link := reg["join_link"]

people, err := d.Participants(r, "7")
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
