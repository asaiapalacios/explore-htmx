# explore-htmx

Go version of the `explore-htmx-express` starter using:

- `net/http` for routing + server
- Home page HTML template in `views/index.html`, rendered by `views/index.go`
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

- `GET /` serves a "My Reading List" page with placeholder sections for a book list and add-book form
- HTMX 2.0.8 is loaded from CDN in the home page `<head>`
- Static assets are served from the site root for all non-root paths (for example, `/styles.css`)
- `views/index.html` is parsed at startup via `html/template` and executed on each `GET /` request
