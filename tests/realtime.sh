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

# 1. Join realtime with legacy key
output=$(echo '{"topic":"realtime:room1","ref":1,"event":"phx_join","payload":{"config":{"broadcast":{"ack":true},"presence":{"enabled":true},"private":false}}}' |\
  websocat "ws://127.0.0.1:54321/realtime/v1/websocket?apikey=$ANON_KEY&vsn=1.0.0" \
)
if [[ $(echo "$output" | jq -r '.payload.status') != 'ok' ]]; then
  echo 'Joining realtime with legacy key should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

# 2. Join realtime with publishable key
output=$(echo '{"topic":"realtime:room1","ref":1,"event":"phx_join","payload":{"config":{"broadcast":{"ack":true},"presence":{"enabled":true},"private":false}}}' |\
  websocat "ws://127.0.0.1:54321/realtime/v1/websocket?apikey=$PUBLISHABLE_KEY&vsn=1.0.0" \
)
if [[ $(echo "$output" | jq -r '.payload.status') != 'ok' ]]; then
  echo 'Joining realtime as anon should succeed.' >&2
  echo "$output" | jq
  exit 1
fi

## 3. Broadcast with secret key
curl -sSf "$API_URL/realtime/v1/api/broadcast" \
  -H "apikey: $SECRET_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"topic":"room1","event":"my_event","payload":{"foo":"bar"},"private":true}]}'
