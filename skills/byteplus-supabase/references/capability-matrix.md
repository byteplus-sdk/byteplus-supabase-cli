# CLI Capability Matrix

> This file is generated from `capability-manifest.json`. Do not edit it directly. Update the manifest and run `npm run capability:generate` instead.

## How to Read This Matrix

Use this matrix to identify each command's supported engine, execution plane, mutation risk, resource requirements, and confirmation behavior.

| Field | Values | Description |
| --- | --- | --- |
| Execution plane | Control plane / Data plane / Local | Resource-management APIs, workspace or branch data services, or operations performed only on the local machine |
| Mutation type | Read-only | Does not modify local or remote state |
| Mutation type | Write-capable | May modify state but does not necessarily have a direct rollback operation |
| Mutation type | Reversible | Modifies state and has a corresponding restore, undo, or inverse operation |
| Mutation type | Destructive | May delete, stop, or irreversibly affect resources |
| Resource requirement | required / optional / none | Whether the command needs project, workspace, branch, or compute identifiers |
| Confirmation required | Yes / No | Whether the CLI requires confirmation before execution |

## Command Matrix

### `ai-gateway`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `ai-gateway` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway api-keys` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway api-keys list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway chat` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway chat completions` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway config` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway init` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway models` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway models list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway quota` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway quota get` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway quota set-default` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `ai-gateway quota users` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway quota users get` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway quota users list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway quota users set` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `ai-gateway status` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway test` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `ai-gateway usage` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |

### `auth`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `auth` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `auth config` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth config get` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `auth config set` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth hooks` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth hooks get` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `auth hooks set` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth third-party` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth third-party add` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth third-party list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `auth third-party remove` | Supabase | Data plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `auth third-party sync` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |

### `branches`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `branches` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches children` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches create` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `branches delete` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=none, compute=none | Yes |
| `branches get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches get-default` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches restart` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `branches restorable` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches restore` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `branches restore-window` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `branches set-default` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `branches update` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `branches update-studio-login` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=none, compute=none | Yes |

### `completion`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `completion` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `completion bash` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `completion fish` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `completion powershell` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `completion zsh` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |

### `computes`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `computes` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `computes get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `computes list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `computes update` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |

### `configure`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `configure` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | No |
| `configure delete` | Supabase | Local | Destructive | project=none, workspace=none, branch=none, compute=none | Yes |
| `configure get` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `configure list` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `configure set` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | No |

### `db`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `db` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `db accounts` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db accounts create` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db accounts delete` | Supabase | Data plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db accounts list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `db accounts reset-password` | Supabase | Data plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db advisors` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `db api-config` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db api-config get` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `db api-config set` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db connection-string` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `db databases` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db databases create` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db databases delete` | Supabase | Data plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `db databases list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `db query` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |

### `endpoints`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `endpoints` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `endpoints list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |

### `functions`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `functions` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `functions delete` | Supabase | Data plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `functions deploy` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `functions download` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `functions list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `functions new` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | No |

### `gen`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `gen` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `gen types` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |

### `init`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `init` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | Yes |

### `inspect`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `inspect` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db bloat` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db blocking` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db cache-hit` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db calls` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db db-stats` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db index-sizes` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db index-stats` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db index-usage` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db locks` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db long-running-queries` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db outliers` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db replication-slots` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db role-configs` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db role-connections` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db role-stats` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db seq-scans` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db table-index-sizes` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db table-record-counts` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db table-sizes` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db table-stats` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db total-index-size` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db total-table-sizes` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db traffic-profile` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect db unused-indexes` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `inspect db vacuum-stats` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |
| `inspect report` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=optional | No |

### `login`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `login` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | Yes |

### `logout`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `logout` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | Yes |

### `mcp`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `mcp` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `mcp serve` | Supabase | Data plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |

### `pages`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `pages` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `pages bind` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `pages create` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `pages deploy` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `pages deployments` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `pages deployments list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `pages get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `pages list` | Supabase | Control plane | Read-only | project=required, workspace=none, branch=none, compute=none | No |
| `pages publish` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `pages sync` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `pages unbind` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `pages upload` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |

### `projects`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `projects` | Supabase | Control plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `projects list` | Supabase | Control plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |
| `projects search` | Supabase | Control plane | Read-only | project=none, workspace=none, branch=none, compute=none | No |

### `sandbox`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `sandbox` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox code` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox code run` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox connect` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox create` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `sandbox exec` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files exists` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files info` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files mkdir` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files read` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files remove` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `sandbox files rename` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox files write` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox health` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox info` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox kill` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `sandbox list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox logs` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox metrics` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox port` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox port url` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox process` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox process start` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox quota` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox quota get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox quota set` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `sandbox quota users` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `sandbox timeout` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |

### `secrets`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `secrets` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `secrets list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `secrets set` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `secrets unset` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |

### `seed`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `seed` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `seed buckets` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |

### `skills`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `skills` | Supabase | Local | Write-capable | project=none, workspace=none, branch=none, compute=none | Yes |
| `skills install` | Supabase | Local | Reversible | project=none, workspace=none, branch=none, compute=none | Yes |
| `skills status` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |

### `status`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `status` | Supabase | Local | Read-only | project=none, workspace=none, branch=none, compute=none | No |

### `storage`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `storage` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `storage buckets` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |
| `storage buckets create` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `storage buckets delete` | Supabase | Data plane | Destructive | project=required, workspace=required, branch=optional, compute=none | Yes |
| `storage buckets get` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `storage buckets list` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `storage buckets update` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `storage cp` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `storage ls` | Supabase | Data plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `storage mv` | Supabase | Data plane | Reversible | project=required, workspace=required, branch=optional, compute=none | Yes |
| `storage rm` | Supabase | Data plane | Write-capable | project=required, workspace=required, branch=optional, compute=none | Yes |

### `templates`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `templates` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |
| `templates list` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=optional, compute=none | No |

### `update`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `update` | Supabase | Local | Reversible | project=none, workspace=none, branch=none, compute=none | Yes |

### `workspaces`

| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |
| --- | --- | --- | --- | --- | --- |
| `workspaces` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `workspaces api-keys` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `workspaces compute-settings` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces compute-settings get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `workspaces create` | Supabase | Control plane | Reversible | project=required, workspace=none, branch=none, compute=none | Yes |
| `workspaces delete` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces deletion-protection` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces deletion-protection get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `workspaces list` | Supabase | Control plane | Read-only | project=required, workspace=none, branch=none, compute=none | No |
| `workspaces network-acl` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces network-acl delete` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces network-acl get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `workspaces network-acl set` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces operations` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
| `workspaces overview` | Supabase | Control plane | Read-only | project=required, workspace=none, branch=none, compute=none | No |
| `workspaces rename` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces start` | Supabase | Control plane | Reversible | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces stop` | Supabase | Control plane | Destructive | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces tags` | Supabase | Control plane | Read-only | project=optional, workspace=required, branch=none, compute=none | No |
| `workspaces tags add` | Supabase | Control plane | Write-capable | project=optional, workspace=required, branch=none, compute=none | No |
| `workspaces tags list` | Supabase | Control plane | Read-only | project=optional, workspace=required, branch=none, compute=none | No |
| `workspaces tags remove` | Supabase | Control plane | Write-capable | project=optional, workspace=required, branch=none, compute=none | No |
| `workspaces workspace-settings` | Supabase | Control plane | Write-capable | project=required, workspace=required, branch=none, compute=none | Yes |
| `workspaces workspace-settings get` | Supabase | Control plane | Read-only | project=required, workspace=required, branch=none, compute=none | No |
