# Supabase blueprint

This folder is the backend that Earthwatch applies to **your** Supabase project.
There is no central database. The CLI will wrap these steps in Phase 3
(`earth watch init`); the manual path always works.

Use a dedicated Supabase project (or review collisions first): the blueprint
owns the `public` schema and uses generic table names such as `watches` and
`profiles`. Function names are prefixed with `earthwatch_` to reduce collisions.

## Apply manually

Requirements: the [Supabase CLI](https://supabase.com/docs/guides/cli) and a
Supabase project.

```console
$ supabase link --project-ref <project-ref>
$ supabase db push
```

The migration creates:

- `profiles`, `workspaces`, `watches`, `watch_metrics`, `watch_runs`,
  `watch_series`;
- RLS policies: owner writes, public reads, unlisted via share token;
- quotas: 10 active watches per workspace, 3 metrics per watch, 90-day TTL;
- `earthwatch_expire_watches()` and `earthwatch_purge_expired_watches()`;
- `earthwatch_claim_due_watches()` for the Edge Function;
- `earthwatch_get_watch_by_share_token()` for unlisted viewer links;
- a profile bootstrap trigger on `auth.users`.

## What the CLI will add

- Phase 2: the `run-watches` Edge Function and the pg_cron schedule.
- Phase 3: `earth watch init` applies this migration, deploys the function,
  sets the CDSE secrets, and creates the cron schedule.
- Phase 4: `earth watch apply` writes the workspace, watch, metrics, and
  resolved plans with the user's JWT.
- Phase 5: the viewer reads the project with the anon key and RLS, or through
  `earthwatch_get_watch_by_share_token` for unlisted links.

## Secrets

The plan contains no secrets. The Edge Function (Phase 2) will use:

- `CDSE_CLIENT_ID`
- `CDSE_CLIENT_SECRET`

Set them with:

```console
$ supabase secrets set CDSE_CLIENT_ID=... CDSE_CLIENT_SECRET=...
```

Never put the service role key in the viewer or the CLI. The service role is
only for the Edge Function and trusted server-side jobs.

## Local development

If you have Docker:

```console
$ supabase start
$ supabase db reset
```

The migration is in `migrations/20261210000100_init.sql`. The resolved-plan
contract is in [`../docs/plan.md`](../docs/plan.md).
