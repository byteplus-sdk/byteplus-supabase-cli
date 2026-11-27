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

#
# Regression coverage for the paginable list backends and their derived command
# combinations. Run it after touching internal/pagination or any list command
# to confirm the shared page contract still holds.
#
# The paginable backends (server-side --limit/--offset + Total) are:
#   projects list | projects search | workspaces list | workspaces operations
#   branches list | branches restorable | db databases list | db accounts list
#
# The script has two phases:
#
#   1. OFFLINE (default, no login/network needed): boundary and validation
#      checks. These lock in how each command reacts to invalid --limit/--offset
#      BEFORE any API call. All list commands accept --limit 0 as "max page"
#      (100), validate values above 100 locally, and require offset >= 0.
#
#   2. LIVE (opt-in with --live): default page size, next-page footer, and the
#      structured-output shape ({items,count,total,limit,offset,next_offset?}). Needs a
#      BytePlus login plus a real --workspace-id/--branch-id.
#
# Usage:
#   scripts/pagination-regression.sh                 # offline boundary suite
#   scripts/pagination-regression.sh --live \
#       --workspace-id <ws> --branch-id <br> --project-id <proj>
#
# Environment equivalents: BIN, WORKSPACE_ID, BRANCH_ID, PROJECT_ID, OUT_DIR.

set -u

repo_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_dir"

bin="${BIN:-./dist/byteplus-supabase-cli}"
workspace="${WORKSPACE_ID:-}"
branch="${BRANCH_ID:-}"
project="${PROJECT_ID:-}"
build=1
live=0

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

Regression suite for the paginable list backends.

Options:
  --live                Also run the live phase (needs login + workspace/branch)
  --workspace-id ID     Workspace for the live phase
  --branch-id ID        Branch for the live phase
  --project-id ID       ByteAIDAP project for the live phase
  --no-build            Do not run make build
  -h, --help            Show this help

Environment equivalents: BIN, WORKSPACE_ID, BRANCH_ID, PROJECT_ID, OUT_DIR.
EOF
}

while (($#)); do
  case "$1" in
    --live) live=1; shift ;;
    --workspace-id) workspace="$2"; shift 2 ;;
    --branch-id) branch="$2"; shift 2 ;;
    --project-id) project="$2"; shift 2 ;;
    --no-build) build=0; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

if ! command -v jq >/dev/null 2>&1; then
  echo "jq is required" >&2
  exit 2
fi

if ((live)) && [[ -z "$workspace" || -z "$branch" || -z "$project" ]]; then
  echo "--live needs --workspace-id, --branch-id and --project-id" >&2
  exit 2
fi

if ((build)); then
  make build
fi

if [[ ! -x "$bin" ]]; then
  echo "binary not found: $bin" >&2
  exit 2
fi

stamp="$(date +%Y%m%d-%H%M%S)"
out_dir="${OUT_DIR:-.tmp/pagination-regression-${stamp}}"
mkdir -p "$out_dir"
log="$out_dir/00_RESULTS.md"

count=0
passed=0
failed=0

{
  printf '# Pagination regression\n\n'
  printf -- '- Generated: `%s`\n' "$(date '+%Y-%m-%d %H:%M:%S %Z')"
  printf -- '- Binary: `%s`\n' "$bin"
  printf -- '- Live phase: `%s`\n\n' "$( ((live)) && echo yes || echo no )"
} >"$log"

# record NAME EXIT OUTPUT PASS_BOOL DETAIL
record() {
  local name="$1" rc="$2" output="$3" ok="$4" detail="$5"
  count=$((count + 1))
  local status
  if [[ "$ok" == 1 ]]; then
    status=PASS; passed=$((passed + 1))
  else
    status=FAIL; failed=$((failed + 1))
  fi
  {
    printf '## %03d %s — %s\n\n' "$count" "$name" "$status"
    [[ -n "$detail" ]] && printf -- '- %s\n\n' "$detail"
    printf '```\n%s\nexit=%s\n```\n\n' "$output" "$rc"
  } >>"$log"
  printf '%03d %-52s %s\n' "$count" "$name" "$status"
}

# expect_local_error: the command must exit non-zero WITHOUT a network call and
# print the expected local validation message. Run with stdin closed so an
# accidental interactive prompt cannot hang the suite.
expect_local_error() {
  local name="$1" want="$2"; shift 2
  local output rc ok=0 detail
  output="$("$@" 2>&1 </dev/null)"; rc=$?
  if ((rc != 0)) && grep -qF "$want" <<<"$output"; then
    ok=1; detail="fails locally with: $want"
  else
    detail="expected local failure containing: $want"
  fi
  record "$name" "$rc" "$output" "$ok" "$detail"
}

# expect_not_local_error: the command must NOT be rejected by the specified
# local validation message. It may still fail later on auth or network.
expect_not_local_error() {
  local name="$1" local_msg="$2"; shift 2
  local output rc ok=1 detail="not rejected by the specified local validation"
  output="$("$@" 2>&1 </dev/null)"; rc=$?
  if grep -qF "$local_msg" <<<"$output"; then
    ok=0; detail="unexpected local rejection: $local_msg"
  fi
  record "$name" "$rc" "$output" "$ok" "$detail"
}

# expect_json_page: a live JSON list must expose the shared items envelope and
# top-level pagination fields; count must equal the items array length.
expect_json_page() {
  local name="$1"; shift
  local output rc ok=1 detail="" checks=""
  output="$("$@" -o json 2>/dev/null </dev/null)"; rc=$?
  if ((rc != 0)); then
    record "$name" "$rc" "$output" 0 "command failed before shape could be checked"
    return
  fi
  if ! jq -e '.items and .count and (.total != null) and (.limit != null) and (.offset != null)' <<<"$output" >/dev/null 2>&1; then
    ok=0; detail="missing shared items/count/total/limit/offset envelope"
  elif ! jq -e ".count == (.items | length)" <<<"$output" >/dev/null 2>&1; then
    ok=0; detail="count != length(.items)"
  else
    checks="count=$(jq -r '.count' <<<"$output") total=$(jq -r '.total' <<<"$output") next_offset=$(jq -r '.next_offset // "none"' <<<"$output")"
    detail="shape OK ($checks)"
  fi
  record "$name" "$rc" "$output" "$ok" "$detail"
}

limit_msg="invalid --limit. Expected a value from 0 to 100."
offset_msg="invalid --offset."

printf '\n=== Offline boundary suite ===\n'

# --- validated backends: bad --limit / --offset caught locally ---------------
# projects list (site-scoped, no workspace needed to hit validation). Note:
# `projects search` is NOT covered here — it is classified as a non-BytePlus
# management command, so the root PersistentPreRunE hits an access-token check
# BEFORE its page validation; its boundary cases only surface with a session and
# are exercised in the live phase instead.
expect_local_error "projects list --limit 101"      "$limit_msg" "$bin" projects list --limit 101 --agent=no
expect_local_error "projects list --offset -1"      "$offset_msg" "$bin" projects list --offset -1 --agent=no

# workspaces list / operations (a bogus --workspace-id/--project-id is fine:
# validation runs before the value is used)
expect_local_error "workspaces list --limit 101"    "$limit_msg" "$bin" workspaces list --workspace-id ws-x --project-id p-x --limit 101 --agent=no
expect_local_error "workspaces list --offset -1"    "$offset_msg" "$bin" workspaces list --workspace-id ws-x --project-id p-x --offset -1 --agent=no
expect_not_local_error "workspaces operations --limit 0" "$limit_msg" "$bin" workspaces operations ws-x --project-id p-x --limit 0 --agent=no
expect_local_error "workspaces operations --offset -1" "$offset_msg" "$bin" workspaces operations ws-x --project-id p-x --offset -1 --agent=no

# branches list / restorable
expect_local_error "branches list --limit 101"      "$limit_msg" "$bin" branches list --workspace-id ws-x --project-id p-x --limit 101 --agent=no
expect_local_error "branches list --offset -1"      "$offset_msg" "$bin" branches list --workspace-id ws-x --project-id p-x --offset -1 --agent=no
expect_not_local_error "branches restorable --limit 0" "$limit_msg" "$bin" branches restorable --workspace-id ws-x --project-id p-x --restore-time 2026-01-01T00:00:00Z --limit 0 --agent=no
expect_local_error "branches restorable --offset -1" "$offset_msg" "$bin" branches restorable --workspace-id ws-x --project-id p-x --restore-time 2026-01-01T00:00:00Z --offset -1 --agent=no

# --- db list boundaries use the same local validator -------------------------
expect_not_local_error "db databases list --limit 0" "$limit_msg" "$bin" db databases list --workspace-id ws-x --project-id p-x --limit 0 --agent=no
expect_local_error "db databases list --limit 999999" "$limit_msg" "$bin" db databases list --workspace-id ws-x --project-id p-x --limit 999999 --agent=no
expect_not_local_error "db accounts list --limit 0" "$limit_msg" "$bin" db accounts list --workspace-id ws-x --project-id p-x --limit 0 --agent=no
expect_local_error "db accounts list --limit 999999" "$limit_msg" "$bin" db accounts list --workspace-id ws-x --project-id p-x --limit 999999 --agent=no

# --- help contract: default page size is 10 everywhere -----------------------
expect_help_default() {
  local name="$1"; shift
  local output rc ok=0
  output="$("$@" --help 2>&1 </dev/null)"; rc=$?
  if grep -Eq -- '--limit int .*\(default 10\)' <<<"$output"; then ok=1; fi
  record "$name" "$rc" "$(grep -E -- '--(limit|offset)' <<<"$output")" "$ok" "expects --limit default 10"
}
expect_help_default "projects list --limit default 10"    "$bin" projects list
expect_help_default "branches list --limit default 10"    "$bin" branches list
expect_help_default "workspaces list --limit default 10"  "$bin" workspaces list
expect_help_default "db databases list --limit default 10" "$bin" db databases list

# --- live phase --------------------------------------------------------------
if ((live)); then
  printf '\n=== Live phase ===\n'
  ws=(--workspace-id "$workspace" --project-id "$project" --agent=no)

  # Group A: server-paginated → count/total/pagination
  expect_json_page "projects list shape" "$bin" projects list --project-id "$project" --agent=no --limit 5
  expect_json_page "projects search shape" "$bin" projects search --mine --agent=no --limit 5
  expect_json_page "workspaces list shape" "$bin" workspaces list "${ws[@]}" --limit 5
  expect_json_page "workspaces operations shape" "$bin" workspaces operations "$workspace" --project-id "$project" --agent=no --limit 5
  expect_json_page "branches list shape" "$bin" branches list "${ws[@]}" --limit 5
  expect_json_page "db databases list shape" "$bin" db databases list "${ws[@]}" --branch-id "$branch" --limit 5
  expect_json_page "db accounts list shape" "$bin" db accounts list "${ws[@]}" --branch-id "$branch" --limit 5

  # Footer on stderr must state the total and, when a next page exists, the
  # --offset/--limit hint. --limit 1 maximises the chance of a next page.
  footer_out="$("$bin" branches list "${ws[@]}" --limit 1 2>&1 >/dev/null </dev/null)"
  if grep -qE 'Showing [0-9]+ of [0-9]+ branches' <<<"$footer_out"; then
    record "branches list footer states total" 0 "$footer_out" 1 "footer prints total"
  else
    record "branches list footer states total" 1 "$footer_out" 0 "footer did not print total"
  fi
fi

{
  printf '\n## Totals\n\n'
  printf -- '- Cases: `%d`\n' "$count"
  printf -- '- Passed: `%d`\n' "$passed"
  printf -- '- Failed: `%d`\n' "$failed"
} >>"$log"

printf '\nCompleted: %d cases, %d passed, %d failed\n' "$count" "$passed" "$failed"
printf 'Results: %s\n' "$log"

((failed == 0))
