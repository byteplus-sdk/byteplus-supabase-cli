# AI Gateway Guide

Use `byteplus-supabase-cli ai-gateway` to access the AI Gateway for a BytePlus
Supabase workspace branch. The command group covers endpoint discovery, model
listing, chat completions, quota management, usage reporting, and API key
inspection.

## Architecture

AI Gateway operations use two service planes:

| Plane | Operations | Endpoint or service |
| --- | --- | --- |
| Data plane | `status`, `models list`, `chat`, `chat completions`, `test` | OpenAI-compatible branch proxy at `/v1` |
| Control plane | `quota get`, `quota set-default`, `quota users *`, `usage` | ByteAIDAP management API |

The data-plane base URL is the public branch URL followed by `/v1`:

```text
https://<branch-id>.supabase.aidap-global.<region>.bytepluses.com/v1
```

Use `/v1`, not `/ai/v1`. The `/ai/v1/models` and `/ai/models` routes return
`401`, while `/v1/models` is the supported endpoint.

## Prerequisites

Before calling AI Gateway:

1. Authenticate the CLI.
2. Identify the target project and workspace.
3. Ensure the selected workspace has a branch with an available API key.

Verify the current CLI session:

```bash
byteplus-supabase-cli status -o json
```

All examples below use explicit resource identifiers:

```bash
--project-id <project-id> --workspace-id <workspace-id>
```

Add `--branch-id <branch-id>` to target a non-default branch. If omitted, the
CLI resolves the workspace's default branch.

## Quick Start

Inspect the resolved endpoint and credential status:

```bash
byteplus-supabase-cli ai-gateway config \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Confirm connectivity and list available models:

```bash
byteplus-supabase-cli ai-gateway status \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json

byteplus-supabase-cli ai-gateway models list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Send a chat request:

```bash
byteplus-supabase-cli ai-gateway chat \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --model <model-id-from-models-list> \
  --message "Explain row-level security in one sentence." \
  --max-tokens 128
```

## Authentication

Data-plane requests use a branch API key. The CLI resolves the token in the
following order:

1. `--token <token>`
2. The environment variable named by `--token-env <ENV_NAME>`
3. `AI_GATEWAY_TOKEN`
4. `SUPABASE_SERVICE_ROLE_KEY`
5. The automatically resolved branch service role key

The `config` command reports `token_configured: true` when a token is
available. It does not print the token.

For scripts, prefer an environment variable over passing a secret directly on
the command line:

```bash
export AI_GATEWAY_TOKEN="<branch-api-key>"

byteplus-supabase-cli ai-gateway test \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

The service role key is a privileged server-side credential. Do not embed it
in browser applications, commit it to source control, or include it in logs.

## Endpoint and Environment Setup

### Inspect the resolved configuration

```bash
byteplus-supabase-cli ai-gateway config \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

The response includes:

- `workspace_id` and `branch_id`
- `gateway_url`
- OpenAI-compatible `base_url`
- `default_model`
- `token_configured`

### Print environment configuration

Use `init` to generate shell exports for the resolved branch:

```bash
byteplus-supabase-cli ai-gateway init \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Review the output before evaluating it in a shell. The command does not print
or export a resolved secret; provide `AI_GATEWAY_TOKEN` separately.

### Check endpoint health

```bash
byteplus-supabase-cli ai-gateway status \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

The result contains `gateway_url`, `base_url`, `status`, and, for a successful
check, `latency_ms`.

For an end-to-end test that sends a small chat request:

```bash
byteplus-supabase-cli ai-gateway test \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --model <model-id-from-models-list> \
  -o json
```

## Models and Chat

### List models

```bash
byteplus-supabase-cli ai-gateway models list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

The model catalog is provided by the upstream Ark service. Model entries use
`owned_by: "ark"`.

### Send a chat request

```bash
byteplus-supabase-cli ai-gateway chat \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --model <model-id-from-models-list> \
  --system "Answer concisely." \
  --message "What is RLS?" \
  --temperature 0.2 \
  --max-tokens 128
```

Use `--stream` to receive server-sent events:

```bash
byteplus-supabase-cli ai-gateway chat \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --message "List three benefits of RLS." \
  --stream
```

`chat` writes the upstream JSON response, or SSE lines in streaming mode,
without wrapping it in an additional CLI response object. This makes the
output suitable for pipelines.

The legacy command path is also available:

```bash
byteplus-supabase-cli ai-gateway chat completions \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --message "Hello"
```

## Quotas

Quotas can limit daily token and image usage at the workspace default level or
for individual users.

### View the default quota

```bash
byteplus-supabase-cli ai-gateway quota get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

### Update the default quota

```bash
byteplus-supabase-cli ai-gateway quota set-default \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --daily-token-limit 100000 \
  --daily-image-limit 100
```

Only explicitly provided limits are updated. For example, setting
`--daily-token-limit` does not overwrite the existing image limit.

### List and inspect user quotas

```bash
byteplus-supabase-cli ai-gateway quota users list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --limit 20 \
  --offset 0 \
  -o json

byteplus-supabase-cli ai-gateway quota users get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --user-id <user-id> \
  -o json
```

The list command also supports `--user-id`, `--user-name`, and `--email`
filters.

### Set or reset a user quota

```bash
byteplus-supabase-cli ai-gateway quota users set \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --user-id <user-id> \
  --daily-token-limit 5000 \
  --daily-image-limit 10
```

Reset a user to the workspace defaults:

```bash
byteplus-supabase-cli ai-gateway quota users set \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --user-id <user-id> \
  --reset
```

Do not combine `--reset` with explicit limit flags.

## Usage

Show aggregate usage for the branch:

```bash
byteplus-supabase-cli ai-gateway usage \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Restrict the aggregate to one user:

```bash
byteplus-supabase-cli ai-gateway usage \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --user-id <user-id> \
  -o json
```

The result includes total and latest daily token and image counts.

## API Keys

AI Gateway reuses branch API keys; the backend does not provide separate AI
Gateway key issuance, revocation, or rotation APIs.

List available keys:

```bash
byteplus-supabase-cli ai-gateway api-keys list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Key values are masked by default. Use `--reveal` only when the full value is
required, and treat the output as sensitive:

```bash
byteplus-supabase-cli ai-gateway api-keys list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --reveal \
  -o json
```

To replace a branch key, use `branches update-studio-login` or the BytePlus
console. The `ai-gateway api-keys` group intentionally has no `create`,
`revoke`, or `rotate` subcommands.

## Troubleshooting

| Symptom | Likely cause | Resolution |
| --- | --- | --- |
| Data-plane request returns `401` | The token is missing, invalid, or belongs to another branch | Run `ai-gateway config` and verify `token_configured`; then check the selected workspace and branch |
| `model ... not found` | The model ID is not in the current Ark catalog | Run `ai-gateway models list` and use an ID from the response |
| `QuotaExceeded` | The workspace or user reached a daily limit | Inspect `quota get` and `quota users get`, then update the appropriate quota |
| `WorkspaceNotFound` | The workspace does not exist or is outside the selected project | Run `workspaces list --project-id <project-id>` and verify the ID |
| The request targets `/ai/v1` | An unsupported base path is configured | Change the OpenAI-compatible base URL to the branch URL followed by `/v1` |
| `status` succeeds but `test` fails | The endpoint is reachable, but the chat request, model, or token is invalid | List models, verify the token source, and retry `test` with a valid model |
