# Earthwatch

**Ephemeral Earth observation, defined as code.**

Earthwatch is an **open-source CLI and reference stack** that turns a YAML file
into a watch over a patch of Earth: an area, one or more observations, a cadence,
and a TTL. It runs on **your own Supabase**, with a viewer **you host yourself**.
No central account. No shared database. No vendor lock-in.

The product principle: **a YAML file or one CLI command.** The CLI does the
wiring: schema, RLS, Edge Function, Cron, and viewer deployment.

```console
$ earth watch up -f earthwatch.yaml --viewer vercel
✓ supabase ready    your-project.supabase.co
✓ watch vineyard    applied · 2 metrics
✓ viewer deployed   my-earthwatch.vercel.app
  first run queued · expires in 14d
```

**Status: v0 + Phase 2 runtime.** This repository was started at Supabase
Builder Day. Phase 0 shipped the spec, landing page, static viewer, and a thin
YAML runner. Phase 1 added the Supabase schema, RLS, quotas, TTL, share-token
RPC, and the resolved-plan contract. Phase 2 adds the `run-watches` Edge
Function: it claims due watches, executes plans against CDSE, and writes the
series. The CDSE request/response path is validated live. `earth watch init`,
`earth watch apply`, and the viewer deployer are next. See [PLAN.md](PLAN.md).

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

The important design decision: **a watch is a row, not a database.** Each user's
Supabase project holds many watches with row-level security. The CLI and the
viewer talk to that project directly. There is no API in the middle, and no
central Earthwatch database.

## Bring your own

Earthwatch is infrastructure, not a SaaS:

- **your Supabase project** — the schema, RLS, Edge Function, Cron, and data;
- **your Copernicus credentials** — the processing units are yours;
- **your hosting** — Vercel, GitHub Pages, Supabase Storage, or a static export;
- **your viewer** — a static build pointed at your Supabase URL and anon key;
- **your exit** — delete the project and everything goes with it.

The CLI is the installer and the control plane. It runs locally with your
credentials and never sends your data to a central service. `--print` and
`--dry-run` show the SQL and the commands before applying them.

## Supabase blueprint

The [`supabase/`](supabase/) folder is the backend that `earth watch init` will
apply to your project:

- [`migrations/20261210000100_init.sql`](supabase/migrations/20261210000100_init.sql):
  tables, RLS, quotas, TTL, share-token RPC, and the runner claim function.
- [`docs/plan.md`](docs/plan.md): the portable resolved-plan contract.
- [`schema/plan.schema.json`](schema/plan.schema.json): JSON Schema for a plan.
- [`examples/plan.ndvi.json`](examples/plan.ndvi.json): a real NDVI plan.
- [`functions/run-watches/`](supabase/functions/run-watches/): the hosted
  executor, its Deno tests, and the manual invoke/cron docs.

Manual apply today:

```console
$ supabase link --project-ref <project-ref>
$ supabase db push
```

The CLI will wrap this, deploy the Edge Function, set the CDSE secrets, and
create the cron schedule. There is no central database to opt into.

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

## Viewer

A watch comes with a viewer, but not a deployment. Every user gets a
**workspace**: a handle, a URL, a theme, and one of three layouts.

| Layout | URL | What it is |
| --- | --- | --- |
| Single watch | `/w/:slug` | A focused page for one observation. |
| Portfolio | `/u/:handle` | All public watches in one place. |
| Embed | `/embed/:slug` | A compact widget for the user's own site. |

```sql
workspaces (
  id uuid primary key,
  owner_id uuid references auth.users,
  handle text unique,          -- oscar
  display_name text,
  theme jsonb,                 -- accent, logo, title
  default_view text,           -- single | portfolio | embed
  custom_domain text,          -- optional
  created_at timestamptz
)
```

The CLI deploys the viewer to **your** hosting:

```console
$ earth watch viewer deploy --target vercel
$ earth watch viewer deploy --target github-pages
$ earth watch viewer deploy --target supabase-storage
```

The workspace is a row in your Supabase, not a Vercel project. Unlisted watches
use a random `share_token`; public watches are readable with the anon key and
RLS; private watches require the owner. A custom domain points to your viewer
deployment. If you prefer, export the static build and host it anywhere.

## Target CLI

```console
$ earth watch init --supabase <project-ref>
$ earth watch apply -f earthwatch.yaml
$ earth watch viewer deploy --target vercel
```

`init` applies the schema, RLS, Edge Function, and Cron to your project. `apply`
resolves the observation and creates the watch. `viewer deploy` builds the
static viewer and deploys it to your hosting. The CLI prints the SQL and the
commands with `--print`/`--dry-run` before touching anything.

## Quick start (v0 runner)

This is the local bootstrap: it proves the YAML and the viewer snapshot before
the BYO Supabase runtime lands. Requirements: Go 1.26+, `earth` in your `PATH`,
and Copernicus credentials configured for `earth-cli`.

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
Your Supabase (one project per user)
  ├─ watches / watch_metrics / watch_runs / watch_series
  ├─ Auth: anonymous or magic link
  ├─ RLS: owner writes, unlisted reads by share token
  ├─ Cron: run due watches + expire + purge
  └─ Edge Function: execute the resolved plan
      │
      └─ Copernicus Statistical API

Your viewer (static build, your hosting)
  ├─ /w/:slug · /u/:handle · /embed/:slug · /dashboard
  └─ reads your Supabase, never provisions infrastructure
```

The CLI resolves the semantic observation (collection, evalscript, bands,
resolution, interval) into a portable plan and stores it in the watch row. Your
Supabase Edge Function only executes that plan: it gets a CDSE token, posts the
request, normalizes the series, and sets `next_run_at`. The catalog stays in
`earth-cli`; Supabase does not need a second implementation.

A small worker running the `earth` binary is the fallback if a plan needs a
capability the Edge Function cannot provide.

What this deliberately does **not** do:

- a central Earthwatch database or account;
- one Supabase project per watch;
- one Vercel project per watch;
- an API server between the CLI and Supabase;
- a GitHub Actions runner as the production runtime;
- a permanent dashboard for a two-week question.

## Roadmap

| Version | Scope |
| --- | --- |
| **v0 · now** | Spec, schema, landing page, static viewer, YAML runner. |
| **v0.1** | `earth watch init`: apply schema, RLS, Edge Function, and Cron to your Supabase. |
| **v0.2** | `earth watch apply`: resolved plan, watches, share tokens, TTL, first run. |
| **v0.3** | `earth watch viewer deploy`: Vercel, GitHub Pages, or Supabase Storage. |
| **v0.4** | Workspaces + three viewer layouts + custom domains. |
| **v1.0** | More providers, threshold alerts, team workspaces, viewer themes. |

## Layout

```text
cmd/earthwatch/          v0 YAML runner
internal/spec/           watch spec parsing and validation
internal/runner/         earth observe invocation
examples/                example watches
schema/                  JSON Schema for earthwatch.yaml
docs/                    GitHub Pages landing + static viewer
supabase/                schema, RLS, and the run-watches Edge Function
  migrations/
  functions/run-watches/
data/                    generated snapshots (git-ignored, except the demo)
```

## License

Apache-2.0. See [LICENSE](LICENSE).

Earthwatch is an independent project. Not affiliated with Earthwatch Institute.
