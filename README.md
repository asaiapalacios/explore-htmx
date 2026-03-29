# explore-htmx-go

Go version of the `explore-htmx` starter using:

- `net/http` for routing + server
- Home page view template in `views/index.go`
- Static files from `public/` served at the site root (for example, `/styles.css`)
- Seed data scaffold in `data/books.go` (kept for later lessons)

## Run

```bash
go run .
```

Then visit `http://localhost:3000`.

## Dev Auto-Reload (Air)

Install Air (one time):

```bash
go install github.com/air-verse/air@latest
```

Run from this project:

```bash
air
```

If `air` is not found, run it via full path:

```bash
~/go/bin/air
```

This repo includes a minimal Air config in `.air.toml`.

## Current parity

- `GET /` returns the same starter HTML structure as Node (`createHomePageTemplate` equivalent)
- HTMX is loaded from the same CDN script in the home page `<head>`
- Static assets are served from the site root (for example, `/styles.css`)
