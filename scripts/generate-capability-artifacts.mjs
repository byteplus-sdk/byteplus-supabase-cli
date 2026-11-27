#!/usr/bin/env node
// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

import fs from "node:fs";
import path from "node:path";
import {fileURLToPath} from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const manifest = JSON.parse(fs.readFileSync(path.join(root, "capability-manifest.json"), "utf8"));
const capabilityDir = path.join(root, "skills", "byteplus-supabase", "references");
const commandDir = path.join(root, "scripts", "capability-regression");
fs.mkdirSync(commandDir, {recursive: true});

const shellQuote = (value) => `'${value.replaceAll("'", "'\"'\"'")}'`;
const rows = [...manifest.commands].sort((left, right) => left.path.localeCompare(right.path));

const planeLabels = {
  control: "Control plane",
  data: "Data plane",
  local: "Local",
};
const mutationLabels = {
  readonly: "Read-only",
  "write-capable": "Write-capable",
  reversible: "Reversible",
  destructive: "Destructive",
};
const resourceLabels = {
  required: "required",
  optional: "optional",
  none: "none",
};
const translate = (labels, value, field) => {
  const translated = labels[value];
  if (!translated) {
    throw new Error(`unknown ${field} value: ${value}`);
  }
  return translated;
};
const formatResources = (resources) => [
  `project=${translate(resourceLabels, resources.project, "resource requirement")}`,
  `workspace=${translate(resourceLabels, resources.workspace, "resource requirement")}`,
  `branch=${translate(resourceLabels, resources.branch, "resource requirement")}`,
  `compute=${translate(resourceLabels, resources.compute, "resource requirement")}`,
].join(", ");
const formatRow = (entry) => [
  `\`${entry.path}\``,
  entry.engines.join(", "),
  translate(planeLabels, entry.plane, "plane"),
  translate(mutationLabels, entry.mutation, "mutation"),
  formatResources(entry.resources),
  entry.requires_confirmation ? "Yes" : "No",
];
const commandGroups = new Map();
for (const entry of rows) {
  const group = entry.path.split(" ", 1)[0];
  const entries = commandGroups.get(group) ?? [];
  entries.push(entry);
  commandGroups.set(group, entries);
}

const markdown = [
  "# CLI Capability Matrix",
  "",
  "> This file is generated from `capability-manifest.json`. Do not edit it directly. Update the manifest and run `npm run capability:generate` instead.",
  "",
  "## How to Read This Matrix",
  "",
  "Use this matrix to identify each command's supported engine, execution plane, mutation risk, resource requirements, and confirmation behavior.",
  "",
  "| Field | Values | Description |",
  "| --- | --- | --- |",
  "| Execution plane | Control plane / Data plane / Local | Resource-management APIs, workspace or branch data services, or operations performed only on the local machine |",
  "| Mutation type | Read-only | Does not modify local or remote state |",
  "| Mutation type | Write-capable | May modify state but does not necessarily have a direct rollback operation |",
  "| Mutation type | Reversible | Modifies state and has a corresponding restore, undo, or inverse operation |",
  "| Mutation type | Destructive | May delete, stop, or irreversibly affect resources |",
  "| Resource requirement | required / optional / none | Whether the command needs project, workspace, branch, or compute identifiers |",
  "| Confirmation required | Yes / No | Whether the CLI requires confirmation before execution |",
  "",
  "## Command Matrix",
  "",
  ...[...commandGroups].flatMap(([group, entries]) => [
    `### \`${group}\``,
    "",
    "| Command | Engine | Execution Plane | Mutation Type | Resource Requirements | Confirmation Required |",
    "| --- | --- | --- | --- | --- | --- |",
    ...entries.map((entry) => `| ${formatRow(entry).join(" | ")} |`),
    "",
  ]),
].join("\n");
fs.writeFileSync(path.join(capabilityDir, "capability-matrix.md"), markdown);

const commands = rows.map((entry) => `\"$bin\" ${entry.path} --help`);
const regression = [
  "#!/usr/bin/env bash",
  "# Copyright (c) 2026 BytePlus Pte. Ltd.",
  "#",
  "# Permission is hereby granted, free of charge, to any person obtaining a copy",
  "# of this software and associated documentation files (the \"Software\"), to deal",
  "# in the Software without restriction, including without limitation the rights",
  "# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell",
  "# copies of the Software, and to permit persons to whom the Software is",
  "# furnished to do so, subject to the following conditions:",
  "#",
  "# The above copyright notice and this permission notice shall be included in all",
  "# copies or substantial portions of the Software.",
  "#",
  "# THE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR",
  "# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,",
  "# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE",
  "# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER",
  "# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,",
  "# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE",
  "# SOFTWARE.",
  "#",
  "# SPDX-License-Identifier: MIT",
  "",
  "set -euo pipefail",
  "bin=\"${BIN:-./dist/byteplus-supabase-cli}\"",
  "",
  "# Generated from capability-manifest.json. Help checks are safe and do not require credentials.",
  ...commands,
  "",
].join("\n");
fs.writeFileSync(path.join(commandDir, "help.sh"), regression);
fs.chmodSync(path.join(commandDir, "help.sh"), 0o755);

console.log(`generated ${rows.length} capability rows`);
