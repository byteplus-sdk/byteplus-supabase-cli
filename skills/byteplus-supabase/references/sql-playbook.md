# SQL Playbook

This playbook provides practical PostgreSQL queries for BytePlus Supabase.

Run a short statement inline:

```bash
byteplus-supabase-cli db query \
  "SELECT now();" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Use a file for multi-statement SQL, functions, transactions, or reviewed schema
changes:

```bash
byteplus-supabase-cli db query \
  --file ./operation.sql \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

## Safe Execution Rules

Before running SQL:

1. Confirm the project, workspace, branch, and database.
2. Classify the statement as read-only, reversible, or destructive.
3. Review SQL files before passing them to `--file`.
4. Estimate affected rows for writes.
5. Use a transaction when the operation supports it.
6. Set bounded lock and statement timeouts for risky operations.
7. Prepare rollback or restore steps.
8. Verify the result immediately.

`db query` can execute destructive SQL without an automatic dry run. Treat
`DROP`, `TRUNCATE`, unbounded `DELETE` or `UPDATE`, and irreversible `ALTER`
statements as high-risk operations that require explicit review and approval.

## Output Formats

Use the global output format for structured results:

```bash
byteplus-supabase-cli db query \
  "SELECT id, title FROM public.posts ORDER BY id LIMIT 10;" \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Use query-specific table or CSV rendering when needed:

```bash
byteplus-supabase-cli db query \
  "SELECT id, title FROM public.posts ORDER BY id LIMIT 10;" \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --result-format table
```

```bash
byteplus-supabase-cli db query \
  "SELECT id, title FROM public.posts ORDER BY id;" \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --result-format csv
```

## Inspect the Database

### List schemas

```sql
SELECT schema_name
FROM information_schema.schemata
WHERE schema_name NOT LIKE 'pg_%'
  AND schema_name <> 'information_schema'
ORDER BY schema_name;
```

### List tables

```sql
SELECT table_schema, table_name
FROM information_schema.tables
WHERE table_schema NOT IN ('pg_catalog', 'information_schema')
  AND table_type = 'BASE TABLE'
ORDER BY table_schema, table_name;
```

### Inspect columns

```sql
SELECT
  ordinal_position,
  column_name,
  data_type,
  is_nullable,
  column_default
FROM information_schema.columns
WHERE table_schema = 'public'
  AND table_name = 'posts'
ORDER BY ordinal_position;
```

### Inspect indexes

```sql
SELECT indexname, indexdef
FROM pg_indexes
WHERE schemaname = 'public'
  AND tablename = 'posts'
ORDER BY indexname;
```

### Inspect constraints

```sql
SELECT
  constraint_name,
  constraint_type
FROM information_schema.table_constraints
WHERE table_schema = 'public'
  AND table_name = 'posts'
ORDER BY constraint_name;
```

### Estimate table size

```sql
SELECT
  relname AS table_name,
  pg_size_pretty(pg_total_relation_size(relid)) AS total_size,
  n_live_tup AS estimated_rows
FROM pg_stat_user_tables
ORDER BY pg_total_relation_size(relid) DESC;
```

## Read Queries

### Basic pagination

```sql
SELECT id, title, published, created_at
FROM public.posts
ORDER BY created_at DESC, id DESC
LIMIT 20
OFFSET 40;
```

For large datasets, prefer keyset pagination:

```sql
SELECT id, title, published, created_at
FROM public.posts
WHERE (created_at, id) < (
  '2026-01-15T10:30:00Z'::timestamptz,
  12345::bigint
)
ORDER BY created_at DESC, id DESC
LIMIT 20;
```

Keyset pagination avoids scanning and discarding a growing number of rows.

### Filter and search

```sql
SELECT id, title, created_at
FROM public.posts
WHERE published = true
  AND created_at >= '2026-01-01T00:00:00Z'::timestamptz
  AND title ILIKE '%postgres%'
ORDER BY created_at DESC
LIMIT 50;
```

### Join related data

```sql
SELECT
  posts.id,
  posts.title,
  profiles.display_name AS author_name,
  categories.name AS category_name
FROM public.posts AS posts
JOIN public.profiles AS profiles
  ON profiles.id = posts.author_id
LEFT JOIN public.categories AS categories
  ON categories.id = posts.category_id
WHERE posts.published = true
ORDER BY posts.created_at DESC
LIMIT 20;
```

### Aggregate

```sql
SELECT
  category_id,
  count(*) AS post_count,
  max(created_at) AS latest_post
FROM public.posts
WHERE published = true
GROUP BY category_id
ORDER BY post_count DESC;
```

### Window functions

```sql
SELECT
  id,
  category_id,
  title,
  created_at,
  row_number() OVER (
    PARTITION BY category_id
    ORDER BY created_at DESC
  ) AS category_rank
FROM public.posts;
```

## Insert Data

Insert one row and return it:

```sql
INSERT INTO public.posts (
  user_id,
  title,
  content
)
VALUES (
  '00000000-0000-0000-0000-000000000001'::uuid,
  'Hello World',
  'First post'
)
RETURNING id, user_id, title, created_at;
```

Insert multiple rows:

```sql
INSERT INTO public.settings (key, value)
VALUES
  ('theme', 'dark'),
  ('language', 'en'),
  ('timezone', 'Asia/Singapore')
RETURNING key, value;
```

Do not build SQL by concatenating untrusted application input. Application code
should use SDK filters, prepared statements, or typed RPC parameters.

## Update Data

Preview the target set:

```sql
SELECT id, status, updated_at
FROM public.posts
WHERE status = 'draft'
  AND created_at < now() - interval '30 days'
ORDER BY id
LIMIT 100;
```

Update and return affected rows:

```sql
UPDATE public.posts
SET
  status = 'archived',
  updated_at = now()
WHERE status = 'draft'
  AND created_at < now() - interval '30 days'
RETURNING id, status, updated_at;
```

For a bounded batch:

```sql
UPDATE public.posts
SET
  status = 'archived',
  updated_at = now()
WHERE id IN (
  SELECT id
  FROM public.posts
  WHERE status = 'draft'
    AND created_at < now() - interval '30 days'
  ORDER BY id
  LIMIT 1000
)
RETURNING id;
```

Repeat bounded batches through an approved job rather than holding one large
transaction.

## Delete Data

Count the target rows first:

```sql
SELECT count(*)
FROM public.events
WHERE created_at < now() - interval '180 days';
```

Inspect a sample:

```sql
SELECT id, created_at
FROM public.events
WHERE created_at < now() - interval '180 days'
ORDER BY created_at
LIMIT 100;
```

Delete a bounded batch:

```sql
DELETE FROM public.events
WHERE id IN (
  SELECT id
  FROM public.events
  WHERE created_at < now() - interval '180 days'
  ORDER BY id
  LIMIT 1000
)
RETURNING id;
```

Never run an unbounded production delete without verifying the predicate,
backup, retention requirement, and rollback strategy.

## Upsert

Upsert one setting:

```sql
INSERT INTO public.settings (user_id, key, value)
VALUES (
  '00000000-0000-0000-0000-000000000001'::uuid,
  'theme',
  'dark'
)
ON CONFLICT (user_id, key)
DO UPDATE SET
  value = EXCLUDED.value,
  updated_at = now()
RETURNING user_id, key, value, updated_at;
```

The conflict target must have a matching unique constraint or unique index.

Skip unnecessary updates:

```sql
INSERT INTO public.settings (user_id, key, value)
VALUES (
  '00000000-0000-0000-0000-000000000001'::uuid,
  'theme',
  'dark'
)
ON CONFLICT (user_id, key)
DO UPDATE SET
  value = EXCLUDED.value,
  updated_at = now()
WHERE public.settings.value IS DISTINCT FROM EXCLUDED.value;
```

## Transactions

Use a transaction for related statements that must succeed together:

```sql
BEGIN;

SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '2min';

UPDATE public.accounts
SET balance = balance - 100
WHERE id = 1
  AND balance >= 100;

-- Application logic should verify that one source row was updated.

UPDATE public.accounts
SET balance = balance + 100
WHERE id = 2;

COMMIT;
```

Use `ROLLBACK` instead of `COMMIT` while validating a manually executed change.
Not all commands, such as `CREATE INDEX CONCURRENTLY`, are allowed inside an
explicit transaction.

## Common Table Expressions

Update rows and summarize the result:

```sql
WITH updated AS (
  UPDATE public.posts
  SET
    published = true,
    updated_at = now()
  WHERE status = 'approved'
    AND published = false
  RETURNING id
)
SELECT count(*) AS published_count
FROM updated;
```

Delete parent-selected rows:

```sql
WITH expired_sessions AS (
  SELECT id
  FROM public.sessions
  WHERE expires_at < now()
  ORDER BY id
  LIMIT 1000
)
DELETE FROM public.sessions AS sessions
USING expired_sessions
WHERE sessions.id = expired_sessions.id
RETURNING sessions.id;
```

## JSONB

Filter JSON fields:

```sql
SELECT id, metadata
FROM public.projects
WHERE metadata @> '{"tier":"enterprise"}'::jsonb;
```

Update one key:

```sql
UPDATE public.projects
SET metadata = jsonb_set(
  metadata,
  '{tier}',
  to_jsonb('enterprise'::text),
  true
)
WHERE id = '00000000-0000-0000-0000-000000000001'::uuid
RETURNING id, metadata;
```

Remove one key:

```sql
UPDATE public.projects
SET metadata = metadata - 'deprecated_field'
WHERE metadata ? 'deprecated_field'
RETURNING id;
```

Use normal columns for fields that require frequent filtering, constraints,
foreign keys, or independent updates.

## Schema Changes

A minimal new table:

```sql
CREATE TABLE public.todos (
  id bigint GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  user_id uuid NOT NULL DEFAULT auth.uid()
    REFERENCES auth.users(id) ON DELETE CASCADE,
  title text NOT NULL,
  done boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX todos_user_id_idx
ON public.todos(user_id);

ALTER TABLE public.todos ENABLE ROW LEVEL SECURITY;
```

Do not expose the table until grants and RLS policies are reviewed. See
[`schema-guide.md`](schema-guide.md) and [`rls-guide.md`](rls-guide.md).

## RLS Inspection

List RLS state:

```sql
SELECT
  schemaname,
  tablename,
  rowsecurity
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY tablename;
```

List policies:

```sql
SELECT
  schemaname,
  tablename,
  policyname,
  permissive,
  roles,
  cmd,
  qual,
  with_check
FROM pg_policies
WHERE schemaname = 'public'
ORDER BY tablename, policyname;
```

Find exposed tables without RLS:

```sql
SELECT schemaname, tablename
FROM pg_tables
WHERE schemaname = 'public'
  AND rowsecurity = false
ORDER BY tablename;
```

Do not use a blanket public-write policy as a quick default. Choose an explicit
public, authenticated, owner, or membership policy based on the data model.

## Database Functions and RPC

Create a caller-scoped search function:

```sql
CREATE OR REPLACE FUNCTION public.search_posts(keyword text)
RETURNS SETOF public.posts
LANGUAGE sql
STABLE
SECURITY INVOKER
SET search_path = ''
AS $$
  SELECT posts.*
  FROM public.posts AS posts
  WHERE posts.user_id = (select auth.uid())
    AND (
      posts.title ILIKE '%' || keyword || '%'
      OR posts.content ILIKE '%' || keyword || '%'
    )
  ORDER BY posts.created_at DESC;
$$;
```

Review function execution grants:

```sql
REVOKE ALL
ON FUNCTION public.search_posts(text)
FROM PUBLIC, anon;

GRANT EXECUTE
ON FUNCTION public.search_posts(text)
TO authenticated;
```

Prefer `SECURITY INVOKER`. A `SECURITY DEFINER` function needs a separate threat
review, fixed search path, explicit caller checks, restricted grants, and audit
logging.

## pgvector

Enable the extension:

```sql
CREATE EXTENSION IF NOT EXISTS vector;
```

Create a table:

```sql
CREATE TABLE public.documents (
  id bigint GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  user_id uuid NOT NULL DEFAULT auth.uid()
    REFERENCES auth.users(id) ON DELETE CASCADE,
  content text NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  embedding vector(1536),
  created_at timestamptz NOT NULL DEFAULT now()
);
```

Create an HNSW index:

```sql
CREATE INDEX documents_embedding_hnsw_idx
ON public.documents
USING hnsw (embedding vector_cosine_ops);
```

Search by cosine distance:

```sql
SELECT
  id,
  content,
  1 - (embedding <=> '<query-vector>'::vector) AS similarity
FROM public.documents
WHERE user_id = (select auth.uid())
ORDER BY embedding <=> '<query-vector>'::vector
LIMIT 10;
```

The query vector must have the same dimensions as the column. Choose index
parameters and distance operators based on the embedding model and measured
recall requirements.

## Query Plans

Inspect a read query without executing writes:

```sql
EXPLAIN (FORMAT JSON)
SELECT id, title
FROM public.posts
WHERE user_id = '00000000-0000-0000-0000-000000000001'::uuid
ORDER BY created_at DESC
LIMIT 20;
```

Measure execution:

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title
FROM public.posts
WHERE user_id = '00000000-0000-0000-0000-000000000001'::uuid
ORDER BY created_at DESC
LIMIT 20;
```

`EXPLAIN ANALYZE` executes the statement. Never use it on a mutating statement
unless executing that mutation is explicitly intended and safely contained.

## Operational Diagnostics

Find active long-running queries:

```sql
SELECT
  pid,
  usename,
  state,
  now() - query_start AS duration,
  wait_event_type,
  wait_event,
  left(query, 200) AS query
FROM pg_stat_activity
WHERE state <> 'idle'
  AND pid <> pg_backend_pid()
ORDER BY query_start;
```

Find blocked sessions:

```sql
SELECT
  blocked.pid AS blocked_pid,
  blocking.pid AS blocking_pid,
  blocked.query AS blocked_query,
  blocking.query AS blocking_query
FROM pg_stat_activity AS blocked
JOIN pg_stat_activity AS blocking
  ON blocking.pid = ANY (pg_blocking_pids(blocked.pid))
ORDER BY blocked.pid;
```

Do not terminate sessions without understanding the workload and obtaining
approval.

## Run Advisors

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Fail CI on error-level findings:

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --fail-on error \
  -o json
```

## Execution Checklist

- Confirm project, workspace, branch, and database.
- Review SQL and identify destructive statements.
- Verify predicates with a `SELECT` before writes.
- Estimate affected row counts.
- Use bounded batches for large changes.
- Set lock and statement timeouts when appropriate.
- Preserve RLS and ownership rules.
- Avoid string-built SQL from untrusted input.
- Use transactions where supported.
- Prepare rollback or restore steps.
- Inspect returned rows, inner errors, and row counts.
- Verify schema and data after execution.
- Run advisors for schema or security changes.
