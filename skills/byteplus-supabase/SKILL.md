---
name: byteplus-supabase
description: "Manage BytePlus Supabase projects, workspaces, branches, computes, databases, Auth, Realtime, Storage, Edge Functions, Pages, Sandbox, AI Gateway, SQL, schema, RLS, API keys, endpoints, quotas, and MCP operations with byteplus-supabase-cli. Use for resource discovery, application integration, deployment, troubleshooting, IAM permission errors, database security, and production-safe operational workflows on BytePlus AIDAP Supabase."
license: MIT
metadata:
  openclaw:
    emoji: "🧩"
    requires:
      bins:
        - byteplus-supabase-cli
    os:
      - darwin
      - linux
      - windows
---

# BytePlus Supabase

Use `byteplus-supabase-cli` to manage BytePlus AIDAP Supabase resources and
integrate applications with Supabase services.

This Skill documents `byteplus-supabase-cli`. Verify commands against the
installed binary instead of transferring flags or authentication assumptions
from another CLI.

Keep this entrypoint concise. Load only the relevant file from `references/`
for the current task.

## Installation

Node.js 18 or later and npm 8 or later are required. Check them before
installation:

```bash
node --version
npm --version
```

Install the CLI and bundled Skill from the official npm package:

```bash
npx --yes @byteplus-supabase/cli@latest install
```

The installer:

- Installs `byteplus-supabase-cli` through npm's global prefix
- Prepares the native binary for the current operating system
- Stores runtime configuration under `~/.byteplus-supabase/config`
- Stores the runtime cache under `~/.byteplus-supabase/cache`
- Installs the bundled Skill at:

```text
~/.agents/skills/byteplus-supabase
```

The installer does not modify shell startup files. If the command is not found
after installation, inspect npm's global prefix:

```bash
npm prefix -g
```

On macOS or Linux, add its `bin` directory to the current shell:

```bash
export PATH="$(npm prefix -g)/bin:$PATH"
```

Then add the same export to the appropriate shell profile if it resolves the
problem. On Windows, ensure npm's global executable directory is in `PATH` and
open a new terminal.

Verify the CLI and Skill:

```bash
byteplus-supabase-cli --version
byteplus-supabase-cli --help
byteplus-supabase-cli skills status
```

Refresh the bundled Skill from an installed CLI:

```bash
byteplus-supabase-cli skills install
```

Use `--force` only when replacing an existing copy intentionally.

To repair both the CLI and Skill installation:

```bash
npx --yes @byteplus-supabase/cli@latest install --force
```

## First-Use Quick Start

This is the default onboarding path for a new user. Keep the first pass
read-only. Do not create a workspace, write SQL, deploy, or incur cost until the
user understands the target and explicitly approves the action.

### 1. Check authentication

```bash
byteplus-supabase-cli status -o json
```

If `authenticated` is false, log in:

```bash
byteplus-supabase-cli login
```

For a remote or headless terminal:

```bash
byteplus-supabase-cli login --remote
```

Complete the displayed authorization flow, then rerun:

```bash
byteplus-supabase-cli status -o json
```

### 2. Verify remote access

`status` checks the configured local profile. Verify a real remote request:

```bash
byteplus-supabase-cli projects list \
  --limit 10 \
  --offset 0 \
  -o json
```

If this fails:

- Missing or expired credentials: repair login.
- `403 Forbidden` or `AccessDenied`: preserve the action and request ID, then
  follow the IAM troubleshooting guide.
- Endpoint, network, or signature error: diagnose routing or credentials before
  requesting more permissions.

### 3. Select a project

Use the exact project ID returned by `projects list`, not its display name.

Search when the list is large:

```bash
byteplus-supabase-cli projects search \
  --name <project-name> \
  -o json
```

If no project is visible, stop and ask the user to obtain project access or
create a project through the approved BytePlus process. Do not invent a project
ID.

### 4. Select a workspace

```bash
byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --limit 10 \
  --offset 0 \
  -o json
```

If no workspace exists, offer these choices:

1. Continue in read-only discovery mode.
2. Ask a project administrator to create or grant access to a workspace.
3. Create a workspace only after explaining resource allocation, possible cost,
   naming, and lifecycle impact and receiving explicit approval.

Approved creation:

```bash
byteplus-supabase-cli workspaces create <workspace-name> \
  --project-id <project-id> \
  -o json
```

Wait until the workspace and default branch are ready before data-plane work.

### 5. Select a branch

```bash
byteplus-supabase-cli branches list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Use the default branch for initial inspection unless the user requests an
isolated preview branch.

### 6. Inspect application connectivity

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

The first-use goal is to confirm that the endpoint and masked keys can be
resolved. Do not expose a service-role key. Browser applications use only the
Supabase URL and anon key.

### 7. Run the first read-only data-plane query

```bash
byteplus-supabase-cli db query \
  "SELECT now() AS server_time;" \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

This verifies target resolution and database data-plane access without changing
schema or data.

### 8. Choose the next workflow

After the read-only checks pass, ask what the user wants to do:

| Goal | Next reference |
| --- | --- |
| Build a TypeScript or Python application | [`references/app-integration-guide.md`](references/app-integration-guide.md) |
| Design tables or apply a migration | [`references/schema-guide.md`](references/schema-guide.md) |
| Configure user data isolation | [`references/rls-guide.md`](references/rls-guide.md) |
| Deploy an Edge Function | [`references/edge-function-dev-guide.md`](references/edge-function-dev-guide.md) |
| Publish a frontend | [`references/pages-guide.md`](references/pages-guide.md) |
| Run isolated code | [`references/sandbox-guide.md`](references/sandbox-guide.md) |
| Call AI models | [`references/ai-gateway-guide.md`](references/ai-gateway-guide.md) |
| Follow a complete operational sequence | [`references/workflows.md`](references/workflows.md) |

## Scope

Use this Skill for:

- ByteAIDAP project discovery
- Workspace, branch, and compute lifecycle
- Endpoints, API keys, and connection information
- SQL, schema evolution, database resources, advisors, and type generation
- Auth, Realtime, Storage, secrets, and Edge Functions
- Pages deployment and branch binding
- Sandbox lifecycle, execution, files, observability, and quotas
- AI Gateway models, chat, quotas, usage, and API keys
- CLI or MCP-based BytePlus Supabase operations
- IAM, authentication, routing, and permission troubleshooting
- Secure application integration with TypeScript or Python

Do not use it for:

- Upstream Supabase CLI behavior without BytePlus resources
- Unrelated frontend or backend development
- Other product or CLI contracts
- Treating an application user's Supabase Auth session as the CLI's BytePlus
  control-plane login

## Standard Workflow

Follow this order for every task:

1. **Classify the operation**: read, create, modify, deploy, delete, stop, or
   application integration.
2. **Inspect help**: run the relevant `<command> --help`; do not guess flags.
3. **Check authentication**: run `status -o json`.
4. **Resolve the target**: identify project, workspace, and branch IDs.
5. **Read current state** before changing anything.
6. **Explain impact and request confirmation** for write, destructive,
   availability, exposure, or permission changes.
7. **Execute the narrowest operation** with explicit resource IDs.
8. **Verify with a read operation** against the same target.
9. **Classify failures at the correct boundary** instead of blaming login or
   permissions by default.

## Authentication

Start with:

```bash
byteplus-supabase-cli status -o json
```

Authenticate through BytePlus Console OAuth 2.0 with PKCE:

```bash
byteplus-supabase-cli login
```

For a remote terminal:

```bash
byteplus-supabase-cli login --remote
```

The CLI caches temporary Console Login credentials in the BytePlus profile
store. Use the documented login flow instead of introducing undocumented
credential variables, site flags, or AK/SK instructions.

Authentication and authorization are separate:

- Missing, expired, or invalid credentials require authentication repair.
- A persistent action-specific `403` may indicate project context, request
  routing, or IAM scope.
- Repeated login does not grant missing project permissions.

For `403 Forbidden` or `AccessDenied`, read
[`references/iam-permission-guide.md`](references/iam-permission-guide.md).

## Resource Targeting

The resource hierarchy is:

```text
project -> workspace -> branch -> compute / database / endpoint
```

Use explicit flags in scripts:

```text
--project-id <project-id>
--workspace-id <workspace-id>
--branch-id <branch-id>
```

Discover IDs:

```bash
byteplus-supabase-cli projects list --limit 10 --offset 0 -o json

byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --limit 10 \
  --offset 0 \
  -o json

byteplus-supabase-cli branches list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Use returned IDs, not display names. An omitted branch usually resolves to the
workspace's default branch. Do not depend on interactive pickers in automation.

## Read and Write Rules

### Read operations

- Prefer `-o json` for automation.
- Use `--limit` and `--offset`; do not assume fetch-all behavior.
- Confirm resource IDs and engine type before interpreting an empty result.
- Keep structured stdout free of human-readable hints.

### Write operations

Before execution, state:

- Target project, workspace, and branch
- Resource and fields being changed
- Data, availability, cost, permission, or exposure impact
- Verification and recovery approach

After execution, run a matching read command. For SQL, schema, RLS, or database
security changes, also run `db advisors`.

### Destructive and high-impact operations

Require explicit confirmation before:

- `workspaces stop` or `workspaces delete`
- `workspaces network-acl delete`
- `branches delete` or point-in-time restore
- Database, account, bucket, object, function, or Sandbox deletion
- `db query --file` containing destructive or unbounded SQL
- Pages publish, deployment, unbind, or public exposure changes
- Storage public-access changes
- RLS relaxation or JWT-verification disablement
- Credential, password, compute, quota, or network changes

`workspaces stop` affects the entire workspace and all branches. Do not use it
as a branch restart or auto-suspend mechanism. Use `branches restart` for a
branch restart.

## Credential and Output Safety

- Never print or share access keys, secret keys, session tokens, JWTs,
  service-role keys, passwords, database URLs, signed URLs, or Sandbox access
  tokens.
- Browser applications receive only the Supabase URL and anon key.
- The service-role key belongs only in trusted server-side code and bypasses
  RLS.
- `workspaces api-keys` is masked and has no current `--reveal` flag.
- `db connection-string` is masked by default; use `--reveal` only in a
  controlled terminal.
- `ai-gateway api-keys list` is masked by default and supports an explicit
  `--reveal` opt-in.
- Keep JSON, YAML, and TOML stdout machine-readable; progress belongs on
  stderr.
- Do not put secrets in command lines, logs, issues, screenshots, chat, source
  control, frontend bundles, or deployment archives.

## Application Development

For a new Supabase-backed application:

1. Confirm the frontend and backend stack.
2. Decide whether users sign in and define the isolation model.
3. Inspect the workspace, branch, endpoint, schema, and Auth configuration.
4. Design tables, constraints, indexes, grants, and RLS.
5. Review and apply version-controlled SQL.
6. Verify schema, policies, and advisors.
7. Generate application types.
8. Configure the frontend with URL and anon key only.
9. Forward user JWTs so RLS can evaluate identity.
10. Test anonymous, owner, non-owner, expired-token, and trusted-backend paths.
11. Deploy Functions or Pages only after reviewing source and credentials.

Never disable RLS or substitute a service-role key to make ordinary user
requests succeed.

## Error Classification

Preserve the original error, action, target IDs, status code, and request ID.

Classify failures as:

- Authentication or token refresh
- IAM or project-scoped authorization
- Missing or incorrect project/workspace/branch context
- Endpoint, region, or request-routing mismatch
- Invalid flags or resource state
- Data-plane API key or user-JWT failure
- PostgreSQL grants or RLS
- Service dependency, timeout, or backend error

Compare a known-working request before concluding that a `403` is a missing
permission.

## Reference Index

Load only what the task requires:

| Task | Reference |
| --- | --- |
| Complete command inventory and risk metadata | [`references/capability-matrix.md`](references/capability-matrix.md) |
| Command examples and task-to-command mapping | [`references/tool-reference.md`](references/tool-reference.md) |
| End-to-end operational workflows | [`references/workflows.md`](references/workflows.md) |
| SQL queries and operational diagnostics | [`references/sql-playbook.md`](references/sql-playbook.md) |
| Schema design and production migrations | [`references/schema-guide.md`](references/schema-guide.md) |
| Row Level Security | [`references/rls-guide.md`](references/rls-guide.md) |
| Security baseline | [`references/security-guide.md`](references/security-guide.md) |
| TypeScript and Python application integration | [`references/app-integration-guide.md`](references/app-integration-guide.md) |
| Edge Functions | [`references/edge-function-dev-guide.md`](references/edge-function-dev-guide.md) |
| Pages deployment | [`references/pages-guide.md`](references/pages-guide.md) |
| Sandbox operations | [`references/sandbox-guide.md`](references/sandbox-guide.md) |
| AI Gateway | [`references/ai-gateway-guide.md`](references/ai-gateway-guide.md) |
| IAM and permission troubleshooting | [`references/iam-permission-guide.md`](references/iam-permission-guide.md) |
