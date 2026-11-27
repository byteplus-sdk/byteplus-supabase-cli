# BytePlus Supabase CLI

`byteplus-supabase-cli` is the command-line tool for BytePlus Supabase, covering the full development-to-deployment workflow: project management, database operations, Auth/Storage configuration, Edge Function deployment, Pages publishing, Sandbox, and AI Gateway.

## Install & Login

Node.js 18+ is required.

```bash
npx @byteplus-supabase/cli@latest install
```

### Terminal Login

```bash
byteplus-supabase-cli login
byteplus-supabase-cli status
```

`login` opens the BytePlus Console login flow.

### Non-TTY / Remote Login

```bash
byteplus-supabase-cli login --remote
byteplus-supabase-cli status -o json
```

The CLI outputs an authorization URL. Complete the authorization on a device with browser access.

## Core Concepts

```text
Project (categorization dimension)
  ├── Workspace A
  ├── Workspace B
  └── Workspace C

Workspace (operational unit)
  ├── Default Branch
  └── Preview Branch
```

- **Workspace**: Supabase application backend unit, containing database, Auth, Storage, and Functions.
- **Project**: BytePlus-side dimension for categorizing and filtering Workspaces. Does not affect internal Workspace usage.
- **Branch**: Isolated environment within a Workspace, for separating dev/test/prod. When `--branch-id` is omitted, the default Branch is used.

Workspace is the primary operational unit. Most commands auto-prompt for selections or resolve the required Project from configuration, so `--project-id` is rarely needed manually.

## Scenario 1: Connect to an Existing Workspace

Your team has already created a workspace. You need to identify the target environment and start developing.

```bash
export WORKSPACE_ID=<workspace-id>
export BRANCH_ID=<branch-id>

# View service endpoints
byteplus-supabase-cli endpoints list \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# View API keys (do not commit to repository)
byteplus-supabase-cli workspaces api-keys \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# Connectivity check
byteplus-supabase-cli db query "select now()" \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"
```

Frontend or mobile apps should only use the Supabase URL and anon key. `service_role` is server-side only.

## Scenario 2: Create a Development Environment

```bash
# Create a workspace (prompts for Project selection; choose default)
byteplus-supabase-cli workspaces create <workspace-name>

export WORKSPACE_ID=<workspace-id>

# Create a preview branch for feature development
byteplus-supabase-cli branches create <branch-name> \
  --workspace-id "$WORKSPACE_ID"

byteplus-supabase-cli branches list \
  --workspace-id "$WORKSPACE_ID"
```

Use preview branches for dev and testing. Only operate on the default branch after verifying changes.

## Scenario 3: Database Operations & Type Generation

### Query & Execute

```bash
# Execute SQL
byteplus-supabase-cli db query \
  "select id, email from public.users limit 20" \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# Execute SQL from file
byteplus-supabase-cli db query \
  --file ./sql/001_create_tables.sql \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"
```

### Common Database Commands

| Task | Command |
| --- | --- |
| List databases | `db databases list` |
| Create database | `db databases create <name>` |
| List accounts | `db accounts list` |
| Reset account password | `db accounts reset-password <name>` |
| Get connection string | `db connection-string` |
| Check security/performance | `db advisors` |

### Generate Types

```bash
byteplus-supabase-cli gen types \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID" \
  --lang typescript
```

Supports TypeScript, Go, and Swift.

## Scenario 4: Edge Functions

```bash
# Create a function template
byteplus-supabase-cli functions new hello

# Edit and deploy
byteplus-supabase-cli functions deploy hello \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# List deployed functions
byteplus-supabase-cli functions list \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"
```

Deploy multiple functions or use an import map:

```bash
byteplus-supabase-cli functions deploy hello another-function \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID" \
  --import-map ./import_map.json
```

JWT verification is enabled by default. Only use `--no-verify-jwt` when you intentionally need a public endpoint with custom authentication.

## Scenario 5: Publish Pages

```bash
byteplus-supabase-cli pages publish ./web \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID" \
  --name my-site \
  --framework vite \
  --build-command "npm run build" \
  --output-dir dist
```

When a branch is already bound to a Pages project, it deploys to the existing project. `--name` is only needed for the first publish.

Typical publish cycle:

```text
local changes → preview branch → pages publish → verify → default branch
```

## Scenario 6: Auth, Storage & AI

| Task | Commands |
| --- | --- |
| User signup/login/third-party login | `auth config`, `auth hooks`, `auth third-party` |
| Browse/manage Storage files | `storage ls`, `storage cp`, `storage mv`, `storage rm` |
| Manage Storage buckets | `storage buckets` |
| Manage function secrets | `secrets list`, `secrets set`, `secrets unset` |
| Connect models and test calls | `ai-gateway models list`, `ai-gateway test`, `ai-gateway chat` |

## AI Tool Integration

BytePlus Supabase provides two integration modes for AI coding tools:

| Mode | Purpose | Transport | Use Case |
| --- | --- | --- | --- |
| MCP Server | AI tools invoke CLI capabilities | stdio (local) / Streamable HTTP (remote) | Tool calling |
| Skill | AI Agent operation guide and command knowledge pack | Files | Guide Agents to use CLI correctly |

### MCP Server

**Local MCP** (stdio mode, for local development):

```bash
byteplus-supabase-cli mcp serve
```

Add this to the MCP Server configuration of tools like Claude or Cursor. You can scope to a workspace:

```bash
byteplus-supabase-cli mcp serve --workspace-ref <workspace-id>
```

**Remote MCP** (no local CLI installation needed):

Add the following URL in AI tools that support Remote MCP:

```text
https://mcp.supabase.bytepluses.com/mcp
```

On first connection, follow the tool's prompts to complete BytePlus login and authorization.

### Skill

The Skill is distributed with the npm package. Install or refresh:

```bash
npx @byteplus-supabase/cli@latest install
```

Refresh only the installed Skill:

```bash
byteplus-supabase-cli skills install
```

The Skill is installed to `~/.agents/skills/byteplus-supabase/` and includes the following reference documentation:

- Command capability matrix and parameter reference
- Database, Schema, RLS, and SQL workflows
- Auth, Storage, Edge Functions, and Pages
- Sandbox and AI Gateway
- IAM permissions, authentication, routing, and security troubleshooting
- TypeScript/Python app integration guide

## Upgrade & Uninstall

Upgrade:

```bash
npx @byteplus-supabase/cli@latest install
```

Refresh Skill:

```bash
npx @byteplus-supabase/cli@latest install --force
```

Complete uninstall:

```bash
byteplus-supabase-cli uninstall --yes
byteplus-supabase-cli logout
```