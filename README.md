# Utilities

Small, fast tools for everyday developer tasks. Free, no account needed, and most tools run entirely in your browser.

Built with [Laravel for Go](https://laravel.com/go), Inertia 3, React 19, TypeScript and Tailwind CSS.

## Tools

| Tool                  | What it does                                                                     | Runs in    |
| --------------------- | -------------------------------------------------------------------------------- | ---------- |
| URL Shortener         | One-time short links that delete themselves after the first visit or 24 hours    | Server     |
| QR Code Generator     | Turn text or a link into a QR code, download as PNG or SVG                       | Browser    |
| URL Encode / Decode   | Percent-encode text for URLs, or decode it back                                  | Browser    |
| cURL Converter        | Convert cURL commands into JavaScript `fetch` or `axios` code                    | Browser    |
| JSON Formatter        | Validate, pretty-print, sort and minify JSON                                     | Browser    |
| JSON Converter        | Convert between JSON, YAML and CSV, or generate TypeScript types                 | Browser    |
| Regex Tester          | Live match highlighting, capture groups and a replace preview                    | Browser    |
| JWT Decoder           | Inspect header, claims and expiry, and verify HMAC signatures                    | Browser    |
| Base64                | Encode and decode Base64 for text and files                                      | Browser    |
| UUID v7 / ULID        | Generate time-ordered identifiers in bulk                                        | Browser    |
| Hash Generator        | Create and verify bcrypt and Argon2id password hashes                            | Server     |
| Color Converter       | Convert HEX, RGB, HSL and OKLCH, and check WCAG contrast                         | Browser    |
| Number Base Converter | Convert between decimal, hex, binary and octal, and try bitwise operations       | Browser    |
| Timestamp Converter   | Convert Unix timestamps, ISO 8601 and local times across time zones              | Browser    |
| Case Converter        | camelCase, snake_case, kebab-case, Title Case and more, or slugify               | Browser    |

Only the URL Shortener and Hash Generator send data to the server. The app's Privacy page (`/privacy`) explains exactly what they store.

## Requirements

- Go 1.27+ and the [Laravel CLI](https://laravel.com/go/docs/installation)
- Node.js 22.18+
- PostgreSQL

## Getting started

```bash
npm install

cp .env.example .env
laravel key:generate

# Create the database set in .env (default: utilities), then:
laravel migrate

npm run dev
```

`npm run dev` starts the Go server, the scheduler and Vite together, restarting the server when Go files change. Open **http://localhost:8000**. Port 5173 is Vite's dev server and only serves assets.

In `.env`, `APP_KEY` encrypts short links and keys their code hashes, the `DB_*` variables build the database URL when `DATABASE_URL` is unset, and `HASH_DRIVER` / `ARGON_*` / `BCRYPT_ROUNDS` set the Hash Generator's defaults.

## Deployment

The app is a monolith that compiles to a single binary: routes, migrations, views, and the whole `public/` directory (including the Vite build) are embedded in it, so servers need no `public/`, `resources/` or Node.

```bash
npm run build:app          # vp build, then go build -o app .
./app migrate --force      # on the server, with its environment or .env
./app                      # serve
./app schedule:work        # prunes expired short links every five minutes
```

Rebuild the binary after every frontend build, since the assets are compiled into it.

## Scripts

| Command               | Description                                  |
| --------------------- | -------------------------------------------- |
| `npm run dev`         | Run everything for local development         |
| `npm run build`       | Build production assets into `public/build`  |
| `npm run build:app`   | Build assets, then the single `app` binary   |
| `npm run check`       | Lint, format-check and type-check frontend   |
| `npm run check:fix`   | Fix lint and formatting issues               |
| `go test ./...`       | Run the test suite                           |
| `gofmt -w .`          | Format Go code                               |

Tests never use the `DB_*` database in `.env`. They create numbered copies of `postgres://127.0.0.1/utilities` on your local server, or of `TEST_DATABASE_URL` when it's set.

## Project structure

```
routes/web.go          Routes for every page and endpoint
handlers/              Hash Generator and URL Shortener endpoints
actions/shortlinks.go  Short link creation, one-time redirects and pruning
support/hashing        bcrypt / Argon2 hashing
support/assets         Serves the public files and Vite build embedded in the binary
public/public.go       Embeds public/ into the binary
commands/schedule.go   Prunes expired short links every five minutes
resources/js/pages     One folder per tool, plus home and privacy
resources/js/lib       Tool logic, tool list (tools.ts) and interface text (i18n)
```

To add a tool, create a page in `resources/js/pages/<tool>/index.tsx`, add its name to `browserTools` in `routes/web.go`, and add it to `resources/js/lib/tools.ts` so it shows on the home page and in the header menu.

## License

[MIT](LICENSE.md) © Team7Labs

---

Built for devs, by devs @ [Team7Labs](https://team7labs.com).
