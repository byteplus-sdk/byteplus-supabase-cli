# Row Level Security Guide

Row Level Security (RLS) is the primary authorization boundary for tables
exposed through the Supabase Data API.

Enable RLS on every table in an exposed schema, including `public`. Even a
public table should use an explicit policy that describes the intended public
access. A table exposed without RLS may allow the `anon` or `authenticated`
role to access every row permitted by its table grants.

See [`security-guide.md`](security-guide.md) for additional database and
function hardening guidance.

## Security Model

Supabase requests normally reach PostgreSQL as one of these roles:

| Role | Typical caller | RLS behavior |
| --- | --- | --- |
| `anon` | Client with an anon key but no signed-in user session | Policies targeting `anon` apply |
| `authenticated` | Client with a valid user JWT, including an anonymous Auth user | Policies targeting `authenticated` apply |
| `service_role` | Trusted backend using the service role key | Bypasses RLS; never expose this key to public clients |

RLS complements PostgreSQL grants. A role needs the relevant table privilege
and an applicable RLS policy. A policy alone does not grant `SELECT`, `INSERT`,
`UPDATE`, or `DELETE`.

## Mandatory Rules

Follow these rules for every policy:

1. **Target roles with `TO anon` or `TO authenticated`.** Do not use
   `auth.role()` as a substitute for the policy role clause.
2. **Authentication is not ownership.** `TO authenticated` alone allows every
   signed-in user covered by the policy. Add an ownership or membership
   predicate for user-private data.
3. **Wrap stable helper calls in a subquery.** Prefer
   `(select auth.uid()) = user_id` so PostgreSQL can evaluate the helper once
   per statement instead of once per row.
4. **Define both `USING` and `WITH CHECK` for updates.** `USING` controls which
   existing rows may be targeted; `WITH CHECK` controls the resulting row.
5. **Create a matching `SELECT` policy for updates.** PostgreSQL must be able to
   see the target row before updating it.
6. **Index columns used by policy predicates.** Common examples include
   `user_id`, `organization_id`, and membership foreign keys.
7. **Never rely on client filters for authorization.** A query such as
   `.eq('user_id', user.id)` improves clarity but does not replace RLS.
8. **Do not use user-editable metadata for authorization.** Store trusted claims
   in `app_metadata`, not `user_metadata`.
9. **Test with anon and user JWTs.** Administrative SQL clients and service role
   requests bypass or differ from normal client enforcement.

## Choose an Access Pattern

Use the narrowest pattern that matches the product requirement:

| Pattern | Read access | Write access | Ownership column |
| --- | --- | --- | --- |
| Public read-only | Everyone | No client writes | Not required |
| Public read, authenticated write | Everyone | Any signed-in user | Optional, but usually recommended |
| Authenticated shared data | Signed-in users | Signed-in users | Not required |
| User-owned data | Row owner only | Row owner only | Required |
| Organization-owned data | Organization members | Members with the required role | Organization and membership relationship |

Public write access is rarely appropriate. If it is unavoidable, add abuse
controls such as rate limiting, validation, quotas, moderation, and auditing.

## Apply RLS Changes

Execute a single statement with the CLI:

```bash
byteplus-supabase-cli db query \
  "ALTER TABLE public.my_table ENABLE ROW LEVEL SECURITY;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

For a policy set, place the SQL in a version-controlled file:

```bash
byteplus-supabase-cli db query \
  --file ./rls_migration.sql \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

After applying the change, run the database advisors:

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Review every write before execution. Policy changes can immediately block
legitimate traffic or expose data if the predicate is too broad.

## Policy Naming and Idempotency

Prefix policy names with the table name:

```text
posts_public_select
posts_owner_insert
posts_owner_update
posts_owner_delete
```

`CREATE POLICY` fails when a policy with the same name already exists. For a
repeatable migration, explicitly replace it:

```sql
DROP POLICY IF EXISTS "posts_owner_select" ON public.posts;

CREATE POLICY "posts_owner_select"
ON public.posts
FOR SELECT
TO authenticated
USING ((select auth.uid()) = user_id);
```

Adding an unrelated column does not remove existing policies. Recreate a policy
only when its definition must change.

## Pattern 1: Public Read-Only

Use this for genuinely public data such as published announcements:

```sql
ALTER TABLE public.announcements ENABLE ROW LEVEL SECURITY;

REVOKE INSERT, UPDATE, DELETE
ON TABLE public.announcements
FROM anon, authenticated;

GRANT SELECT
ON TABLE public.announcements
TO anon, authenticated;

CREATE POLICY "announcements_public_select"
ON public.announcements
FOR SELECT
TO anon, authenticated
USING (published = true);
```

The `published = true` condition prevents draft rows from becoming public.

## Pattern 2: Public Read, Authenticated Write

This pattern allows everyone to read while allowing signed-in users to create
rows. The example still restricts updates and deletes to the owner:

```sql
ALTER TABLE public.posts ENABLE ROW LEVEL SECURITY;

GRANT SELECT
ON TABLE public.posts
TO anon, authenticated;

GRANT INSERT, UPDATE, DELETE
ON TABLE public.posts
TO authenticated;

CREATE POLICY "posts_public_select"
ON public.posts
FOR SELECT
TO anon, authenticated
USING (published = true OR (select auth.uid()) = user_id);

CREATE POLICY "posts_owner_insert"
ON public.posts
FOR INSERT
TO authenticated
WITH CHECK ((select auth.uid()) = user_id);

CREATE POLICY "posts_owner_update"
ON public.posts
FOR UPDATE
TO authenticated
USING ((select auth.uid()) = user_id)
WITH CHECK ((select auth.uid()) = user_id);

CREATE POLICY "posts_owner_delete"
ON public.posts
FOR DELETE
TO authenticated
USING ((select auth.uid()) = user_id);
```

This is safer than granting every authenticated user permission to modify every
post.

## Pattern 3: Authenticated Shared Data

Use this only when every signed-in user is intentionally allowed to access the
same rows:

```sql
ALTER TABLE public.member_resources ENABLE ROW LEVEL SECURITY;

GRANT SELECT, INSERT, UPDATE, DELETE
ON TABLE public.member_resources
TO authenticated;

CREATE POLICY "member_resources_authenticated_select"
ON public.member_resources
FOR SELECT
TO authenticated
USING (true);

CREATE POLICY "member_resources_authenticated_insert"
ON public.member_resources
FOR INSERT
TO authenticated
WITH CHECK (true);

CREATE POLICY "member_resources_authenticated_update"
ON public.member_resources
FOR UPDATE
TO authenticated
USING (true)
WITH CHECK (true);

CREATE POLICY "member_resources_authenticated_delete"
ON public.member_resources
FOR DELETE
TO authenticated
USING (true);
```

This checks only that the caller is signed in. It does not provide tenant,
organization, or row-owner isolation.

## Pattern 4: User-Owned Data

Define the ownership column with a foreign key to `auth.users`:

```sql
CREATE TABLE public.notes (
  id bigint GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  user_id uuid NOT NULL DEFAULT auth.uid()
    REFERENCES auth.users(id) ON DELETE CASCADE,
  title text NOT NULL,
  content text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX notes_user_id_idx
ON public.notes(user_id);
```

Enable RLS, grant table privileges, and create ownership policies:

```sql
ALTER TABLE public.notes ENABLE ROW LEVEL SECURITY;

GRANT SELECT, INSERT, UPDATE, DELETE
ON TABLE public.notes
TO authenticated;

CREATE POLICY "notes_owner_select"
ON public.notes
FOR SELECT
TO authenticated
USING ((select auth.uid()) = user_id);

CREATE POLICY "notes_owner_insert"
ON public.notes
FOR INSERT
TO authenticated
WITH CHECK ((select auth.uid()) = user_id);

CREATE POLICY "notes_owner_update"
ON public.notes
FOR UPDATE
TO authenticated
USING ((select auth.uid()) = user_id)
WITH CHECK ((select auth.uid()) = user_id);

CREATE POLICY "notes_owner_delete"
ON public.notes
FOR DELETE
TO authenticated
USING ((select auth.uid()) = user_id);
```

The default helps populate `user_id`, but the `WITH CHECK` policy remains
essential. Defaults are convenience, not authorization.

## Add Ownership to an Existing Table

Do not add a `NOT NULL DEFAULT auth.uid()` column directly to a populated table.
Migration SQL usually runs without an end-user JWT, so `auth.uid()` may be
`NULL`, and historical rows need an explicit ownership decision.

Use a staged migration:

```sql
BEGIN;

ALTER TABLE public.notes
  ADD COLUMN user_id uuid
  REFERENCES auth.users(id) ON DELETE CASCADE;

-- Backfill with a verified ownership mapping.
-- Do not assign every historical row to an arbitrary user.
UPDATE public.notes AS notes
SET user_id = ownership.user_id
FROM public.note_ownership_backfill AS ownership
WHERE ownership.note_id = notes.id;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM public.notes
    WHERE user_id IS NULL
  ) THEN
    RAISE EXCEPTION 'notes.user_id backfill is incomplete';
  END IF;
END
$$;

ALTER TABLE public.notes
  ALTER COLUMN user_id SET DEFAULT auth.uid(),
  ALTER COLUMN user_id SET NOT NULL;

CREATE INDEX notes_user_id_idx
ON public.notes(user_id);

COMMIT;
```

Replace the backfill source with the application's real ownership mapping.
Enable and test policies in the same controlled release plan.

## Organization Membership Pattern

For multi-tenant data, use an organization ID plus a membership table:

```sql
CREATE TABLE public.organization_members (
  organization_id uuid NOT NULL,
  user_id uuid NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
  role text NOT NULL CHECK (role IN ('viewer', 'editor', 'admin')),
  PRIMARY KEY (organization_id, user_id)
);

CREATE INDEX organization_members_user_id_idx
ON public.organization_members(user_id);
```

A helper function can keep policy predicates readable:

```sql
CREATE SCHEMA IF NOT EXISTS private;

CREATE OR REPLACE FUNCTION private.is_organization_member(
  target_organization_id uuid
)
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
  SELECT EXISTS (
    SELECT 1
    FROM public.organization_members AS members
    WHERE members.organization_id = target_organization_id
      AND members.user_id = (select auth.uid())
  );
$$;

REVOKE ALL
ON FUNCTION private.is_organization_member(uuid)
FROM PUBLIC, anon, service_role;

GRANT EXECUTE
ON FUNCTION private.is_organization_member(uuid)
TO authenticated;
```

Use the helper in a policy:

```sql
CREATE POLICY "projects_member_select"
ON public.projects
FOR SELECT
TO authenticated
USING (
  (select private.is_organization_member(organization_id))
);
```

Important:

- Place `SECURITY DEFINER` helpers in a non-exposed schema.
- Set an empty `search_path` and schema-qualify every object.
- Validate the caller inside the function.
- Revoke `EXECUTE` from roles that should not call it.
- Grant `EXECUTE` to `authenticated` if an authenticated policy invokes it.

Revoking execution from `authenticated` while using the helper in an
authenticated policy causes `permission denied for function`.

## RLS Performance

Policy predicates run as part of every applicable query. Keep them efficient:

- Wrap stable helper calls: `(select auth.uid())`.
- Index ownership and membership columns.
- Include normal query filters that match the policy when possible.
- Avoid per-row network calls or volatile functions.
- Avoid deeply nested policy joins.
- Use a carefully secured helper function for complex membership checks.
- Inspect query plans with representative data and roles.

Do not make universal performance claims. Measure with the application's actual
data volume, indexes, and query shapes.

## Inspect RLS Configuration

List tables and their RLS state:

```bash
byteplus-supabase-cli db query \
  "SELECT schemaname, tablename, rowsecurity FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

List policies:

```bash
byteplus-supabase-cli db query \
  "SELECT schemaname, tablename, policyname, permissive, roles, cmd, qual, with_check FROM pg_policies WHERE schemaname = 'public' ORDER BY tablename, policyname;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

List table grants:

```bash
byteplus-supabase-cli db query \
  "SELECT grantee, table_schema, table_name, privilege_type FROM information_schema.role_table_grants WHERE table_schema = 'public' ORDER BY table_name, grantee, privilege_type;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Check tables in exposed schemas that do not have RLS:

```sql
SELECT schemaname, tablename
FROM pg_tables
WHERE schemaname = 'public'
  AND rowsecurity = false
ORDER BY tablename;
```

## Test Policies

Test at least these identities:

| Identity | Expected coverage |
| --- | --- |
| No user session with anon key | Public access only |
| Authenticated owner | Allowed owner operations |
| Authenticated different user | Owner rows hidden or rejected |
| Authenticated organization member | Access allowed by membership and role |
| Authenticated non-member | Organization rows hidden or rejected |
| Trusted service role | Administrative behavior tested separately |

For each identity, test `SELECT`, `INSERT`, `UPDATE`, and `DELETE` independently.
Also test ownership transfer attempts, missing JWTs, expired JWTs, and malformed
identifiers.

Do not validate RLS only from an administrative SQL connection. Use the same
anon key and user JWT path as the application.

## Common Mistakes

### RLS is not enabled

```sql
CREATE TABLE public.posts (
  id bigint GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  title text NOT NULL
);

-- Missing:
ALTER TABLE public.posts ENABLE ROW LEVEL SECURITY;
```

### RLS is enabled but no policy exists

RLS becomes deny-by-default for affected roles. This is secure but may break
application traffic until the intended policies are added.

### Authentication is mistaken for authorization

```sql
-- Unsafe for private data: every signed-in user can update every visible row.
CREATE POLICY "notes_authenticated_update"
ON public.notes
FOR UPDATE
TO authenticated
USING (true)
WITH CHECK (true);
```

Use an ownership or membership predicate instead.

### Update omits `WITH CHECK`

```sql
-- Incomplete: the user may be able to change ownership in the new row.
CREATE POLICY "notes_owner_update"
ON public.notes
FOR UPDATE
TO authenticated
USING ((select auth.uid()) = user_id);
```

Add the same ownership condition to `WITH CHECK`.

### Client filtering is treated as security

```typescript
// Useful for query intent, but not an authorization boundary.
supabase.from('notes').select('*').eq('user_id', user.id);
```

Enforce the condition in PostgreSQL with RLS.

### Policies are tested with the service role

The service role bypasses RLS, so a successful service role request does not
prove that anon or authenticated policies work.

### Public access is broader than intended

`USING (true)` exposes every row covered by the policy. Public tables often
still need a predicate such as `published = true`, `deleted_at IS NULL`, or a
release timestamp.

## Production Checklist

- Enable RLS on every table in an exposed schema.
- Confirm table grants match the intended roles.
- Use explicit `TO anon` and `TO authenticated` clauses.
- Add ownership or membership predicates for private data.
- Define both `USING` and `WITH CHECK` for updates.
- Add a matching `SELECT` policy for rows that users may update.
- Index every frequently evaluated policy column.
- Keep service role keys out of public clients.
- Keep trusted authorization claims in `app_metadata`.
- Secure `SECURITY DEFINER` helpers and grant only required execution rights.
- Review public policies for draft, soft-delete, and release-state leakage.
- Test anon, owner, non-owner, member, and non-member paths.
- Run `db advisors` after policy changes.
- Store RLS SQL in version control and review it like application code.
