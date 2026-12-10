# Earthwatch

**Ephemeral Earth observation, defined as code.**

Earthwatch turns a YAML file into a watch over a patch of Earth: an area, one or
more observations, a cadence, and a TTL. Apply it from the CLI. Share a live
view. When the TTL ends, the watch disappears.

```console
$ earthwatch apply examples/vineyard.yaml
✓ watch vineyard applied
  area      -70.8,-33.6,-70.4,-33.3
  metrics   vegetation, moisture
  window    90d · every 24h · ttl 14d
  output    data/vineyard.json
```

**Status: v0.** This repository was started at Supabase Builder Day. The first
milestone is the spec, the landing page, a static viewer, and a thin YAML
runner that calls [`earth-cli`](https://github.com/oscarhugopaz/earth-cli). The
hosted Supabase runtime and the `earth watch` subcommand are next.

- Landing page: <https://oscarhugopaz.github.io/earthwatch/>
- Viewer prototype: <https://oscarhugopaz.github.io/earthwatch/viewer.html>
- Spec: [`schema/earthwatch.schema.json`](schema/earthwatch.schema.json)

## Why

Earth observation is becoming a normal developer primitive, but the tools still
assume you want a permanent dashboard, a database, and a small infrastructure
project for every interesting place.

Most observations do not need to be permanent. A vineyard needs a watch for the
growing season. A flood response needs one for two weeks. A construction site
needs one until the project ends. Earthwatch makes the watch a small, disposable
resource: define it in Git, apply it from the CLI, share the view, let it expire.

The important design decision: **a watch is a row, not a database.** One
Supabase project holds many watches with row-level security. The CLI and the
viewer talk to Supabase directly. There is no API in the middle.

## A watch

```yaml
apiVersion: earthwatch/v1
kind: Watch
metadata:
  name: vineyard
  title: Valle de Colchagua
spec:
  area:
    bbox: [-70.8, -33.6, -70.4, -33.3]
  metrics:
    - observation: vegetation
    - observation: moisture
  window: 90d
  every: 24h
  ttl: 14d
  visibility: unlisted
```

| Field | Meaning |
| --- | --- |
| `area.bbox` | `[minLon, minLat, maxLon, maxLat]` in WGS84. |
| `metrics[]` | One to three semantic observations. Each one becomes a series. |
| `window` | Rolling history used by every run. Series upserts are idempotent. |
| `every` | Cadence. Minimum is intentionally boring: hourly, not streaming. |
| `ttl` | When the watch expires. The page becomes a tombstone, then data is purged. |
| `visibility` | `unlisted` by default. Share the link; do not publish the farm. |

The full list of observations is the one implemented by `earth-cli`:
`vegetation`, `flood`, `moisture`, `temperature`, `burnt-area`, `snow`,
`urban`, `crop`, `atmosphere`, `methane`, `ozone`, `carbon-monoxide`,
`sulfur-dioxide`, `aerosol`, `soil-moisture`, `land-cover`, `water-quality`,
`water-temperature`, and `chlorophyll`.

## Quick start (v0 runner)

Requirements: Go 1.26+, `earth` in your `PATH`, and Copernicus credentials
configured for `earth-cli`.

```console
$ go build -o bin/earthwatch ./cmd/earthwatch
$ ./bin/earthwatch apply -f examples/vineyard.yaml
```

The runner executes `earth observe` once per metric and writes a combined JSON
snapshot to `data/<name>.json`. That is the same data the static viewer reads.

To preview the site locally:

```console
$ python3 -m http.server -d docs 8080
```

Then open <http://localhost:8080/> and <http://localhost:8080/viewer.html>.

## Target architecture

```text
earthwatch.yaml
      │
      ▼
earth watch / earthwatch apply
      │  Supabase Auth + REST (RLS)
      ▼
Supabase (one project)
  ├─ watches / watch_metrics / watch_runs / watch_series
  ├─ Auth: anonymous or magic link
  ├─ RLS: owner writes, unlisted reads by share token
  ├─ Cron: run due watches + expire + purge
  └─ Edge Function: execute the resolved plan
      │
      └─ Copernicus Statistical API

Viewer (one app, /w/:slug)
  └─ reads Supabase, never provisions infrastructure
```

The CLI resolves the semantic observation (collection, evalscript, bands,
resolution, interval) into a portable plan and stores it in the watch row. The
Supabase Edge Function only executes that plan: it gets a CDSE token, posts the
request, normalizes the series, and sets `next_run_at`. The catalog stays in
`earth-cli`; Supabase does not need a second implementation.

A small worker running the `earth` binary is the fallback if a plan needs a
capability the Edge Function cannot provide.

What this deliberately does **not** do:

- one Supabase project per watch;
- one Vercel project per watch;
- an API server between the CLI and Supabase;
- a GitHub Actions runner as the production runtime;
- a permanent dashboard for a two-week question.

## Roadmap

| Version | Scope |
| --- | --- |
| **v0 · now** | Spec, schema, landing page, static viewer, YAML runner. |
| **v0.1** | `earth watch` in `earth-cli`: local apply, run, get, list, delete. |
| **v0.2** | Supabase migrations + RLS + TTL purge + a live viewer + the resolved plan. |
| **v0.3** | Supabase Cron + Edge Function runtime, YAML in Git. |
| **v1.0** | Teams, more providers, threshold alerts, quotas. |

## Layout

```text
cmd/earthwatch/          v0 YAML runner
internal/spec/           watch spec parsing and validation
internal/runner/         earth observe invocation
examples/                example watches
schema/                  JSON Schema for earthwatch.yaml
docs/                    GitHub Pages landing + static viewer
data/                    generated snapshots (git-ignored, except the demo)
```

## License

Apache-2.0. See [LICENSE](LICENSE).

Earthwatch is an independent project. Not affiliated with Earthwatch Institute.
