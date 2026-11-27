# Exposed for updates by .github/dependabot.yml
FROM supabase/postgres:17.12.0.002 AS pg
# Append to ServiceImages when adding new dependencies below
FROM library/kong:2.8.1 AS kong
FROM axllent/mailpit:v1.22.3 AS mailpit
FROM postgrest/postgrest:v14.10 AS postgrest
FROM supabase/postgres-meta:v0.100.1 AS pgmeta
FROM supabase/studio:2026.11.23-sha-4a73166 AS studio
FROM darthsim/imgproxy:v3.8.0 AS imgproxy
FROM supabase/edge-runtime:v1.79.5 AS edgeruntime
FROM timberio/vector:0.53.0-alpine AS vector
FROM supabase/supavisor:2.10.1 AS supavisor
FROM supabase/gotrue:v2.198.0 AS gotrue
FROM supabase/realtime:v2.177.1 AS realtime
FROM supabase/storage-api:v1.98.7 AS storage
FROM supabase/logflare:1.54.8 AS logflare
# Append to JobImages when adding new dependencies below
FROM supabase/pgadmin-schema-diff:cli-0.0.5 AS differ
FROM supabase/migra:3.0.1663481299 AS migra
FROM supabase/pg_prove:3.36 AS pgprove
