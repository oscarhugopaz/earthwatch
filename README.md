# earth watch

This repository was created for **Supabase Builder Day Santiago 2026** to satisfy the same-day repository rule.

The full Earth CLI lives here:

- **Earth CLI:** https://github.com/oscarhugopaz/earth-cli
- **earth watch docs:** https://github.com/oscarhugopaz/earth-cli/tree/main/watch
- **Supabase blueprint:** https://github.com/oscarhugopaz/earth-cli/tree/main/watch/supabase

`earth watch` is part of **earth-cli**, an open-source CLI and reference stack for ephemeral Earth observation. It runs on your own Supabase project and your own hosting; there is no central account.

## What Supabase does

Supabase is the backend for `earth watch`, not the Earth observation engine:

- **Postgres** stores watches, metrics, runs, and series in your project.
- **Auth** identifies the owner; the CLI writes with the user's JWT.
- **RLS** isolates owners and controls public/unlisted shares.
- **Cron + Edge Functions** schedule and execute the resolved plan against Copernicus.
- **Direct reads** let the viewer read your project with the anon key and RLS, or the share-token RPC.

Copernicus computes the index; Supabase stores the plan, triggers execution, and
keeps the series. No central account. No shared database.
