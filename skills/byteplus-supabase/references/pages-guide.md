# Pages Deployment Guide

Use `byteplus-supabase-cli pages` to publish and manage frontend sites for a
BytePlus Supabase workspace branch.

## Resource Model

A Pages binding belongs to a specific:

```text
project -> workspace -> branch
```

Most Pages commands resolve a workspace and branch:

- `--workspace-id` selects the workspace.
- `--branch-id` selects the branch and defaults to the workspace's default
  branch.
- In an interactive terminal, the CLI may prompt when the workspace is omitted.
- Automation should always pass resource IDs explicitly.

`pages list` is the exception. It lists Pages projects in the selected ByteAIDAP
project and does not accept workspace or branch scope.

Before a write operation, inspect the login and current binding:

```bash
byteplus-supabase-cli status -o json

byteplus-supabase-cli pages get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Confirm the target project, workspace, branch, existing Pages project, and
latest deployment before continuing.

## Recommended Publish Flow

`pages publish` is the default end-to-end publishing command. It:

1. Packages a local directory or reads an existing ZIP archive.
2. Uploads the deployment resource.
3. Reuses the branch's bound Pages project or creates one.
4. Binds a newly created project to the branch.
5. Synchronizes branch environment variables when required.
6. Starts a deployment.
7. Waits for the deployment to reach a terminal state by default.

Publish a frontend directory:

```bash
byteplus-supabase-cli pages publish ./web \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --config ./pages.yaml \
  -o json
```

If the branch is already bound, the command deploys to that project. If it is
not bound, provide a project name:

```bash
byteplus-supabase-cli pages publish ./web \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --name <pages-project-name> \
  --config ./pages.yaml \
  -o json
```

Without an existing binding or `--name`, the upload may complete but the command
cannot create the Pages project. Preserve the returned resource ID so the
upload can be reused.

### Wait behavior

By default, `publish` waits for the deployment to finish. A successful
structured response includes fields such as:

- `resource_id`
- `deploy_id`
- `status`
- `preview_domain`

Use `--no-wait` only when the caller will track the deployment separately:

```bash
byteplus-supabase-cli pages publish ./web \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --name <pages-project-name> \
  --no-wait \
  -o json
```

With `--no-wait`, success means that the deployment request was accepted. It
does not mean that the site is ready.

Adjust the maximum wait time when necessary:

```bash
byteplus-supabase-cli pages publish ./web \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --wait-timeout 15m \
  -o json
```

Progress is written to stderr. Structured JSON, YAML, or TOML remains isolated
on stdout and can be passed directly to a parser.

## Configuration

Pages configuration supports YAML or JSON. Field names use `snake_case`, and
unknown fields are rejected.

```yaml
framework: vite
root_dir: .
output_dir: dist
build_command: npm run build
install_command: npm ci
nodejs_version: "20"
environment:
  API_URL: https://api.example.com
network:
  public_access: true
  internal_only: false
```

Supported build settings include:

- `framework`
- `root_dir`
- `output_dir`
- `build_command`
- `install_command`
- `nodejs_version`
- `project_version`

Equivalent CLI flags override configuration-file values. Repeated
`--env KEY=VALUE` flags are merged into the environment configuration.

Network-related flags include:

- `--public-access`
- `--internal-only`
- `--auth-protocol`
- `--sso-client-id`
- `--sso-protocol`

Review network exposure carefully. The create and publish flows default to
internal-only access unless explicitly configured otherwise.

## Source Layout

The source argument may be a directory or an existing ZIP archive.

### Directory input

When packaging a directory, the CLI excludes:

- `.git`
- `node_modules`
- `.env`
- `.env.*`

It preserves template files such as `.env.example` and `.env.sample`. It rejects
symbolic links and non-regular files.

Always review the source tree before upload:

```bash
find ./web -type f | sort
```

Do not include credentials, database dumps, local caches, test secrets, or
unrelated build artifacts.

### ZIP input

For a prebuilt ZIP, the CLI checks archive path traversal and symbolic links but
does not apply the directory exclusion rules to its contents. Inspect the
archive yourself:

```bash
unzip -l ./web.zip
```

The archive layout must match the Pages build configuration. If `index.html` is
at the ZIP root, do not configure an unrelated nested `output_dir`, or the
deployment may search for a directory that does not exist.

## Split Pipeline

Use the lower-level commands only when a pipeline needs explicit checkpoints or
must recover from a partially completed publish operation.

### Upload

```bash
byteplus-supabase-cli pages upload ./web \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Save the returned `resource_id`. If a later step fails, reuse it instead of
uploading the same content again.

### Create a project

```bash
byteplus-supabase-cli pages create <pages-project-name> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --resource-id <resource-id> \
  --config ./pages.yaml \
  -o json
```

Project names use lowercase letters, numbers, and hyphens and must start and end
with a letter or number.

To create the project without deploying immediately:

```bash
byteplus-supabase-cli pages create <pages-project-name> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --no-deploy \
  --config ./pages.yaml \
  -o json
```

Use the appropriate scope for a newly created project:

```bash
--scope domestic
--scope overseas
--scope global
```

The default is `overseas`.

### Deploy an uploaded resource

```bash
byteplus-supabase-cli pages deploy \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --resource-id <resource-id> \
  -o json
```

New Pages projects may remain in a provisioning state briefly. The CLI performs
bounded retries for recognized resource-busy states; unrelated errors are
returned immediately.

## Bind an Existing Project

Bind an existing Pages project to a branch:

```bash
byteplus-supabase-cli pages bind <pages-project-id> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

A branch can have one Pages binding. Inspect the current binding and unbind it
before switching to another project.

When the same Pages project is bound to multiple branches, use prefixes to avoid
environment-variable collisions:

```bash
byteplus-supabase-cli pages bind <pages-project-id> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --custom-prefix PREVIEW_ \
  --framework-prefix VITE_
```

The first branch bound to a project may own the unprefixed variable names.

## Synchronize Environment Variables

Refresh the Supabase environment variables injected by the current branch
binding:

```bash
byteplus-supabase-cli pages sync \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

The new values take effect on the next build. `pages publish` automatically
synchronizes an existing project when relevant configuration changes.

Browser applications should receive only public values such as the Supabase URL
and anon key. Never expose service role keys, database credentials, access
tokens, or passwords through framework-prefixed frontend variables.

## Inspect Projects and Deployments

List Pages projects:

```bash
byteplus-supabase-cli pages list \
  --project-id <project-id> \
  --limit 20 \
  --offset 0 \
  -o json
```

Filter by name:

```bash
byteplus-supabase-cli pages list \
  --project-id <project-id> \
  --name <pages-project-name> \
  -o json
```

Inspect the project bound to a branch:

```bash
byteplus-supabase-cli pages get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

List its deployments:

```bash
byteplus-supabase-cli pages deployments list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --limit 20 \
  --offset 0 \
  -o json
```

Offsets must satisfy the command's pagination requirements. Track the specific
`deploy_id` returned by the publish or deploy request rather than assuming the
latest record belongs to the current operation.

## Unbind a Project

```bash
byteplus-supabase-cli pages unbind \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

Unbinding removes only the branch association. It does not delete the Pages
project or its deployment history. The operation is destructive to the binding
and requires confirmation.

## Upload and Credential Flow

The upload sequence is:

```text
CLI -> branch Pages API: request an upload resource
CLI <- resource ID and presigned TOS upload URL
CLI -> TOS: upload the archive directly
CLI -> Pages API: create or deploy the project
```

The archive is uploaded directly to the presigned URL rather than passing
through the branch gateway. The CLI resolves the branch endpoint and service
role credential in memory.

Never put tokens, passwords, service role keys, or Postgres credentials in:

- Command-line arguments
- Source control
- Pages archives
- Browser bundles
- Build logs
- Issues or chat messages

## Troubleshooting

| Symptom | Likely cause | Resolution |
| --- | --- | --- |
| No Pages project is bound | The selected branch has no binding | Bind an existing project or publish with `--name` |
| `WorkspaceNotFound` | A branch ID was passed as the workspace ID, or the project context is wrong | Resolve the parent workspace and pass both IDs explicitly |
| `ServiceUnavailable` immediately after create | The Pages project is still provisioning | Wait briefly and retry the next operation; do not poll aggressively |
| Upload succeeds but create or deploy fails | A later pipeline stage failed | Reuse the returned `resource_id` |
| Deployment cannot find `dist` | ZIP layout and `output_dir` disagree | Inspect the archive and align the output directory |
| Preview domain is not reachable | Deployment is incomplete, access is restricted, or the domain lacks required access context | Inspect the specific deployment status and binding |
| Structured output cannot be parsed | Progress output was mixed with stdout by a wrapper | Preserve stdout and stderr separately and use `-o json` |

## Production Checklist

- Confirm the exact project, workspace, and branch.
- Inspect the current binding before writing.
- Review every file that will be uploaded.
- Exclude secrets and local environment files.
- Align archive layout with `root_dir` and `output_dir`.
- Keep frontend environment variables public-only.
- Prefer `pages publish` for a normal deployment.
- Preserve `resource_id` and `deploy_id` in automated workflows.
- Treat `--no-wait` as request acceptance, not deployment success.
- Poll conservatively and stop at terminal success or failure.
- Verify the final deployment URL and access policy.
- Unbind before switching a branch to a different Pages project.
