#!/bin/bash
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

set -eou pipefail

# 0. Create test table with RLS
# supabase --workdir tests migrations up

# 1. Create todo as service role
output=$(curl -sS "$API_URL/rest/v1/todos" \
  -H "apikey: $SECRET_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Prefer: return=representation' \
  -d '{"task": "New task", "done": false}' \
)
if [[ $(echo "$output" | jq -r 'length') != '1' ]]; then
  echo 'Creating todo as service role should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 2. Create todo as anon role should fail
output=$(curl -sS "$API_URL/rest/v1/todos" \
  -H "apikey: $PUBLISHABLE_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"task": "New task", "done": false}' \
)
if [[ $(echo "$output" | jq -r '.code') != '42501' ]]; then
  echo 'Creating todo as anon role should fail.' >&2
  echo "$output" | jq
  exit 1
fi

# 3. List todos as anon role
output=$(curl -sS -G "$API_URL/rest/v1/todos" \
  -H "apikey: $PUBLISHABLE_KEY" \
  -H 'Content-Type: application/json' \
)
if [[ $(echo "$output" | jq -r 'length') != '1' ]]; then
  echo 'Listing todos as anon role should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 4. Delete todo as anon role should fail
output=$(curl -sS -X DELETE "$API_URL/rest/v1/todos?id=eq.1" \
  -H "apikey: $PUBLISHABLE_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Prefer: return=representation' \
)
if [[ $(echo "$output" | jq -r 'length') != '0' ]]; then
  echo 'Deleting todo as anon role should fail.' >&2
  echo "$output" | jq
  exit 1
fi

# 5. Delete todo as authenticated role (custom jwt)
output=$(curl -sS -X DELETE "$API_URL/rest/v1/todos?id=not.eq.0" \
  -H "apikey: $PUBLISHABLE_KEY" \
  -H "Authorization: Bearer $SERVICE_ROLE_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Prefer: return=representation' \
)
if [[ $(echo "$output" | jq -r 'length') != '1' ]]; then
  echo 'Deleting todo as authenticated role should succeed.' >&2
  echo "$output" | jq
  exit 1
fi
