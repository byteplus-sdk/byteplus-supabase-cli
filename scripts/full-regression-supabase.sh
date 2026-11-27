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

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

export SCRIPT_NAME="scripts/full-regression-supabase.sh"
export ENGINE="${ENGINE:-Supabase}"
export PROJECT_ID="${PROJECT_ID:-aidap_gongna}"
export WORKSPACE_ID="${WORKSPACE_ID:-savvy-sedge-c748561d}"
export BRANCH_ID="${BRANCH_ID:-br-loyal-carp-e4965782}"
export DB_COMPUTE_ID="${DB_COMPUTE_ID:-cp-jolly-surf-79b23184}"
export SUPABASE_COMPUTE_ID="${SUPABASE_COMPUTE_ID:-svc-magic-rain-097d9c85}"

exec "$script_dir/full-regression-common.sh" "$@"
