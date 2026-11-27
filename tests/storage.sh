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

# 1. Create test bucket as service role
output=$(curl -sS "$API_URL/storage/v1/bucket" \
  -H "apikey: $SECRET_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"name":"test"}' \
)
if [[ $(echo "$output" | jq -r '.name') != 'test' ]]; then
  echo 'Creating storage bucket as service role should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 2. Create test bucket as service role (legacy key)
output=$(curl -sS -X DELETE "$API_URL/storage/v1/bucket/test" \
  -H "apikey: $SERVICE_ROLE_KEY" \
  -H 'Content-Type: application/json' \
)
if [[ $(echo "$output" | jq -r '.message') != 'Successfully deleted' ]]; then
  echo 'Deleting storage bucket as service role should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 3. Unauthenticated requests are rejected
output=$(curl -sS "$API_URL/storage/v1/bucket" \
  -H 'Content-Type: application/json' \
  -d '{"name":"test"}' \
)
if [[ $(echo "$output" | jq -r '.error') != 'Unauthorized' ]]; then
  echo 'Unauthenticated requests should be rejected.' >&2
  echo "$output" | jq
  exit 1
fi
