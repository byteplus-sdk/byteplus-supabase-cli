# BytePlus Remote MCP tool selection

## Authority and scope

The table below describes the current local canonical registry: 136 tools
across 11 feature groups plus two system tools. A deployed server can
expose a different revision or policy-filtered subset. Retrieve all live
`tools/list` pages and inspect schemas before invoking tools.
Hidden compatibility aliases are not additional advertised capabilities.

`R` means the local registry does not classify the tool as mutating;
it does not mean the output is public or free of sensitive information.
`W` means write-capable, state-changing, or usage-incurring, and hidden
under server read-only policy.

| Feature | Count | Read capabilities (R) | Write capabilities (W) |
|---|---:|---|---|
| System | 2 | `health_check`, `list_regions` | None |
| `account` | 27 | `list_projects`, `search_projects`, `list_workspaces`, `get_workspace`, `get_network_restrictions`, `list_endpoints`, `list_vpcs`, `list_subnets`, `list_eips` | `create_workspace`, `stop_workspace`, `start_workspace`, `set_workspace_deletion_protection`, `delete_workspace`, `rename_workspace`, `create_workspace_tags`, `delete_workspace_tags`, `update_workspace_retention`, `update_workspace_private_dns`, `sleep_workspace`, `wake_workspace`, `create_network_restrictions`, `update_network_restrictions`, `delete_network_restrictions`, `enable_public_endpoint`, `disable_public_endpoint`, `enable_private_endpoint` |
| `branching` | 11 | `list_branches`, `get_branch`, `get_default_branch`, `get_branch_restore_window`, `list_restorable_branches` | `create_branch`, `delete_branch`, `restore_branch`, `update_branch`, `set_default_branch`, `update_studio_login` |
| `compute` | 5 | `get_compute_settings`, `list_computes`, `get_compute` | `modify_compute_settings`, `restart_compute` |
| `database` | 16 | `list_tables`, `list_extensions`, `list_migrations`, `get_database_connection_string`, `get_database_api_config`, `get_database_advisors`, `list_database_accounts`, `list_databases` | `execute_sql`, `apply_migration`, `set_database_api_config`, `create_database_account`, `delete_database_account`, `reset_database_account_password`, `create_database`, `delete_database` |
| `auth` | 8 | `get_auth_config`, `get_auth_hooks_config`, `list_third_party_auth` | `update_auth_config`, `update_auth_hooks_config`, `create_third_party_auth`, `delete_third_party_auth`, `sync_third_party_auth` |
| `storage` | 12 | `list_storage_buckets`, `get_storage_config`, `get_storage_bucket`, `list_storage_objects`, `download_storage_object` | `create_storage_bucket`, `delete_storage_bucket`, `update_storage_bucket`, `copy_storage_object`, `move_storage_object`, `delete_storage_objects`, `upload_storage_object` |
| `functions` | 7 | `list_edge_functions`, `get_edge_function`, `list_secrets` | `deploy_edge_function`, `delete_edge_function`, `set_secrets`, `unset_secrets` |
| `pages` | 9 | `list_pages_projects`, `list_pages_deployments`, `get_pages_env_vars`, `get_pages_binding` | `create_pages_project`, `deploy_pages_project`, `bind_pages_project`, `unbind_pages_project`, `sync_pages_env_vars` |
| `sandbox` | 25 | `list_sandboxes`, `get_sandbox`, `list_sandbox_files`, `read_sandbox_file`, `sandbox_file_exists`, `get_sandbox_file_info`, `get_sandbox_port_url`, `get_sandbox_health`, `get_sandbox_logs`, `get_sandbox_metrics`, `list_sandbox_templates`, `get_sandbox_quota`, `list_sandbox_users` | `create_sandbox`, `kill_sandbox`, `set_sandbox_timeout`, `connect_sandbox`, `exec_sandbox`, `run_sandbox_code`, `write_sandbox_file`, `make_sandbox_dir`, `remove_sandbox_file`, `rename_sandbox_file`, `start_sandbox_process`, `set_sandbox_quota` |
| `ai-gateway` | 10 | `get_ai_gateway_status`, `list_ai_gateway_models`, `get_ai_gateway_quota`, `list_ai_gateway_users`, `get_ai_gateway_user`, `get_ai_gateway_usage` | `ai_gateway_test`, `ai_gateway_chat`, `set_ai_gateway_quota`, `set_ai_gateway_user_quota` |
| `development` | 4 | `generate_typescript_types`, `get_workspace_url`, `get_publishable_keys`, `list_workspace_operations` | None |

## Discovery examples

These are `tools/call` arguments, not CLI commands or direct HTTP paths.
They use the local input shapes; verify the live schema.

List projects:

```json
{"region":"ap-southeast-1","count":10,"offset":0}
```

List workspaces in a known IAM project:

```json
{"project_name":"<project-id>","region":"ap-southeast-1","count":10,"offset":0}
```

Despite its name, the local `list_workspaces.project_name` input identifies
the IAM project scope. Do not substitute a display name blindly.
An unscoped listing can discover projects first; bound the overall work.

List branches:

```json
{"workspace_id":"<workspace-id>","region":"ap-southeast-1","count":10,"offset":0}
```

Get a sandbox:

```json
{"workspace_id":"<workspace-id>","branch_id":"<branch-id>","sandbox_id":"<sandbox-id>","region":"ap-southeast-1"}
```

List sandboxes:

```json
{"workspace_id":"<workspace-id>","branch_id":"<branch-id>","region":"ap-southeast-1","limit":10,"offset":0}
```

Search the authenticated account's projects:

```json
{"mine":true,"region":"ap-southeast-1","count":5,"offset":0}
```

`mine` means current authenticated BytePlus account ownership in the local
implementation. It does not mean profile-name matching or human creator
matching. On an older deployment, report the exact failure rather than
inventing the owner's identifier.

## Tool-specific cautions

- Workspace URL binding hides the entire `account` feature, including
  network discovery tools in that group.
- SQL execution remains a write-capable tool even for SELECT statements.
- Compute modification requires an actual change: name, paired min/max CU,
  or a supported suspend timeout. A compute ID alone is not a mutation.
- Storage bucket updates require at least one update field.
- Stop/start, sleep/wake, and restart have different semantics; do not
  substitute them to satisfy a requested lifecycle operation.
- Pages deployment listing needs an explicit project ID or branch binding.
- Downloading an object can return sensitive data; read classification is
  not permission to disclose it.
- See [mcp-operations.md](mcp-operations.md) for pagination and error
  boundaries, and [security-guide.md](security-guide.md) before writes.
