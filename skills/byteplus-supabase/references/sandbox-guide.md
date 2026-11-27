# Sandbox Guide

Use `byteplus-supabase-cli sandbox` to create isolated execution environments,
run commands or Python code, manage files, expose preview ports, inspect
runtime health, and control usage quotas.

## Architecture

Sandbox commands span two service planes:

| Plane | Operations | Authentication |
| --- | --- | --- |
| Management plane | `list`, `info`, `templates list`, `quota *` | BytePlus Console credentials and project-scoped ByteAIDAP authorization |
| Branch data plane | `create`, `connect`, `kill`, `timeout`, `exec`, `process start`, `code run`, `files *`, `port url`, `health`, `logs`, `metrics` | Resolved branch service role credential; secure Sandboxes also require their envd access token |

Every command resolves a workspace and branch first. Pass them explicitly:

```bash
--project-id <project-id> \
--workspace-id <workspace-id> \
--branch-id <branch-id>
```

`--branch-id` is optional. When omitted, the CLI resolves the workspace's
default branch.

## Credential Boundaries

Do not confuse these credentials:

| Credential | Purpose | Handling |
| --- | --- | --- |
| BytePlus Console temporary STS credentials | Management-plane identity and resource discovery | Managed by `byteplus-supabase-cli login` |
| Branch service role key | Authenticates the CLI to the branch Sandbox proxy | Resolved automatically; never expose it to clients or logs |
| Sandbox envd access token | Authorizes operations inside a secure Sandbox | Supply with `--sandbox-access-token` or `SANDBOX_ACCESS_TOKEN`; treat it as a secret |
| Supabase user session JWT | Application or SDK calls made as a user | Preserves user identity, RLS, and per-user policy |

The CLI envd access token is not interchangeable with an SDK `apiKey`. SDK
integrations normally use a Supabase user session token or a trusted server-side
service role key according to that SDK's contract.

Never publish the service role key, envd access token, preview URL credentials,
or full Sandbox creation response in documentation, issues, or logs.

## Prerequisites

Check the configured CLI profile:

```bash
byteplus-supabase-cli status -o json
```

List the templates available to the target branch:

```bash
byteplus-supabase-cli templates list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Do not guess a template ID. Template IDs and names are scoped to the resolved
workspace and branch.

## Quick Start

Create a Sandbox from a template name:

```bash
byteplus-supabase-cli sandbox create \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --template-name code-interpreter \
  --timeout 900 \
  -o json
```

Capture the returned Sandbox ID. If the response contains a one-time envd access
token, store it securely and remove it from logs or shared output.

Run a command:

```bash
byteplus-supabase-cli sandbox exec \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --command python3 \
  --arg -c \
  --arg "print('hello from Sandbox')"
```

Destroy the Sandbox when finished:

```bash
byteplus-supabase-cli sandbox kill <sandbox-id> \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

`kill` is destructive and asks for confirmation.

## List and Inspect Sandboxes

List one page:

```bash
byteplus-supabase-cli sandbox list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --limit 10 \
  --offset 0 \
  -o json
```

Filter by state or metadata:

```bash
byteplus-supabase-cli sandbox list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --state running \
  --metadata owner=user-123 \
  --metadata purpose=code-review \
  -o json
```

State and metadata filters are applied by the CLI after retrieving the page.
They do not implicitly scan every page.

Inspect one Sandbox:

```bash
byteplus-supabase-cli sandbox info \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  -o json
```

## Create a Sandbox

Exactly one of `--template-name` or `--template-id` is required.

### Create by template name

```bash
byteplus-supabase-cli sandbox create \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --template-name code-interpreter \
  --timeout 900 \
  --metadata owner=user-123 \
  --metadata request_id=req-456 \
  --env TASK_MODE=analysis \
  --env LOG_LEVEL=info \
  -o json
```

### Create by template ID

```bash
byteplus-supabase-cli sandbox create \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --template-id <template-id> \
  --timeout 900 \
  -o json
```

When an ID is provided, the CLI queries the management plane and resolves it to
the template name expected by the data plane.

### Secure mode

Create a Sandbox that requires an envd access token for internal data-plane
operations:

```bash
byteplus-supabase-cli sandbox create \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --template-name code-interpreter \
  --secure \
  -o json
```

For subsequent commands, provide the token through an environment variable:

```bash
export SANDBOX_ACCESS_TOKEN="<envd-access-token>"

byteplus-supabase-cli sandbox health \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  -o json
```

You can override the environment variable for one command:

```bash
byteplus-supabase-cli sandbox health \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --sandbox-access-token "<envd-access-token>" \
  -o json
```

Prefer the environment variable because command-line secrets may be visible in
shell history or process listings.

### Internet access

Outbound internet access is enabled by default. Disable it for workloads that
do not require external connectivity:

```bash
byteplus-supabase-cli sandbox create \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --template-name code-interpreter \
  --allow-internet=false
```

Network isolation reduces exposure but does not replace input validation,
dependency controls, secret management, or output review.

## Lifecycle Management

### Connect

Connect to a running or paused Sandbox:

```bash
byteplus-supabase-cli sandbox connect \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  -o json
```

Treat any returned access token as a secret. A connection does not make the
Sandbox permanent.

### Change the timeout

```bash
byteplus-supabase-cli sandbox timeout \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --timeout 1800 \
  -o json
```

The timeout is a lifetime limit in seconds. Sandboxes are ephemeral and may be
reclaimed when the limit expires. Extending the timeout does not guarantee
indefinite execution.

### Kill selected Sandboxes

```bash
byteplus-supabase-cli sandbox kill \
  <sandbox-id-1> \
  <sandbox-id-2> \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

IDs may also be supplied with repeated `--sandbox-id` flags.

### Review and kill matching Sandboxes

```bash
byteplus-supabase-cli sandbox list \
  --limit 10 \
  --offset 0 \
  --state running \
  --metadata request_id=req-456 \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Review the bounded list page, then pass the selected IDs explicitly to
`sandbox kill`. Bulk deletion mode is not supported.

## Execute Commands

Run a foreground command:

```bash
byteplus-supabase-cli sandbox exec \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --command python3 \
  --arg -c \
  --arg "print(1)" \
  --cwd /workspace \
  --user user \
  --env MODE=test \
  -o json
```

Each command argument requires a separate `--arg`. Environment variables use
repeatable `--env KEY=VALUE` flags.

Start a command and return immediately:

```bash
byteplus-supabase-cli sandbox exec \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --command python3 \
  --arg -m \
  --arg http.server \
  --arg 8000 \
  --background \
  -o json
```

`--background` only changes how the command is started. The process still ends
when the Sandbox is killed or reclaimed.

## Start a Process

Use the explicit process command when process semantics are clearer for the
workflow:

```bash
byteplus-supabase-cli sandbox process start \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --command node \
  --arg server.js \
  --cwd /workspace \
  --env NODE_ENV=production \
  -o json
```

The current command tree provides process start but not a complete process
supervisor interface. Design applications so Sandbox cleanup remains explicit.

## Run Python Code

Execute inline Python:

```bash
byteplus-supabase-cli sandbox code run \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --code "print('hello')" \
  -o json
```

Execute a local Python file:

```bash
byteplus-supabase-cli sandbox code run \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --file ./script.py \
  -o json
```

If both `--code` and `--file` are present, the file content is used. Prefer one
source per command to keep execution intent clear.

Inspect the returned process status, stdout, stderr, and inner exit code. A
successful outer CLI request only proves that the execution service responded;
it does not prove that the program itself succeeded.

## Manage Files

### List files

```bash
byteplus-supabase-cli sandbox files list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --path /workspace \
  --depth 2 \
  -o json
```

### Write a local file

```bash
byteplus-supabase-cli sandbox files write \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --path /workspace/input.txt \
  --file ./input.txt \
  -o json
```

The current command accepts a local file through `--file`. It does not accept
`--stdin` or inline `--content`.

### Read a file

Write the remote content to stdout:

```bash
byteplus-supabase-cli sandbox files read \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --path /workspace/output.txt
```

Write it to a local file:

```bash
byteplus-supabase-cli sandbox files read \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --path /workspace/output.bin \
  --output ./output.bin
```

Do not print binary or sensitive files to a shared terminal.

### Inspect and modify paths

```bash
byteplus-supabase-cli sandbox files exists \
  --sandbox-id <sandbox-id> \
  --path /workspace/input.txt

byteplus-supabase-cli sandbox files info \
  --sandbox-id <sandbox-id> \
  --path /workspace/input.txt

byteplus-supabase-cli sandbox files mkdir \
  --sandbox-id <sandbox-id> \
  --path /workspace/results

byteplus-supabase-cli sandbox files rename \
  --sandbox-id <sandbox-id> \
  --source /workspace/input.txt \
  --destination /workspace/archive/input.txt

byteplus-supabase-cli sandbox files remove \
  --sandbox-id <sandbox-id> \
  --path /workspace/archive/input.txt
```

These examples omit repeated target flags for brevity. In scripts and
non-interactive environments, pass `--project-id`, `--workspace-id`, and
`--branch-id` explicitly.

File removal is destructive. Verify the path and Sandbox ID before execution.

## Networking and Preview URLs

Start an application inside the Sandbox, then build its preview URL:

```bash
byteplus-supabase-cli sandbox port url \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  --port 3000 \
  -o json
```

The port must be between 1 and 65535. A preview URL does not start the process
or verify that the port is listening.

Treat preview URLs as potentially sensitive. Do not publish URLs that include
tokens or provide access to private workloads.

## Health, Logs, and Metrics

Check Sandbox health:

```bash
byteplus-supabase-cli sandbox health \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  -o json
```

Read logs:

```bash
byteplus-supabase-cli sandbox logs \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  -o json
```

Read metrics:

```bash
byteplus-supabase-cli sandbox metrics \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --sandbox-id <sandbox-id> \
  -o json
```

Do not assume that a healthy runtime means the user program succeeded. Inspect
the program's exit status and output separately.

## Quotas and User Usage

View the branch default:

```bash
byteplus-supabase-cli sandbox quota get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Set the default daily Sandbox limit per user:

```bash
byteplus-supabase-cli sandbox quota set \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --daily-limit 100 \
  -o json
```

List user permissions, quotas, and usage:

```bash
byteplus-supabase-cli sandbox quota users \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --limit 20 \
  --offset 0 \
  -o json
```

Filter users:

```bash
byteplus-supabase-cli sandbox quota users \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --user-id <user-id> \
  -o json
```

The current `quota users` command is read-only. It supports `--user-id`,
`--user-name`, and `--email` filters but does not set an individual user's
quota.

## Production Worker Pattern

For application workloads, keep orchestration in a persistent backend worker:

1. The frontend submits a task.
2. The backend validates the user and creates a task record.
3. A worker claims the task and establishes a lease or heartbeat.
4. The worker creates a Sandbox.
5. The Sandbox executes the isolated workload.
6. The worker records progress and stores artifacts.
7. The worker kills the Sandbox in a `finally` or equivalent cleanup block.

Example pseudocode:

```typescript
const task = await claimTask();
let sandboxId: string | undefined;

try {
  const sandbox = await createSandbox(task);
  sandboxId = sandbox.id;

  await heartbeat(task.id);
  const result = await executeTask(sandbox, task);
  await persistArtifacts(task.id, result);
  await completeTask(task.id, result);
} catch (error) {
  await failTask(task.id, error);
  throw error;
} finally {
  if (sandboxId) {
    await killSandbox(sandboxId);
  }
}
```

Do not depend on a terminal session or short-lived HTTP request to own a
long-running Sandbox lifecycle.

## Security Guidelines

- Prefer user-session identity in application SDK integrations so RLS and
  per-user quotas remain effective.
- Keep service role credentials in trusted server-side environments only.
- Never expose the envd access token to browsers, public logs, or task output.
- Disable internet access unless the workload requires it.
- Treat uploaded code and files as untrusted input.
- Avoid injecting untrusted strings into shell commands.
- Use argument arrays instead of constructing shell command strings.
- Apply CPU, memory, time, and quota limits appropriate to the workload.
- Store persistent results outside the Sandbox before cleanup.
- Remove secrets from environment variables before displaying Sandbox metadata.
- Validate preview-port applications independently.
- Kill Sandboxes explicitly even though timeout-based reclamation exists.

## Troubleshooting

| Symptom | Likely boundary | Resolution |
| --- | --- | --- |
| `WorkspaceNotFound` | Incorrect project or workspace context | Run `workspaces list --project-id <project-id>` and verify the ID |
| `Access token not provided` before target resolution | Missing or invalid BytePlus login | Run `status -o json`, then restore login and retry |
| `template ID ... was not found` | The ID is unavailable in the selected branch | Run `templates list` with the same workspace and branch |
| Data-plane request returns `401` | Branch credential, envd token, or data-plane routing is invalid | Verify the selected branch; for secure Sandboxes, supply the correct envd token |
| `ResourceNotFound: Sandbox ... does not exist` | The ID is wrong or the Sandbox expired or was killed | Run `sandbox list` in the same workspace and branch |
| Command request succeeds but the program failed | The inner process returned a non-zero status | Inspect stdout, stderr, status, and the inner exit code |
| Preview URL does not respond | No process is listening, the wrong port was selected, or startup failed | Check the process output, health, logs, and selected port |
| File operation returns unauthorized | Secure Sandbox token is missing or stale | Supply `SANDBOX_ACCESS_TOKEN` or `--sandbox-access-token` |
| `sandbox list` omits expected filtered rows | Client-side filtering applies only to the fetched page | Adjust `--limit` and `--offset`, then retry |

## Cleanup Checklist

- Persist required output and artifacts.
- Stop background processes when practical.
- Remove temporary local files containing secrets.
- Clear `SANDBOX_ACCESS_TOKEN` from the shell environment.
- Kill the Sandbox.
- Confirm it no longer appears as running.
- Record task completion or failure outside the Sandbox.
