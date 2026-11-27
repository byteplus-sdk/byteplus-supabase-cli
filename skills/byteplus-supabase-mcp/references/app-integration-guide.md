# Application integration with BytePlus Supabase

## Resolve application context

Use `get_workspace_url`, `get_publishable_keys`, and relevant read-only
configuration tools for the intended workspace/branch/region.
Select the correct Data API/Auth/Storage URL returned by the service;
do not synthesize a supabase.com or Volcengine endpoint.
Use application Auth sessions for user-facing operations, not an MCP OAuth
token or STS credentials. Generate TypeScript types after schema changes.

## Integration boundaries

| Capability | Guidance |
|---|---|
| Database/Data API | Use schema types, RLS, role grants, and bounded queries |
| Auth | Verify allowed redirects/providers and session handling; keep provider secrets server-side |
| Storage | Separate bucket public-read setting from object write permissions |
| Realtime | Treat database change events as events, not an automatically maintained SQL result set |
| Edge Functions | Put privileged/external integrations behind validated server-side handlers |
| Pages | Confirm project and branch binding before deployment/environment changes |
| AI Gateway | Confirm model, quota, request payload, and cost before calls |

Do not claim a Realtime configuration/publish tool exists unless it is
present in `tools/list`. The platform can support a feature without exposing
its complete control surface through this MCP server.

## Pages workflow

1. Inspect `list_pages_projects` and `get_pages_binding`.
2. Use `list_pages_deployments` with an explicit `pages_project_id` or
   a confirmed binding.
3. Inspect `get_pages_env_vars` safely; avoid copying sensitive variables.
4. Obtain approval before project creation, binding, deployment, environment
   synchronization, or unbinding.
5. Confirm accepted artifact inputs against `create_pages_project` or
   `deploy_pages_project` live schemas. Do not pass a local path when the
   tool expects remote content or another artifact representation.
6. Verify deployment status and application URL separately.

Having a visible Pages project does not prove the selected branch is bound.
Do not create/bind production resources merely to satisfy a read-only test.
`sync_pages_env_vars` is a write and can affect the next build.

## AI Gateway workflow

Use `get_ai_gateway_status`, `list_ai_gateway_models`,
`get_ai_gateway_quota`, and `get_ai_gateway_usage` for discovery.
Inspect `ai_gateway_chat`/`ai_gateway_test` schemas before execution;
these are write-capable or usage-incurring tools, not free health probes.
Confirm quota changes and user-specific scope before
`set_ai_gateway_quota` or `set_ai_gateway_user_quota`.

## Delivery

Report configuration retrieved, code proposed or actually edited,
resources changed, deployment status, and runtime checks separately.
If the agent has only MCP tools and cannot edit application files, provide
an integration snippet or patch rather than claiming local changes.
Do not expose service-role keys in frontend snippets or environment
examples intended for public clients.
