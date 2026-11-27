# Edge Functions through Remote MCP

## Inspect and prepare

1. Resolve workspace, branch, and region.
2. Use `list_edge_functions` with declared pagination.
3. Inspect a specific function using `get_edge_function`; confirm its
   slug, source/runtime metadata, JWT verification, and existing behavior.
4. Inspect secret names using `list_secrets`. Do not request their values
   in a human-facing response.

## Deployment input

The current local `deploy_edge_function` input uses `slug` and source
`code`, not a local directory path:

```json
{
  "workspace_id": "<workspace-id>",
  "branch_id": "<branch-id>",
  "region": "ap-southeast-1",
  "slug": "hello",
  "code": "<reviewed-function-source>",
  "verify_jwt": true
}
```

This is a shape example, not authorization to deploy.
The local schema supports runtime-specific `runtime`, `import_map`, and
`requirements`; confirm them against the live tools before supplying
additional fields. The default Node runtime is `native-node20/v1`.
Do not infer support for arbitrary filesystem bundles or runtimes from
the upstream Supabase CLI.

## Implementation rules

- Validate request input, methods, authorization, and payload sizes.
- Keep privileged database access on the server. Apply appropriate user
  checks before performing a privileged operation.
- Use environment variables for secrets; never hardcode credentials.
- Set CORS deliberately for intended clients, not as an auth bypass.
- Return useful HTTP errors without credentials or database internals.
- Bound external requests and map dependency failures accurately.

## Deployment and verification

Confirm the production target and behavior change. Use `set_secrets`
only for explicitly authorized configuration changes; tools may receive
sensitive values but these must not be echoed to logs or summaries.
Deploy once, inspect the returned result, then retrieve the function again.
If an HTTP invocation tool is available and the user authorizes it, exercise
a bounded test request. Without an invocation capability, report deployment
and metadata verification separately from runtime testing.

For a timeout, check existing state before re-deploying.
Use `delete_edge_function` or `unset_secrets` only with explicit approval
for the target and its availability/configuration impact.
