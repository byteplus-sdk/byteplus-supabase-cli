#!/bin/sh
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

set -eu

if [ "${SUPABASE_SSL_DEBUG:-}" = "true" ]; then
    [ -n "${SOURCE:-}" ] && source_set=true || source_set=false
    [ -n "${TARGET:-}" ] && target_set=true || target_set=false
    echo "[ssl-debug] migra.sh uname=$(uname -a)" >&2
    echo "[ssl-debug] migra.sh source_set=$source_set target_set=$target_set schemas=$*" >&2
fi

# migra doesn't shutdown gracefully, so kill it ourselves
trap 'kill -9 %1' TERM

run_migra() {
    # additional flags for diffing extensions
    [ "$schema" = "extensions" ] && set -- --create-extensions-only --ignore-extension-versions "$@"
    migra --with-privileges --unsafe --schema="$schema" "$@"
}

# accepts command line args as a list of schema to generate
for schema in "$@"; do
    # migra exits 2 when differences are found
    run_migra "$SOURCE" "$TARGET" || status=$?
    if [ "${SUPABASE_SSL_DEBUG:-}" = "true" ]; then
        echo "[ssl-debug] migra.sh schema=$schema exit_status=${status:-0}" >&2
    fi
    if [ ${status:-2} -ne 2 ]; then
        exit $status
    fi
done
