# Remote MCP operations

## Connection and authorization

| Item | Contract |
|---|---|
| Endpoint | `https://mcp.supabase.bytepluses.com/mcp` |
| Transport | Streamable HTTP |
| Initialization | Client sends `initialize` using a server-supported protocol version |
| Session | Preserve `Mcp-Session-Id` when issued; do not reuse it across unrelated client sessions |
| Requests | `POST /mcp`; support the client's event-stream handling where required |
| Authorization | MCP OAuth access token in `Authorization: Bearer ...`, managed by the client |
| Discovery | `/.well-known/oauth-protected-resource/mcp` and `/.well-known/oauth-authorization-server` |
| Backend credentials | Server exchanges the authorized user session for STS; these are not client input |

The MCP access token is not a BytePlus CLI session token or an AK/SK.
Do not configure a fixed `Authorization` header in the plugin.
Let the client perform discovery, registration when supported, PKCE,
browser authorization, token exchange, and refresh.
When refresh fails, reauthorize; do not copy tokens from another client.

## Session URL policy

Example:

```text
https://mcp.supabase.bytepluses.com/mcp?region=ap-southeast-1&read_only=true
```

| Parameter | Effect |
|---|---|
| `region` | Pins the session region; a conflicting tool-body region is rejected |
| `workspace_id` | Pins workspace-constrained tools and hides the account feature group |
| `read_only` | Hides mutating tools; it is not just a model instruction |
| `features` | Comma-separated feature selection replacing the default set |

The current local feature names are `account`, `ai-gateway`, `auth`,
`branching`, `compute`, `database`, `development`, `functions`, `pages`,
`sandbox`, and `storage`. Always inspect the live server.
Network discovery and several workspace settings belong to `account`,
not a separate `network` feature.

Without URL region binding, hosted business calls require a region.
`list_regions` is a bootstrap discovery exception. `ap-southeast-1` is an
example, not permission to silently route an unspecified operation there.
Use `health_check` to verify that requested policy actually took effect.
A connector's "prod-readonly" label does not prove server `read_only=true`.

## Discovery and pagination

Retrieve all `tools/list` pages before concluding that a tool is absent.
Distinguish the server catalog from the subset surfaced by a connector.

For tools with paging fields, use small explicit pages:

```json
{
  "region": "ap-southeast-1",
  "count": 10,
  "offset": 0
}
```

Use `limit` instead of `count` when that tool's schema declares `limit`.
The current shared list normalization treats zero as the maximum page
size, 100; do not use zero when trying to minimize reads.
Never invent paging inputs on tools whose schema does not support them.
Follow `next_offset` where provided; otherwise use the documented page
fields. `count` is the returned row count, not necessarily the total.
Storage object responses may use `has_next` without a total.
Keep an explicit page/request budget and stop when the user's task is
satisfied; do not enumerate every workspace or region unnecessarily.

## Failure classification

| Observed boundary | Conclusion and next action |
|---|---|
| HTTP 401 / `invalid_token` | Reauthorize the MCP client; do not blame the resource API |
| HTTP 403 | Compare identity, region, URL scope, and a known-working read before concluding permissions are missing |
| Tool absent | Check all catalog pages, features, read-only filtering, workspace scope, connector filtering, and deployed version |
| `HELPER_UNAVAILABLE` / transport send error | Preserve full client error and session evidence; reaching the backend is not proven |
| Input/schema error | Correct the declared fields; do not count this as resource-not-found validation |
| Resource error | Record the exact target, safe error code, and request ID |
| Dependency/timeout | Determine whether the operation may have completed before retrying a write |
| Empty list | Check whether filtering legitimately produced no matches |
| Generated URL | Check formatting separately from existence and reachability |

HTTP 200 does not prove tool success: inspect JSON-RPC errors,
`isError`, and content. Current local handlers commonly return JSON as
text content; do not require `structuredContent` on every response.
Never repeat a potentially successful mutation merely because the client
lost its response. Verify state first.

## Useful concrete boundaries

- `get_sandbox` is a single-resource tool; the current local implementation
  returns an explicit error for zero matches. Older deployments may differ.
- `get_sandbox_port_url` constructs a preview URL without checking that the
  sandbox exists or its port is reachable.
- Object and subnet listing can return empty results for nonexistent
  filter targets; an empty list is not proof that the parent exists.
- `list_pages_deployments` requires `pages_project_id` or a branch binding.
- `search_projects(mine=true)` selects the authenticated BytePlus account's
  projects in the current local implementation, not a profile name or an
  individual human creator. Inspect live behavior and deployed version.
