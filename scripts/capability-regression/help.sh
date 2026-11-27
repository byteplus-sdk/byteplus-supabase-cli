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

set -euo pipefail
bin="${BIN:-./dist/byteplus-supabase-cli}"

# Generated from capability-manifest.json. Help checks are safe and do not require credentials.
"$bin" ai-gateway --help
"$bin" ai-gateway api-keys --help
"$bin" ai-gateway api-keys list --help
"$bin" ai-gateway chat --help
"$bin" ai-gateway chat completions --help
"$bin" ai-gateway config --help
"$bin" ai-gateway init --help
"$bin" ai-gateway models --help
"$bin" ai-gateway models list --help
"$bin" ai-gateway quota --help
"$bin" ai-gateway quota get --help
"$bin" ai-gateway quota set-default --help
"$bin" ai-gateway quota users --help
"$bin" ai-gateway quota users get --help
"$bin" ai-gateway quota users list --help
"$bin" ai-gateway quota users set --help
"$bin" ai-gateway status --help
"$bin" ai-gateway test --help
"$bin" ai-gateway usage --help
"$bin" auth --help
"$bin" auth config --help
"$bin" auth config get --help
"$bin" auth config set --help
"$bin" auth hooks --help
"$bin" auth hooks get --help
"$bin" auth hooks set --help
"$bin" auth third-party --help
"$bin" auth third-party add --help
"$bin" auth third-party list --help
"$bin" auth third-party remove --help
"$bin" auth third-party sync --help
"$bin" branches --help
"$bin" branches children --help
"$bin" branches create --help
"$bin" branches delete --help
"$bin" branches get --help
"$bin" branches get-default --help
"$bin" branches list --help
"$bin" branches restart --help
"$bin" branches restorable --help
"$bin" branches restore --help
"$bin" branches restore-window --help
"$bin" branches set-default --help
"$bin" branches update --help
"$bin" branches update-studio-login --help
"$bin" completion --help
"$bin" completion bash --help
"$bin" completion fish --help
"$bin" completion powershell --help
"$bin" completion zsh --help
"$bin" computes --help
"$bin" computes get --help
"$bin" computes list --help
"$bin" computes update --help
"$bin" configure --help
"$bin" configure delete --help
"$bin" configure get --help
"$bin" configure list --help
"$bin" configure set --help
"$bin" db --help
"$bin" db accounts --help
"$bin" db accounts create --help
"$bin" db accounts delete --help
"$bin" db accounts list --help
"$bin" db accounts reset-password --help
"$bin" db advisors --help
"$bin" db api-config --help
"$bin" db api-config get --help
"$bin" db api-config set --help
"$bin" db connection-string --help
"$bin" db databases --help
"$bin" db databases create --help
"$bin" db databases delete --help
"$bin" db databases list --help
"$bin" db query --help
"$bin" endpoints --help
"$bin" endpoints list --help
"$bin" functions --help
"$bin" functions delete --help
"$bin" functions deploy --help
"$bin" functions download --help
"$bin" functions list --help
"$bin" functions new --help
"$bin" gen --help
"$bin" gen types --help
"$bin" init --help
"$bin" inspect --help
"$bin" inspect db --help
"$bin" inspect db bloat --help
"$bin" inspect db blocking --help
"$bin" inspect db cache-hit --help
"$bin" inspect db calls --help
"$bin" inspect db db-stats --help
"$bin" inspect db index-sizes --help
"$bin" inspect db index-stats --help
"$bin" inspect db index-usage --help
"$bin" inspect db locks --help
"$bin" inspect db long-running-queries --help
"$bin" inspect db outliers --help
"$bin" inspect db replication-slots --help
"$bin" inspect db role-configs --help
"$bin" inspect db role-connections --help
"$bin" inspect db role-stats --help
"$bin" inspect db seq-scans --help
"$bin" inspect db table-index-sizes --help
"$bin" inspect db table-record-counts --help
"$bin" inspect db table-sizes --help
"$bin" inspect db table-stats --help
"$bin" inspect db total-index-size --help
"$bin" inspect db total-table-sizes --help
"$bin" inspect db traffic-profile --help
"$bin" inspect db unused-indexes --help
"$bin" inspect db vacuum-stats --help
"$bin" inspect report --help
"$bin" login --help
"$bin" logout --help
"$bin" mcp --help
"$bin" mcp serve --help
"$bin" pages --help
"$bin" pages bind --help
"$bin" pages create --help
"$bin" pages deploy --help
"$bin" pages deployments --help
"$bin" pages deployments list --help
"$bin" pages get --help
"$bin" pages list --help
"$bin" pages publish --help
"$bin" pages sync --help
"$bin" pages unbind --help
"$bin" pages upload --help
"$bin" projects --help
"$bin" projects list --help
"$bin" projects search --help
"$bin" sandbox --help
"$bin" sandbox code --help
"$bin" sandbox code run --help
"$bin" sandbox connect --help
"$bin" sandbox create --help
"$bin" sandbox exec --help
"$bin" sandbox files --help
"$bin" sandbox files exists --help
"$bin" sandbox files info --help
"$bin" sandbox files list --help
"$bin" sandbox files mkdir --help
"$bin" sandbox files read --help
"$bin" sandbox files remove --help
"$bin" sandbox files rename --help
"$bin" sandbox files write --help
"$bin" sandbox health --help
"$bin" sandbox info --help
"$bin" sandbox kill --help
"$bin" sandbox list --help
"$bin" sandbox logs --help
"$bin" sandbox metrics --help
"$bin" sandbox port --help
"$bin" sandbox port url --help
"$bin" sandbox process --help
"$bin" sandbox process start --help
"$bin" sandbox quota --help
"$bin" sandbox quota get --help
"$bin" sandbox quota set --help
"$bin" sandbox quota users --help
"$bin" sandbox timeout --help
"$bin" secrets --help
"$bin" secrets list --help
"$bin" secrets set --help
"$bin" secrets unset --help
"$bin" seed --help
"$bin" seed buckets --help
"$bin" skills --help
"$bin" skills install --help
"$bin" skills status --help
"$bin" status --help
"$bin" storage --help
"$bin" storage buckets --help
"$bin" storage buckets create --help
"$bin" storage buckets delete --help
"$bin" storage buckets get --help
"$bin" storage buckets list --help
"$bin" storage buckets update --help
"$bin" storage cp --help
"$bin" storage ls --help
"$bin" storage mv --help
"$bin" storage rm --help
"$bin" templates --help
"$bin" templates list --help
"$bin" update --help
"$bin" workspaces --help
"$bin" workspaces api-keys --help
"$bin" workspaces compute-settings --help
"$bin" workspaces compute-settings get --help
"$bin" workspaces create --help
"$bin" workspaces delete --help
"$bin" workspaces deletion-protection --help
"$bin" workspaces deletion-protection get --help
"$bin" workspaces list --help
"$bin" workspaces network-acl --help
"$bin" workspaces network-acl delete --help
"$bin" workspaces network-acl get --help
"$bin" workspaces network-acl set --help
"$bin" workspaces operations --help
"$bin" workspaces overview --help
"$bin" workspaces rename --help
"$bin" workspaces start --help
"$bin" workspaces stop --help
"$bin" workspaces tags --help
"$bin" workspaces tags add --help
"$bin" workspaces tags list --help
"$bin" workspaces tags remove --help
"$bin" workspaces workspace-settings --help
"$bin" workspaces workspace-settings get --help
