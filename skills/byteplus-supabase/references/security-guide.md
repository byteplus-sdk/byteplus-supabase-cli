# Security Guide

Use this checklist before shipping features that involve Auth, RLS, API keys,
database functions, views, Storage, Edge Functions, webhooks, or user data.

Supabase security failures are often silent: a query succeeds, but it exposes
more rows or privileges than intended.

Apply reviewed SQL through a version-controlled file:

```bash
byteplus-supabase-cli db query \
  --file ./security_change.sql \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Run advisors after database security changes:

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

## Security Boundaries

Keep these identities and credentials separate:

| Identity or credential | Intended use | Key risk |
| --- | --- | --- |
| Anon key | Public client initialization | Does not identify a user; access depends on `anon` grants and policies |
| User access token | Requests made as a signed-in user | Must be validated and constrained by RLS |
| Service role key | Trusted server-side administration | Bypasses RLS |
| Database connection string | Trusted SQL and migration access | May provide broad database privileges |
| BytePlus Console credentials | Control-plane workspace management | Do not expose to application clients |
| Sandbox envd access token | Secure Sandbox internal operations | Short-lived secret; not an SDK user identity |

Never use one credential as a substitute for another security boundary.

## Authentication and Sessions

### Validate identity on trusted servers

When a server receives a user JWT, validate it with `auth.getUser()` before
trusting the identity:

```typescript
const {
  data: { user },
  error,
} = await supabase.auth.getUser(accessToken);

if (error || !user) {
  return new Response('Unauthorized', { status: 401 });
}
```

Do not use a locally read `getSession()` result as the sole authorization check
on a trusted server.

### Do not authorize from `user_metadata`

Users can modify `user_metadata`. Do not store trusted roles, tenant IDs, or
entitlements there.

Unsafe:

```sql
CREATE POLICY "reports_admin_select"
ON public.reports
FOR SELECT
TO authenticated
USING (
  auth.jwt() -> 'user_metadata' ->> 'role' = 'admin'
);
```

Use trusted application metadata:

```sql
CREATE POLICY "reports_admin_select"
ON public.reports
FOR SELECT
TO authenticated
USING (
  auth.jwt() -> 'app_metadata' ->> 'role' = 'admin'
);
```

Claims in a JWT are snapshots. Changes to `app_metadata` are not visible until
the user receives a refreshed token. For immediately revocable authorization,
check server-side state for sensitive operations.

### Understand anonymous Auth users

An anonymously signed-in Auth user normally uses the PostgreSQL
`authenticated` role. `TO authenticated` does not distinguish an anonymous Auth
user from a user who completed another sign-in method.

If a feature requires a non-anonymous identity, check a trusted claim or current
user state explicitly. Do not infer it only from the PostgreSQL role.

### Plan token revocation

Deleting a user does not necessarily invalidate every access token already
issued to that user.

For sensitive systems:

- Keep access-token lifetimes appropriately short.
- Revoke or terminate sessions when access is removed.
- Validate current user or session state for high-impact operations.
- Recheck tenant membership and critical entitlements server-side.
- Design authorization changes with token-refresh latency in mind.

## API Keys and Secrets

### Browser-visible configuration

Browser applications may receive:

- Supabase URL
- Anon or publishable key

They must not receive:

- Service role key
- Database password or connection string
- BytePlus Console credentials
- OAuth client secret
- Webhook signing secret
- Sandbox envd access token
- Private Storage signed URL intended for another user

Any variable with a browser prefix such as `VITE_` or `NEXT_PUBLIC_` becomes
public.

### Service role key

The service role key bypasses RLS. Use it only in a trusted backend with:

- Strong caller authentication
- Explicit authorization
- Fixed resource and field allowlists
- Input validation
- Audit logging
- Stable public error responses

Do not use a service role client as the default client for user-facing CRUD or
RPC endpoints.

### CLI output

`workspaces api-keys` masks key values in current CLI output:

```bash
byteplus-supabase-cli workspaces api-keys \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Do not copy credentials into issues, chat messages, command history, build
logs, screenshots, or source control.

### Function secrets

Set secrets through the supported secret-management path rather than embedding
them in source:

```bash
byteplus-supabase-cli secrets set \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --env-file ./function-secrets.env
```

Keep the local environment file outside version control. Secret-listing APIs may
return names or digests rather than recoverable plaintext; keep an authoritative
copy in the approved secrets manager.

## Row Level Security

Enable RLS on every table exposed through the Data API:

```sql
ALTER TABLE public.notes ENABLE ROW LEVEL SECURITY;
```

### Authentication is not authorization

This policy allows every authenticated user to read every row:

```sql
CREATE POLICY "notes_authenticated_select"
ON public.notes
FOR SELECT
TO authenticated
USING (true);
```

For user-owned data, add an ownership predicate:

```sql
CREATE POLICY "notes_owner_select"
ON public.notes
FOR SELECT
TO authenticated
USING ((select auth.uid()) = user_id);
```

### Update policies need two predicates

```sql
CREATE POLICY "notes_owner_update"
ON public.notes
FOR UPDATE
TO authenticated
USING ((select auth.uid()) = user_id)
WITH CHECK ((select auth.uid()) = user_id);
```

- `USING` controls which existing rows may be updated.
- `WITH CHECK` controls which resulting rows may be stored.

A matching `SELECT` policy is also required for users to locate rows they may
update.

### Grants and policies are both required

RLS policies do not grant table privileges. Confirm both:

```sql
GRANT SELECT, INSERT, UPDATE, DELETE
ON TABLE public.notes
TO authenticated;
```

Grant only the operations the role needs.

### Test multiple identities

Test each operation with:

- No user session and an anon key
- Authenticated owner
- Authenticated different user
- Anonymous Auth user, when enabled
- Organization member and non-member
- Service role in a separate administrative test

The service role bypasses RLS and cannot be used to prove user policies work.

See [`rls-guide.md`](rls-guide.md) for complete policy patterns.

## Views

Views can expose rows differently from direct table queries.

On supported PostgreSQL versions, use a security-invoker view when the caller's
permissions and RLS should apply:

```sql
CREATE VIEW public.my_orders
WITH (security_invoker = true)
AS
SELECT *
FROM public.orders;
```

For every exposed view:

- Verify PostgreSQL version behavior.
- Review owner and grants.
- Confirm whether underlying RLS applies.
- Avoid exposing privileged columns.
- Test as `anon` and `authenticated`.

If a view cannot safely honor caller permissions, place it in a non-exposed
schema or revoke access from public roles.

## Database Functions

### Prefer security invoker

Use `SECURITY INVOKER` unless elevated execution is explicitly required.

Do not add `SECURITY DEFINER` merely to make a permission error disappear. It
changes the authorization boundary and may bypass RLS.

### Harden security-definer functions

If a security-definer function is necessary:

- Put it in a non-exposed schema.
- Set an empty `search_path`.
- Schema-qualify every referenced object.
- Validate the caller with `auth.uid()` or another trusted identity.
- Accept fixed typed inputs.
- Avoid dynamic SQL when possible.
- Revoke default execution from `PUBLIC`.
- Grant execution only to required roles.
- Audit privileged actions.

Example:

```sql
CREATE SCHEMA IF NOT EXISTS private;

CREATE OR REPLACE FUNCTION private.is_team_member(
  target_team_id bigint
)
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
  SELECT EXISTS (
    SELECT 1
    FROM public.team_members AS members
    WHERE members.team_id = target_team_id
      AND members.user_id = (select auth.uid())
  );
$$;

REVOKE ALL
ON FUNCTION private.is_team_member(bigint)
FROM PUBLIC, anon, service_role;

GRANT EXECUTE
ON FUNCTION private.is_team_member(bigint)
TO authenticated;
```

If an RLS policy for `authenticated` invokes the helper, that role must retain
`EXECUTE`, or policy evaluation fails with `permission denied for function`.

## Storage Security

Storage authorization is enforced through policies on `storage.objects`.

### Use user-scoped paths

A common object path is:

```text
<user-id>/<file-id>
```

Example insert policy:

```sql
CREATE POLICY "users_upload_own_objects"
ON storage.objects
FOR INSERT
TO authenticated
WITH CHECK (
  bucket_id = 'documents'
  AND (storage.foldername(name))[1] = (select auth.uid())::text
);
```

Example read policy:

```sql
CREATE POLICY "users_read_own_objects"
ON storage.objects
FOR SELECT
TO authenticated
USING (
  bucket_id = 'documents'
  AND (storage.foldername(name))[1] = (select auth.uid())::text
);
```

Qualify ambiguous columns in subqueries, especially `storage.objects.name`.

### Upsert permissions

An upsert may require `INSERT`, `SELECT`, and `UPDATE` policies. An insert-only
policy can allow the first upload but reject replacement.

Test upload, overwrite, download, list, move, and delete separately.

### Public buckets

Use a public bucket only when every object in the intended path may be read
without authorization. Public read access does not make uploads safe.

### Signed URLs

Signed URLs are temporary credentials:

- Use short expiration times.
- Do not log or persist them unnecessarily.
- Do not issue a signed URL before authorizing the requesting user.
- Avoid sharing one user's URL with another user.

## Edge Functions and Webhooks

Keep JWT verification enabled for user-facing CRUD, deletion, and RPC endpoints.

Inside a protected function:

1. Require a Bearer token.
2. Create an anon-key client with the forwarded Authorization header.
3. Validate the user with `auth.getUser()`.
4. Execute through the user-scoped client so RLS applies.

Use `--no-verify-jwt` only for intentionally public endpoints such as provider
webhooks or non-sensitive health checks.

A public webhook must:

- Read the raw body.
- Verify the provider's cryptographic signature.
- Use constant-time signature comparison.
- Enforce a timestamp window.
- Persist and reject duplicate event IDs.
- Validate event type and payload.
- Process events idempotently.
- Restrict privileged actions to fixed resources and fields.

See [`edge-function-dev-guide.md`](edge-function-dev-guide.md) for implementation
patterns.

## CORS

CORS is a browser policy, not authentication.

- Allow only trusted origins for credentialed or sensitive endpoints.
- Do not combine wildcard origins with credentialed browser requests.
- Return `Vary: Origin` when dynamically selecting an allowed origin.
- Limit methods and request headers.
- Keep server-side authentication and authorization checks regardless of CORS.

An attacker can call an API outside a browser, so CORS never replaces RLS or
token validation.

## Network Access

Network ACLs reduce reachability but do not replace application authorization.

Inspect the current allowlist before changing it:

```bash
byteplus-supabase-cli workspaces network-acl get \
  <workspace-id> \
  --project-id <project-id> \
  -o json
```

Avoid broad entries such as `0.0.0.0/0` unless the exposure is intentional and
protected by independent authentication.

Before modifying an allowlist:

- Confirm the target workspace.
- Preserve required application, CI, and operator networks.
- Prepare a recovery path.
- Avoid deleting the full allowlist during an active session.
- Verify access from both allowed and denied networks.

## Database and Workspace Protection

### Destructive SQL

Before `DROP`, `TRUNCATE`, mass `DELETE`, or an irreversible type change:

- Verify project, workspace, branch, and database.
- Estimate affected rows and dependent objects.
- Take or verify a recoverable backup.
- Prepare rollback or restore steps.
- Use a transaction when the operation supports it.
- Apply bounded lock and statement timeouts.
- Obtain explicit approval.

### Workspace deletion protection

Use deletion protection for important environments and verify its state before
destructive lifecycle operations.

Workspace-wide stop or delete operations affect all services and branches in
that workspace. Do not treat them as a narrow application action.

## Logging and Observability

Do not log:

- Authorization headers or complete JWTs
- Access keys, secret keys, or session tokens
- Service role or anon key values
- Database passwords or connection strings
- Webhook signing secrets
- Signed URLs
- Sandbox access tokens
- Password-reset or one-time links
- Sensitive request or response bodies

Prefer:

- Request and trace IDs
- Resource IDs
- Safe identity claims
- Error categories and status codes
- Token length or fingerprint when explicitly needed for diagnostics

Raw credential output should require a deliberate local-only opt-in and must use
restricted file permissions.

## Dependency and Supply Chain Security

- Pin SDK and runtime dependency versions.
- Commit lockfiles.
- Review remote Deno imports and import maps.
- Avoid mutable dependency URLs.
- Verify package registry and package identity.
- Run vulnerability and secret scans.
- Keep build tools and base images updated.
- Review transitive dependency changes.
- Exclude `.env`, credentials, and local caches from deployment archives.

For packages such as `@supabase/supabase-js`, `@supabase/ssr`, and `supabase-py`,
do not rely on an unbounded floating version in production.

## Security Verification

After a security-sensitive change:

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --fail-on error \
  -o json
```

Also test:

- Anonymous client
- Authenticated owner
- Authenticated non-owner
- Anonymous Auth user, if enabled
- Expired and malformed JWTs
- Revoked or disabled user
- Service role through a trusted backend only
- Storage overwrite and delete
- Webhook replay and invalid signatures
- Disallowed network source
- Cross-project, cross-workspace, and cross-branch identifiers

## Incident Response

If a secret may have leaked:

1. Stop further exposure.
2. Identify the exact credential and affected scope.
3. Rotate or revoke it.
4. Remove it from runtime configuration and deployment artifacts.
5. Search logs, repositories, CI output, and chat history.
6. Review access logs and suspicious actions.
7. Restore service with a new credential.
8. Document impact and prevention actions.

Deleting a secret from the latest Git commit does not remove it from history.
Use the approved repository-history remediation process when required.

## Production Checklist

- Browser code contains only public Supabase configuration.
- User JWTs are validated on trusted servers.
- Authorization uses trusted claims and current server-side state where needed.
- RLS is enabled and tested for all exposed tables.
- Views and functions preserve the intended caller permissions.
- Service role access is isolated and audited.
- Storage paths and policies enforce ownership.
- Signed URLs are short-lived and authorized.
- Public webhooks verify signatures and reject replays.
- CORS allows only intended browser origins.
- Network ACLs are narrow and recoverable.
- Destructive operations have backup and approval.
- Logs contain no credentials or sensitive payloads.
- Dependencies are pinned and scanned.
- Advisors and multi-identity security tests pass.

## Attribution

This guide is adapted from security guidance in the Supabase agent skills and
Supabase product documentation, licensed under the MIT License, and adjusted for
the BytePlus Supabase CLI workspace and branch model.
