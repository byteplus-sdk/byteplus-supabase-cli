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

# 1. Create user with publishable key
output=$(curl -sS "$API_URL/auth/v1/signup" \
  -H "apikey: $PUBLISHABLE_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"aSecurePassword123"}' \
)
if [[ $(echo "$output" | jq -r '.user.role') != 'authenticated' ]]; then
  echo 'User sign up with publishable key should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 2. Delete user with secret key
user_id=$(echo "$output" | jq -r '.user.id')
output=$(curl -sS -X DELETE "$API_URL/auth/v1/admin/users/$user_id" \
  -H "apikey: $SECRET_KEY" \
  -H 'Content-Type: application/json' \
)
if [[ "$output" != '{}' ]]; then
  echo 'User deletion with secret key should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 3. Create user with legacy anon key
output=$(curl -sS "$API_URL/auth/v1/signup" \
  -H "Authorization: Bearer $ANON_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"aSecurePassword123"}' \
)
if [[ $(echo "$output" | jq -r '.user.role') != 'authenticated' ]]; then
  echo 'User sign up with legacy key should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 4. Delete user with legacy service role key
user_id=$(echo "$output" | jq -r '.user.id')
output=$(curl -sS -X DELETE "$API_URL/auth/v1/admin/users/$user_id" \
  -H "Authorization: Bearer $SERVICE_ROLE_KEY" \
  -H 'Content-Type: application/json' \
)
if [[ "$output" != '{}' ]]; then
  echo 'User deletion with legacy key should succeed.' >&2
  echo "$output" | jq
  exit 1
fi
