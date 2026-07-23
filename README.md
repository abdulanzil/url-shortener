# URL Shortener

A minimal URL shortener written in Go, using only the standard library — no
frameworks, no third-party dependencies. You give it a long URL, it gives you
back a short code; visiting that code redirects to the original link and
counts the visit.

## What it does

The service exposes four endpoints. Each one maps to a plain everyday action:

- **Shorten a link.** You submit a long URL and get back a short, random
  7-character code (e.g. `aZ3kP9x`) that stands in for it.
- **Visit a short link.** Going to that code in a browser sends you on to the
  original URL, and quietly records that a click happened.
- **Check a link's stats.** Look up a code to see the original URL and how
  many times it's been visited.
- **Health check.** A simple "are you alive?" endpoint that load balancers
  and orchestrators (like Kubernetes) poll to know whether the server is
  healthy enough to receive traffic.

## Running it

Start the server directly with Go, or build and run it as a Docker
container if you'd rather not have Go installed locally — the Dockerfile
packages everything needed. Once it's running (default `localhost:8080`),
you can exercise the four actions above with any HTTP client; `curl` is just
the quickest way to try it from a terminal.

```bash
go run ./cmd/server
```

```bash
docker build -t url-shortener .
docker run -p 8080:8080 url-shortener
```

Trying the endpoints — each command below matches one of the actions
described earlier:

```bash
# Shorten a URL
curl -X POST localhost:8080/api/shorten -d '{"url":"https://example.com"}'

# Follow a short link (-L makes curl follow the redirect, like a browser does automatically)
curl -iL localhost:8080/<code>

# Look up how many times a link has been visited
curl localhost:8080/api/stats/<code>
```

To run the automated tests:

```bash
go test ./...
```

## Design choices

- **Random codes, not sequential IDs** — stops anyone from scraping every
  link by counting `1, 2, 3...`.
- **Collision retries** — a code clash is rare, but handled instead of
  ignored.
- **302 redirect** — keeps click counts accurate (a 301 gets cached and
  stops hitting the server).
- **Storage behind an interface** — swapping in Redis/Postgres later won't
  touch the handlers.
- **URL scheme allow-list** — only `http`/`https` accepted, blocks malicious
  input.
- **Graceful shutdown** — finishes in-flight requests before exiting.

## Scaling ideas

- Swap the in-memory store for Redis/Postgres.
- Batch click-count writes instead of one per redirect.
- Add a cache in front of the store (reads >> writes).
