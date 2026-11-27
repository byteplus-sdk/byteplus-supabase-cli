# Workflows

This guide provides end-to-end workflows for common BytePlus Supabase tasks.

Use explicit resource identifiers in scripts:

```text
--project-id <project-id>
--workspace-id <workspace-id>
--branch-id <branch-id>
```

Run `--help` before using an unfamiliar command. Resource identifiers select a
target; they do not replace authentication.

## Workflow 1: Authenticate and Discover Resources

### 1. Log in

```bash
byteplus-supabase-cli login
```

Use cross-device login in a remote terminal:

```bash
byteplus-supabase-cli login --remote
```

### 2. Check the configured profile

```bash
byteplus-supabase-cli status -o json
```

A successful local status confirms that a profile is configured. Verify remote
access with project discovery.

### 3. List projects

```bash
byteplus-supabase-cli projects list \
  --limit 10 \
  --offset 0 \
  -o json
```

Record the exact project ID, not the display name.

### 4. List workspaces

```bash
byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --limit 10 \
  --offset 0 \
  -o json
```

### 5. List branches and endpoints

```bash
byteplus-supabase-cli branches list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json

byteplus-supabase-cli endpoints list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 6. Inspect public application configuration

```bash
byteplus-supabase-cli workspaces api-keys \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Use only the Supabase URL and anon key in browser applications. Keep service
role and database credentials server-side.

## Workflow 2: Create a Workspace

Creating a workspace may allocate billable resources. Confirm the target project,
name, and intended compute behavior before execution.

### 1. Create

```bash
byteplus-supabase-cli workspaces create <workspace-name> \
  --project-id <project-id> \
  -o json
```

The backend determines the resource region.

An auto-suspend timeout may be provided at creation:

```bash
byteplus-supabase-cli workspaces create <workspace-name> \
  --project-id <project-id> \
  --suspend-timeout-seconds 3600 \
  -o json
```

Verify current backend semantics and allowed values before choosing a timeout.
Do not assume that the post-create `workspaces compute-settings` command can
change this timeout; its current contract updates only minimum and maximum CU.

### 2. Wait for the workspace to become usable

```bash
byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --detail \
  -o json
```

Do not begin data-plane setup until the required branch and compute are ready.

### 3. Enable deletion protection

```bash
byteplus-supabase-cli workspaces deletion-protection \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --enable
```

### 4. Inspect and tune compute

```bash
byteplus-supabase-cli workspaces compute-settings get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Update the CU range when required:

```bash
byteplus-supabase-cli workspaces compute-settings \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --min-cu 0.5 \
  --max-cu 2
```

Verify the Supabase compute:

```bash
byteplus-supabase-cli computes list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --service-type Supabase \
  -o json
```

## Workflow 3: Make a Safe Database Change on a Branch

Use a preview branch to isolate schema, function, Storage, and application
changes from the default branch.

### 1. Inspect existing branches

```bash
byteplus-supabase-cli branches list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

### 2. Create a branch

```bash
byteplus-supabase-cli branches create dev \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Record the returned branch ID.

### 3. Review the SQL file

```bash
sed -n '1,240p' ./change.sql
```

Check for `DROP`, `TRUNCATE`, unbounded writes, long locks, ownership changes,
and missing rollback steps.

### 4. Apply the change

```bash
byteplus-supabase-cli db query \
  --file ./change.sql \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

### 5. Verify schema and behavior

```bash
byteplus-supabase-cli db query \
  "SELECT column_name, data_type, is_nullable FROM information_schema.columns WHERE table_schema = 'public' AND table_name = '<table-name>' ORDER BY ordinal_position;" \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json

byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --fail-on error \
  -o json
```

Test application access with anon, owner, non-owner, and trusted backend
identities as appropriate.

### 6. Recover or remove the branch

Inspect the restore window:

```bash
byteplus-supabase-cli branches restore-window \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Restore only after confirming source, target, and timestamp:

```bash
byteplus-supabase-cli branches restore \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <target-branch-id> \
  --source-branch-id <source-branch-id> \
  --restore-time <RFC3339>
```

Delete an isolated branch when it is no longer needed:

```bash
byteplus-supabase-cli branches delete \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

## Workflow 4: Initialize a Secure Application

### 1. Discover endpoint and keys

```bash
byteplus-supabase-cli endpoints list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json

byteplus-supabase-cli workspaces api-keys \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 2. Configure public frontend values

For Vite:

```bash
VITE_SUPABASE_URL=https://<branch-host>
VITE_SUPABASE_ANON_KEY=<anon-key>
```

Never put a service role key in a browser-visible variable.

### 3. Create the data model

Write a version-controlled SQL file containing:

- Tables and constraints
- Foreign-key indexes
- RLS enablement
- Grants
- Policies

Apply it:

```bash
byteplus-supabase-cli db query \
  --file ./001_initial_schema.sql \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

### 4. Generate types

```bash
byteplus-supabase-cli gen types \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --lang typescript \
  --schema public \
  > database.types.ts
```

### 5. Test authorization

Test:

- Anonymous access
- Signed-in owner
- Signed-in different user
- Missing or expired JWT
- Service role only through a trusted backend

See [`app-integration-guide.md`](app-integration-guide.md) and
[`rls-guide.md`](rls-guide.md).

## Workflow 5: Diagnose Database Behavior

### 1. Inspect tables and extensions

```bash
byteplus-supabase-cli db query \
  "SELECT table_schema, table_name FROM information_schema.tables WHERE table_schema NOT IN ('pg_catalog', 'information_schema') ORDER BY 1, 2;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>

byteplus-supabase-cli db query \
  "SELECT name, installed_version FROM pg_available_extensions WHERE installed_version IS NOT NULL ORDER BY name;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

### 2. Inspect active queries

```bash
byteplus-supabase-cli db query \
  "SELECT pid, usename, state, now() - query_start AS duration, wait_event_type, wait_event, left(query, 200) AS query FROM pg_stat_activity WHERE state <> 'idle' AND pid <> pg_backend_pid() ORDER BY query_start;" \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

### 3. Run advisors

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

### 4. Inspect a query plan

```bash
byteplus-supabase-cli db query \
  "EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM public.posts WHERE user_id = '<user-id>' ORDER BY created_at DESC LIMIT 20;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

`EXPLAIN ANALYZE` executes the statement. Use it only for statements that are
safe to execute.

## Workflow 6: Deploy an Edge Function

### 1. Inspect deployed functions

```bash
byteplus-supabase-cli functions list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 2. Create the local scaffold

```bash
byteplus-supabase-cli functions new my-api
```

Edit:

```text
supabase/functions/my-api/index.ts
```

### 3. Review security

- Keep JWT verification enabled for user-facing APIs.
- Validate Bearer tokens with `auth.getUser()`.
- Use the anon key plus the forwarded user JWT.
- Keep service role credentials isolated.
- Do not include `.env` or secrets in source.

### 4. Deploy

```bash
byteplus-supabase-cli functions deploy my-api \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

### 5. Verify

```bash
byteplus-supabase-cli functions list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Test missing, invalid, expired, owner, and non-owner tokens. See
[`edge-function-dev-guide.md`](edge-function-dev-guide.md).

## Workflow 7: Manage Storage Safely

### 1. List buckets

```bash
byteplus-supabase-cli storage buckets list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 2. Create a private bucket

```bash
byteplus-supabase-cli storage buckets create documents \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --file-size-limit 10485760 \
  --allowed-mime-type application/pdf
```

Private is the safe default. Use `--public` only for intentionally public files.

### 3. Create Storage policies

Use user-scoped object paths such as:

```text
<user-id>/<file-id>
```

Create and test `storage.objects` policies for list, read, insert, update, and
delete.

### 4. Upload an object

```bash
byteplus-supabase-cli storage cp \
  ./report.pdf \
  ss:///documents/<user-id>/report.pdf \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

### 5. Verify and clean up

```bash
byteplus-supabase-cli storage ls \
  ss:///documents/<user-id>/ \
  --project-id <project-id> \
  --workspace-id <workspace-id>

byteplus-supabase-cli storage rm \
  ss:///documents/<user-id>/report.pdf \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Review recursive or destructive operations before execution.

## Workflow 8: Publish a Frontend with Pages

### 1. Build and review

```bash
npm ci
npm run build
find ./dist -type f | sort
```

Confirm that the output contains no `.env`, service role key, database
credential, or source map that should remain private.

### 2. Inspect the current binding

```bash
byteplus-supabase-cli pages get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 3. Publish

```bash
byteplus-supabase-cli pages publish ./dist \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --name <pages-project-name> \
  -o json
```

Omit `--name` when the branch already has a binding.

### 4. Verify the specific deployment

Preserve `resource_id` and `deploy_id` from the response. If `--no-wait` was
used, poll deployment history conservatively:

```bash
byteplus-supabase-cli pages deployments list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

See [`pages-guide.md`](pages-guide.md).

## Workflow 9: Run an Isolated Sandbox Task

### 1. List templates

```bash
byteplus-supabase-cli templates list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 2. Create a Sandbox

```bash
byteplus-supabase-cli sandbox create \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --template-name code-interpreter \
  --timeout 900 \
  --metadata request_id=<request-id> \
  -o json
```

Capture the Sandbox ID and securely store any envd access token.

### 3. Execute

```bash
byteplus-supabase-cli sandbox exec \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --sandbox-id <sandbox-id> \
  --command python3 \
  --arg -c \
  --arg "print('hello')" \
  -o json
```

Inspect stdout, stderr, status, and the inner exit code.

### 4. Persist output

Copy required artifacts out of the Sandbox before cleanup.

### 5. Kill in every outcome

```bash
byteplus-supabase-cli sandbox kill <sandbox-id> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

Production workers should place cleanup in a `finally` or equivalent path. See
[`sandbox-guide.md`](sandbox-guide.md).

## Workflow 10: Test AI Gateway

### 1. Inspect configuration

```bash
byteplus-supabase-cli ai-gateway config \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 2. List models

```bash
byteplus-supabase-cli ai-gateway models list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

### 3. Run a small test

```bash
byteplus-supabase-cli ai-gateway test \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --model <model-id> \
  -o json
```

### 4. Send a chat request

```bash
byteplus-supabase-cli ai-gateway chat \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --model <model-id> \
  --message "Explain RLS in one sentence." \
  --max-tokens 128
```

See [`ai-gateway-guide.md`](ai-gateway-guide.md).

## Workflow 11: Diagnose a Permission Failure

### 1. Capture the exact action and request ID

Do not remove backend details needed for diagnosis, but redact credentials.

### 2. Check local authentication

```bash
byteplus-supabase-cli status -o json
```

### 3. Verify project discovery

```bash
byteplus-supabase-cli projects list -o json
```

### 4. Retry with explicit context

```bash
byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  -o json
```

### 5. Compare the request contract

If one similar command works, compare service endpoint, API version, action,
project scope, and target IDs before requesting broader access.

### 6. Request the exact scope

Use the permission named by the backend response. Do not guess policy or role
names. See [`iam-permission-guide.md`](iam-permission-guide.md).

## Workflow 12: Stop or Delete a Workspace

These operations affect the complete workspace, not one branch.

### 1. Inspect the target

```bash
byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --detail \
  -o json
```

### 2. Check dependencies and protection

```bash
byteplus-supabase-cli workspaces deletion-protection get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Review applications, Pages bindings, functions, branches, Storage, and database
backup requirements.

### 3. Obtain explicit approval

State the workspace ID and impact before proceeding.

### 4. Stop or delete

Stop:

```bash
byteplus-supabase-cli workspaces stop \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Delete:

```bash
byteplus-supabase-cli workspaces delete \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

### 5. Verify

Rerun `workspaces list` and confirm the intended terminal state. Never use
workspace stop as a substitute for branch restart or automatic compute suspend.

## Workflow Checklist

For every workflow:

- Confirm authentication.
- Pass explicit resource IDs.
- Inspect current state before writing.
- Explain cost, availability, and destructive impact.
- Review files, SQL, filters, and archive contents.
- Obtain confirmation for write or destructive operations.
- Keep secrets out of command lines and logs.
- Preserve structured stdout.
- Verify the specific operation result.
- Record IDs needed for recovery.
- Clean up temporary branches, Sandboxes, files, and credentials.
