# IAM Permission Troubleshooting Guide

Use this guide when `byteplus-supabase-cli` returns `403 Forbidden`,
`AccessDenied`, or another authorization error for a BytePlus control-plane
operation.

## Core Rule

Treat the gateway response as the source of truth.

The response may identify the denied action, required permission, project
scope, or another authorization requirement. Preserve that information exactly
when requesting access.

Do not invent:

- IAM policy names
- Role names
- Permission or scope identifiers
- Console URLs
- Account hierarchy requirements
- Region-specific authorization procedures

If the response does not identify the missing permission, state that clearly
and ask the project administrator or BytePlus platform support to confirm the
requirement for the denied action.

## Understand the Authentication Path

The recommended CLI authentication flow is BytePlus Console Login:

```text
BytePlus Console OAuth 2.0 + PKCE
  -> temporary user-bound STS credentials
  -> signed IAM or ByteAIDAP API request
  -> project-scoped authorization check
```

The CLI caches the temporary Console Login credentials and refreshes them when
possible. Follow the documented BytePlus authentication and authorization
contract when diagnosing this distribution.

Authentication and authorization are separate:

- **Authentication** establishes which identity is making the request.
- **Authorization** determines whether that identity may perform an action in
  the selected project or resource scope.

Logging in again may repair an expired or invalid session. It does not grant a
missing project permission.

## Diagnostic Flow

Follow these steps in order:

1. Capture the exact failure.
2. Check the configured authentication state.
3. Verify remote identity and service routing with a known read operation.
4. Confirm the target project and resource identifiers.
5. Compare a known-working request when only one command fails.
6. Request the exact missing scope only after the earlier checks pass.
7. Rerun the original command after access changes.

## Step 1: Capture the Exact Failure

Save the following information without exposing credentials:

- Full CLI command with secret values removed
- CLI version
- Timestamp and region
- Project, workspace, branch, or compute identifiers
- HTTP status
- Backend error code
- Denied action name
- Request ID or trace ID
- Complete sanitized error message

For example:

```text
HTTP status: 403
Error code: AccessDenied
Action: DescribeWorkspaces
Project ID: <project-id>
Request ID: <request-id>
Message: <sanitized backend message>
```

Do not include access keys, secret keys, session tokens, OAuth tokens, API keys,
database passwords, or full Authorization headers.

## Step 2: Check Authentication Configuration

Inspect the current CLI profile:

```bash
byteplus-supabase-cli status -o json
```

Interpret the result carefully:

| Result | Meaning | Next action |
| --- | --- | --- |
| `authenticated: false` | No usable authentication profile is configured | Run `byteplus-supabase-cli login` |
| Login or refresh reports an expired or invalid token | The Console Login session is unusable | Log in again, then retry a remote read command |
| `authenticated: true` | A local profile is configured | Continue with a remote request; this alone does not prove the token, route, or permissions are valid |
| Every remote command fails before reaching a specific action | Likely authentication, credential refresh, endpoint, or network failure | Repair that prerequisite before diagnosing IAM scope |
| Only one project or action returns `403` | Authentication probably succeeded, but project context, request scope, or authorization may be wrong | Continue with the remaining steps |

Reauthenticate when the session is missing or invalid:

```bash
byteplus-supabase-cli login
```

For a cross-device environment:

```bash
byteplus-supabase-cli login --remote
```

After login, rerun the remote command that originally failed. Do not treat a
successful local `status` result as the final verification.

## Step 3: Verify Project Discovery

List projects visible to the current identity:

```bash
byteplus-supabase-cli projects list \
  --limit 10 \
  --offset 0 \
  -o json
```

`projects list` uses the BytePlus IAM service, while workspace operations use
ByteAIDAP. A successful workspace call does not automatically prove that IAM
project discovery is routed correctly, and a successful IAM project listing
does not prove access to every ByteAIDAP action.

Interpret the result:

| Result | Interpretation |
| --- | --- |
| Project appears in the list | Use its exact project ID in subsequent commands |
| Project does not appear | The identity may not have project visibility, or the wrong profile/environment may be active |
| `projects list` returns `403` | Inspect its own denied action and scope; do not use workspace permissions as proof that IAM should succeed |
| `projects list` returns `InvalidEndpoint` or a routing error | Diagnose IAM endpoint and request routing before requesting more permissions |
| The command returns a credential or signature error | Repair authentication before continuing |

Use the ID-like project identifier returned by the command, not the display
name.

## Step 4: Pass the Project Explicitly

Project-scoped ByteAIDAP actions require the correct project context. Pass it
explicitly:

```bash
byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --limit 10 \
  --offset 0 \
  -o json
```

Apply the same rule to other project-scoped commands:

```bash
byteplus-supabase-cli workspaces operations \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Important distinctions:

- Use the project ID, not its display name.
- A workspace region is a resource attribute; it is not a replacement for the
  project ID.
- Do not mix legacy site or region-selection instructions into this workflow.
- Do not assume that a workspace ID alone supplies the correct project scope
  unless the specific command explicitly resolves it.

If adding the correct `--project-id` fixes the request, the failure was missing
or incorrect project context, not proof of a missing IAM grant.

## Step 5: Check the Request Contract

Before concluding that the user lacks permission, verify that the failing
command sends the same required context as a known-working command.

Check for differences in:

- Service endpoint
- API version
- Action name and capitalization
- `ProjectName` or equivalent project-scoping field
- Workspace, branch, and compute identifiers
- Caller service metadata
- Active CLI profile
- Request source and routing headers

This is especially important when:

- One command works but a similar command returns `403`.
- The same identity succeeds through another CLI or console.
- A known-working project fails only for a newly added command.
- The backend error changed after a CLI upgrade.
- The failure occurs only in one environment or region.

A malformed or incompletely scoped request can be rejected like a permission
failure. Compare the concrete request contract before asking for broader
access.

## Step 6: Determine Whether Scope Is Actually Missing

After authentication, routing, project context, and request fields are
confirmed, a persistent `403` for a specific action is likely an authorization
issue.

Use the backend response to identify:

- Denied action
- Required permission or scope
- Target project
- Target resource
- Request ID

If the response names a permission or scope, request exactly that item through
the approved team process.

If it does not, use wording such as:

> The gateway returned `403 Forbidden` for `<action>` in project
> `<project-id>`, but the response did not identify the required IAM permission.
> Please ask the project administrator or BytePlus platform support to confirm
> the required scope using request ID `<request-id>`.

Do not replace the missing information with a guessed policy or role.

## Step 7: Request Access

Provide the administrator with:

- Requesting user or service identity
- Project ID
- Resource IDs
- Denied action
- Exact permission or scope from the gateway, if present
- Business justification
- Required duration
- Sanitized error text
- Request ID and timestamp

Ask for the least privilege needed for the operation. Do not request a broad
administrative role solely to make troubleshooting easier.

## Step 8: Verify the Resolution

After the access change:

1. Rerun the exact original command with the same target identifiers.
2. Confirm that it reaches the intended project and resource.
3. Check the returned data or mutation result.
4. Record the request ID and result.
5. If it still fails, compare the new backend response with the original one.

An access request is not complete until the original operation succeeds or the
remaining failure is separately identified.

## Common Failure Patterns

| Symptom | Likely boundary | Recommended action |
| --- | --- | --- |
| `status` reports no configured authentication | Local authentication configuration | Run `login`, then test a remote read command |
| Token refresh or credential parsing fails | Console Login session | Reauthenticate; do not request IAM access yet |
| All remote commands fail with signature or credential errors | Authentication or request signing | Repair credentials and profile selection |
| `projects list` returns `InvalidEndpoint` | IAM service routing | Fix endpoint selection before diagnosing permissions |
| Project is absent from `projects list` | Project visibility, identity, or environment selection | Verify the active profile and ask the project owner to confirm visibility |
| Project appears, but a project-scoped command fails without `--project-id` | Missing project context | Retry with the exact project ID |
| One action returns `403`, while comparable actions work | Action-specific scope or request-contract mismatch | Compare request fields, then use the gateway's permission details |
| Every action in one project returns `403` | Project-level visibility or scope | Confirm the project ID and ask the project administrator to inspect access |
| Data-plane request returns `401` while management commands work | Branch API key, user JWT, or data-plane credential | Diagnose the data-plane credential, not IAM project scope |
| Database returns `permission denied` or RLS errors | PostgreSQL grants or RLS | Review database roles and policies; this is not a gateway IAM failure |

## What Not to Do

- Do not repeatedly log in when only one action returns `403`.
- Do not assume every `403` proves that a new policy is required.
- Do not guess policy, role, scope, or console names.
- Do not substitute account instructions from another product.
- Do not confuse project IDs with display names.
- Do not confuse workspace region with project authorization scope.
- Do not hide the backend action or request ID when escalating.
- Do not request broad administrator access before checking request routing and
  project context.
- Do not expose credentials while collecting diagnostics.

## Escalation Template

```text
Subject: Access review for BytePlus Supabase action <action>

Identity:
Project ID:
Workspace ID:
Branch or compute ID:
Region:
CLI version:
Timestamp:
HTTP status:
Backend error code:
Denied action:
Required permission or scope from response:
Request ID:
Sanitized error message:
Business justification:
Required duration:

Validation already completed:
- Authentication configuration checked
- Remote project discovery checked
- Exact project ID passed explicitly
- Request routing and action contract compared
- Original command retried
```

If the gateway does not specify a permission, write `not provided by gateway`
instead of guessing.
