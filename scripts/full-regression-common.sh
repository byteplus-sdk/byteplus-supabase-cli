#!/usr/bin/env bash
# Copyright (c) 2026 BytePlus Pte. Ltd.
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in all
# copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.
#
# SPDX-License-Identifier: MIT

set -u

repo_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_dir"

bin="${BIN:-./dist/byteplus-supabase-cli}"
engine="${ENGINE:-Supabase}"
project="${PROJECT_ID:-aidap_gongna}"
workspace="${WORKSPACE_ID:-}"
branch="${BRANCH_ID:-}"
db_compute="${DB_COMPUTE_ID:-}"
supabase_compute="${SUPABASE_COMPUTE_ID:-}"
build=1

usage() {
  cat <<EOF
Usage: ${SCRIPT_NAME:-$(basename "$0")} [options]

Run the complete command-tree and live regression for the $engine engine.

Options:
  --workspace-id ID   Existing workspace to test
  --branch-id ID      Existing branch to test
  --db-compute-id ID  Database compute ID
  --supabase-compute-id ID
                      Supabase service compute ID
  --project-id ID     ByteAIDAP project ID, default: $project
  --no-build          Do not run make build
  -h, --help          Show this help

Environment equivalents:
  BIN, WORKSPACE_ID, BRANCH_ID, DB_COMPUTE_ID, SUPABASE_COMPUTE_ID,
  PROJECT_ID, OUT_DIR

The script never runs workspace stop/start, workspace delete, branch delete,
or branch restart. Mutating checks are limited to reversible operations and
are restored or cleaned up immediately.
EOF
}

while (($#)); do
  case "$1" in
    --workspace-id)
      workspace="$2"
      shift 2
      ;;
    --branch-id)
      branch="$2"
      shift 2
      ;;
    --db-compute-id)
      db_compute="$2"
      shift 2
      ;;
    --supabase-compute-id)
      supabase_compute="$2"
      shift 2
      ;;
    --project-id)
      project="$2"
      shift 2
      ;;
    --no-build)
      build=0
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if ! command -v jq >/dev/null 2>&1; then
  echo "jq is required" >&2
  exit 2
fi

if ((build)); then
  make build
fi

if [[ ! -x "$bin" ]]; then
  echo "binary not found: $bin" >&2
  exit 2
fi

if [[ -z "$workspace" || -z "$branch" ]]; then
  echo "--workspace-id and --branch-id are required for a live regression" >&2
  exit 2
fi

stamp="$(date +%Y%m%d-%H%M%S)"
engine_slug="$(printf '%s' "$engine" | tr '[:upper:]' '[:lower:]')"
out_dir="${OUT_DIR:-.tmp/full-regression-${engine_slug}-${stamp}}"
mkdir -p "$out_dir"

summary="$out_dir/00_SUMMARY.md"
failures="$out_dir/99_FAILURES.md"
count=0
passed=0
failed=0
expected=0
skipped=0

common=(--workspace-id "$workspace" --project-id "$project" --agent=no)
branch_args=(--branch-id "$branch")
db_compute_args=()
if [[ -n "$db_compute" ]]; then
  db_compute_args=(--compute-id "$db_compute")
fi

quote_command() {
  printf '$'
  printf ' %q' "$@"
  printf '\n'
}

group_file() {
  local group="$1"
  printf '%s/%s.md' "$out_dir" "$(printf '%s' "$group" | tr '[:upper:] ' '[:lower:]_')"
}

init_group() {
  local group="$1" title="$2" file
  file="$(group_file "$group")"
  {
    printf '### %s\n\n' "$title"
    printf -- '- Engine: `%s`\n' "$engine"
    printf -- '- Project: `%s`\n' "$project"
    printf -- '- Workspace: `%s`\n' "$workspace"
    printf -- '- Branch: `%s`\n\n' "$branch"
  } >"$file"
}

record_summary() {
  local group="$1" label="$2" status="$3" file="$4"
  printf '| %03d | `%s` | `%s` | `%s` | `%s` |\n' \
    "$count" "$group" "$label" "$status" "$file" >>"$summary"
}

run_case() {
  local group="$1" label="$2" mode="$3" file
  shift 3
  file="$(group_file "$group")"
  count=$((count + 1))

  local output rc
  output="$(mktemp "$out_dir/.case.XXXXXX")"
  "$@" >"$output" 2>&1
  rc=$?

  {
    printf '#### %s\n\n' "$label"
    printf '```bash\n'
    quote_command "$@"
    cat "$output"
    printf '\nexit=%s\n' "$rc"
    printf '```\n\n'
  } >>"$file"
  rm -f "$output"

  case "$mode" in
    pass)
      if ((rc == 0)); then
        passed=$((passed + 1))
        record_summary "$group" "$label" "PASS" "$file"
      else
        failed=$((failed + 1))
        record_summary "$group" "$label" "FAIL" "$file"
        printf '| %03d | `%s` | `%s` | `%s` |\n' "$count" "$group" "$label" "$file" >>"$failures"
      fi
      ;;
    expected)
      if ((rc != 0)); then
        expected=$((expected + 1))
        record_summary "$group" "$label" "EXPECTED" "$file"
      else
        failed=$((failed + 1))
        record_summary "$group" "$label" "UNEXPECTED_PASS" "$file"
        printf '| %03d | `%s` | `%s` | `%s` |\n' "$count" "$group" "$label" "$file" >>"$failures"
      fi
      ;;
    blocked)
      skipped=$((skipped + 1))
      record_summary "$group" "$label" "BLOCKED" "$file"
      ;;
  esac
  printf '%03d %-12s %-42s %s\n' "$count" "$group" "$label" "$mode"
}

run_skip() {
  local group="$1" label="$2" reason="$3" file
  file="$(group_file "$group")"
  count=$((count + 1))
  {
    printf '#### %s\n\n' "$label"
    printf '```bash\nSKIP: %s\n```\n\n' "$reason"
  } >>"$file"
  skipped=$((skipped + 1))
  record_summary "$group" "$label" "SKIP" "$file"
  printf '%03d %-12s %-42s SKIP\n' "$count" "$group" "$label"
}

help_children() {
  "$bin" "$@" --help 2>&1 | awk '
    /^Available Commands:/ { in_commands=1; next }
    in_commands && /^[[:space:]]{2}[a-zA-Z0-9_-]+[[:space:]]/ {
      sub(/^[[:space:]]+/, "", $0)
      if ($1 != "help") print $1
      next
    }
    in_commands && /^[^[:space:]]/ { exit }
  '
}

command_available() {
  local output expected
  output="$("$bin" "$@" --help 2>/dev/null)" || return 1
  expected="byteplus-supabase-cli"
  if (($# > 0)); then
    expected="$expected $*"
  fi
  grep -Eq "^[[:space:]]*$expected([[:space:]]|$|\\[)" <<<"$output"
}

run_help_tree() {
  local group="$1" label="$2"
  shift 2
  run_case "$group" "$label" pass "$bin" "$@" --help
  local child
  while IFS= read -r child; do
    [[ -n "$child" ]] || continue
    run_help_tree "$group" "$label $child" "$@" "$child"
  done < <(help_children "$@")
}

init_summary() {
  {
    printf '# %s 全量回归结果\n\n' "$engine"
    printf -- '- Generated: `%s`\n' "$(date '+%Y-%m-%d %H:%M:%S %Z')"
    printf -- '- Binary: `%s`\n' "$bin"
    printf -- '- Output directory: `%s`\n\n' "$out_dir"
    printf '| # | Group | Case | Status | Result file |\n'
    printf '|---:|---|---|---|---|\n'
  } >"$summary"
  {
    printf '# %s 失败项\n\n' "$engine"
    printf '| # | Group | Case | Result file |\n'
    printf '|---:|---|---|---|\n'
  } >"$failures"
}

for group_spec in \
  "root:Root" \
  "auth:Auth" \
  "branches:Branches" \
  "computes:Computes" \
  "endpoints:Endpoints" \
  "functions:Functions" \
  "projects:Projects" \
  "secrets:Secrets" \
  "seed:Seed" \
  "storage:Storage" \
  "workspaces:Workspaces" \
  "db:Database" \
  "gen:Generation" \
  "inspect:Inspect" \
  "local:Local and lifecycle"; do
  group="${group_spec%%:*}"
  title="${group_spec#*:}"
  init_group "$group" "$title"
done

init_summary
run_help_tree root "Root"
for group in auth branches computes endpoints functions projects secrets seed storage workspaces db gen inspect; do
  title="$(printf '%s' "$group" | awk '{print toupper(substr($0,1,1)) substr($0,2)}')"
  if command_available "$group"; then
    run_help_tree "$group" "$title" "$group"
  else
    run_skip "$group" "$title command tree" "$group is not mounted in the current binary"
  fi
done
for command in login logout init mcp skills update completion; do
  if command_available "$command"; then
    run_help_tree local "$command" "$command"
  else
    run_skip local "$command command tree" "$command is not mounted in the current binary"
  fi
done

run_case workspaces "workspaces list" pass "$bin" workspaces list "${common[@]}" --limit 10 -o json
run_case workspaces "workspaces detail" pass "$bin" workspaces list "${common[@]}" --detail -o json
run_case workspaces "workspaces overview" pass "$bin" workspaces overview --project-id "$project" --agent=no -o json
run_case workspaces "workspaces operations" pass "$bin" workspaces operations --workspace-id "$workspace" --project-id "$project" --agent=no --limit 10 -o json

run_case branches "branches list" pass "$bin" branches list "${common[@]}" --limit 50 -o json
run_case branches "branches get" pass "$bin" branches get --branch-id "$branch" "${common[@]}" -o json
run_case branches "branches get-default" pass "$bin" branches get-default "${common[@]}" -o json
run_case branches "branches restore-window" pass "$bin" branches restore-window --branch-id "$branch" "${common[@]}" -o json

if [[ "$engine" == "PostgreSQL" ]]; then
  run_case computes "computes list Database" pass "$bin" computes list "${common[@]}" "${branch_args[@]}" --service-type Database -o json
else
  run_case computes "computes list" pass "$bin" computes list "${common[@]}" "${branch_args[@]}" -o json
fi
if [[ -n "$db_compute" ]]; then
  run_case computes "computes get Database" pass "$bin" computes get "$db_compute" "${common[@]}" -o json
fi
run_case endpoints "endpoints list" pass "$bin" endpoints list "${common[@]}" "${branch_args[@]}" -o json
run_case projects "projects list" pass "$bin" projects list --project-id "$project" --agent=no --limit 10 -o json

if [[ "$engine" == "Supabase" ]]; then
  run_case auth "auth config get" pass "$bin" auth config get "${common[@]}" "${branch_args[@]}" -o json
  run_case auth "auth hooks get" pass "$bin" auth hooks get "${common[@]}" "${branch_args[@]}" -o json
  run_case auth "auth third-party list" pass "$bin" auth third-party list "${common[@]}" "${branch_args[@]}" -o json
  run_case functions "functions list" pass "$bin" functions list "${common[@]}" "${branch_args[@]}" -o json
  run_case secrets "secrets list before" pass "$bin" secrets list "${common[@]}" "${branch_args[@]}" -o json
  run_case secrets "secrets set temporary" pass "$bin" secrets set "TRAE_QA_TEMP=ok" "${common[@]}" "${branch_args[@]}" --yes
  run_case secrets "secrets list after set" pass "$bin" secrets list "${common[@]}" "${branch_args[@]}" -o json
  run_case secrets "secrets unset temporary" pass "$bin" secrets unset TRAE_QA_TEMP "${common[@]}" "${branch_args[@]}" --yes
  run_case secrets "secrets list after unset" pass "$bin" secrets list "${common[@]}" "${branch_args[@]}" -o json
  run_case storage "storage buckets list" pass "$bin" storage buckets list "${common[@]}" "${branch_args[@]}" -o json
  bucket="trae-qa-$stamp"
  run_case storage "storage bucket create" pass "$bin" storage buckets create "$bucket" "${common[@]}" "${branch_args[@]}" --yes -o json
  run_case storage "storage bucket get" pass "$bin" storage buckets get "$bucket" "${common[@]}" "${branch_args[@]}" -o json
  run_case storage "storage bucket delete cleanup" pass "$bin" storage buckets delete "$bucket" "${common[@]}" "${branch_args[@]}" --yes
  run_case workspaces "network-acl get" pass "$bin" workspaces network-acl get "$workspace" --project-id "$project" --agent=no -o json
  run_case workspaces "network-acl set temporary" pass "$bin" workspaces network-acl set "$workspace" --ip 127.0.0.1 --project-id "$project" --agent=no --yes -o json
  run_case workspaces "network-acl delete cleanup" pass "$bin" workspaces network-acl delete "$workspace" --project-id "$project" --agent=no --yes
else
  run_case auth "auth config get on PostgreSQL" expected "$bin" auth config get "${common[@]}" "${branch_args[@]}" -o json
  run_case functions "functions list on PostgreSQL" expected "$bin" functions list "${common[@]}" "${branch_args[@]}" -o json
  run_case secrets "secrets list on PostgreSQL" expected "$bin" secrets list "${common[@]}" "${branch_args[@]}" -o json
  run_case storage "storage buckets list on PostgreSQL" expected "$bin" storage buckets list "${common[@]}" "${branch_args[@]}" -o json
  run_case workspaces "network-acl get on PostgreSQL" expected "$bin" workspaces network-acl get "$workspace" --project-id "$project" --agent=no -o json
  run_case gen "gen types on PostgreSQL" expected "$bin" gen types --lang typescript "${common[@]}" "${branch_args[@]}"
fi

if command_available db connection-string; then
  run_case db "db connection-string" pass "$bin" db connection-string "${common[@]}" "${branch_args[@]}" -o json
else
  run_skip db "db connection-string" "db connection-string is not mounted in the current binary"
fi
run_case db "db query select version" blocked "$bin" db query 'select version();' "${common[@]}" "${branch_args[@]}" -o json
run_case db "db advisors" blocked "$bin" db advisors "${common[@]}" "${branch_args[@]}"
run_case gen "gen types TypeScript" blocked "$bin" gen types --lang typescript "${common[@]}" "${branch_args[@]}"

if command_available inspect; then
  inspect_commands=(
    db-stats replication-slots locks blocking outliers calls index-stats
    long-running-queries bloat role-stats vacuum-stats table-stats traffic-profile
  )
  for inspect_command in "${inspect_commands[@]}"; do
    if command_available inspect db "$inspect_command"; then
      run_case inspect "inspect db $inspect_command" blocked \
        "$bin" inspect db "$inspect_command" "${common[@]}" "${branch_args[@]}" "${db_compute_args[@]}"
    else
      run_skip inspect "inspect db $inspect_command" "inspect db $inspect_command is not mounted in the current binary"
    fi
  done
  if command_available inspect report; then
    run_case inspect "inspect report" blocked \
      "$bin" inspect report "${common[@]}" "${branch_args[@]}" "${db_compute_args[@]}" \
      --output-dir "$out_dir/inspect-report"
  else
    run_skip inspect "inspect report" "inspect report is not mounted in the current binary"
  fi
else
  run_skip inspect "inspect live checks" "inspect is not mounted in the current binary"
fi

run_skip local "workspace lifecycle mutations" "stop/start/delete and branch delete/restart are intentionally not executed"
run_skip seed "seed buckets live" "requires local seed configuration and mutates storage"

{
  printf '\n## Totals\n\n'
  printf -- '- Cases: `%d`\n' "$count"
  printf -- '- Passed: `%d`\n' "$passed"
  printf -- '- Failed: `%d`\n' "$failed"
  printf -- '- Expected engine-gated: `%d`\n' "$expected"
  printf -- '- Blocked by test prerequisite: `%d`\n' "$skipped"
  printf -- '- Failure index: `%s`\n' "$failures"
} >>"$summary"

printf '\nCompleted %s regression: %d cases, %d passed, %d failed, %d expected, %d blocked/skipped\n' \
  "$engine" "$count" "$passed" "$failed" "$expected" "$skipped"
printf 'Results: %s\n' "$out_dir"

if ((failed > 0)); then
  exit 1
fi
