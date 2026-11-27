# Sandbox through BytePlus Remote MCP

## Locate the sandbox

Resolve workspace, branch, and region first. Inspect `list_sandboxes`
with the live tool's `limit` and `offset`, then use the returned Sandbox ID.
Use `get_sandbox` for details and `get_sandbox_health` for responsiveness.
Do not interpret an empty collection or a syntactically valid ID as proof
that the sandbox exists.

## Choose the capability

| Task | Tools |
|---|---|
| Templates and creation | `list_sandbox_templates`, `create_sandbox` |
| Lifecycle | `connect_sandbox`, `set_sandbox_timeout`, `kill_sandbox` |
| Execution | `exec_sandbox`, `run_sandbox_code`, `start_sandbox_process` |
| Read files | `list_sandbox_files`, `read_sandbox_file`, `get_sandbox_file_info`, `sandbox_file_exists` |
| Write files | `write_sandbox_file`, `make_sandbox_dir`, `rename_sandbox_file`, `remove_sandbox_file` |
| Preview | `get_sandbox_port_url` |
| Observability | `get_sandbox_health`, `get_sandbox_logs`, `get_sandbox_metrics` |
| Quotas/users | `get_sandbox_quota`, `set_sandbox_quota`, `list_sandbox_users` |

Read `tools/list` before choosing runtime, template, timeout, or secure
options. Do not transplant SDK credentials or flags into MCP arguments.

## Execution safety

- Confirm arbitrary code/process execution and file mutation.
- Inspect existing paths before overwriting/removing them.
- Bound command duration and output. Report exit code and captured output,
  not merely that the request was accepted.
- Text file tools are not arbitrary binary transfer tools.
- Never put host or production credentials in sandbox files or command
  strings unless specifically authorized and required.
- Keep cleanup limited to resources created for this task; do not kill
  another user's sandbox because it has a similar name.

## Preview and diagnostics

`get_sandbox_port_url` validates the port range and builds a URL. It does
not check resource existence or whether a process listens on that port.
Use a separate health/process check for runtime diagnosis; do not silently
create a sandbox or start a server just to make the preview work.
Error messages from the data-plane proxy may use HTTP statuses such as
502 for a missing sandbox. Report the actual message and request boundary
rather than rewriting it into an assumed 404.

## Credential boundaries

The client authorizes Remote MCP through OAuth; it does not supply a
service-role key or an `envdAccessToken` as the MCP bearer token.
SDK sandbox credentials are separate from workspace management identity.
Do not assume every operation is pure data plane: current MCP lifecycle,
template, and quota adapters can use management APIs, while execution and
file operations use the branch proxy.
