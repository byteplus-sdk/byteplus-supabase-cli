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

import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const checkOnly = process.argv.includes("--check");
const copyright = "Copyright (c) 2026 BytePlus Pte. Ltd.";
const grant = "Permission is hereby granted, free of charge";
const licenseLines = [
  copyright,
  "",
  'Permission is hereby granted, free of charge, to any person obtaining a copy',
  'of this software and associated documentation files (the "Software"), to deal',
  "in the Software without restriction, including without limitation the rights",
  "to use, copy, modify, merge, publish, distribute, sublicense, and/or sell",
  "copies of the Software, and to permit persons to whom the Software is",
  "furnished to do so, subject to the following conditions:",
  "",
  "The above copyright notice and this permission notice shall be included in all",
  "copies or substantial portions of the Software.",
  "",
  'THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR',
  "IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,",
  "FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE",
  "AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER",
  "LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,",
  "OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE",
  "SOFTWARE.",
  "",
  "SPDX-License-Identifier: MIT",
];

const slashExtensions = new Set([".go", ".js", ".mjs", ".ts"]);
const hashExtensions = new Set([
  ".py",
  ".sh",
  ".toml",
  ".yaml",
  ".yml",
  ".exs",
  ".template",
  ".txt",
]);
const excludedExtensions = new Set([
  ".crt",
  ".diff",
  ".form",
  ".json",
  ".key",
  ".mod",
  ".sum",
]);
const excludedNames = new Set(["LICENSE", "NOTICE"]);
const excludedPayloads = new Set([
  "pkg/config/templates/Dockerfile",
  "pkg/config/templates/config.toml",
]);

function commentStyle(file) {
  const extension = path.extname(file);
  const name = path.basename(file);
  if (file.split(path.sep).includes("testdata")) return null;
  if (excludedPayloads.has(file)) return null;
  if (excludedNames.has(name) || excludedExtensions.has(extension)) return null;
  if (slashExtensions.has(extension)) return "slash";
  if (hashExtensions.has(extension)) return "hash";
  if (extension === ".sql") return "sql";
  if (extension === ".md") return "markdown";
  if (extension === ".xml") return "xml";
  if (
    name === "Makefile" ||
    name === "Dockerfile" ||
    name === ".gitignore" ||
    name === ".npmrc"
  ) {
    return "hash";
  }
  return null;
}

function renderHeader(style) {
  if (style === "markdown" || style === "xml") {
    return `<!--\n${licenseLines.map((line) => (line ? `  ${line}` : "")).join("\n")}\n-->`;
  }
  const prefix = style === "slash" ? "//" : style === "sql" ? "--" : "#";
  return licenseLines.map((line) => (line ? `${prefix} ${line}` : prefix)).join("\n");
}

function insertionOffset(file, content, style) {
  if (content.startsWith("#!")) {
    const newline = content.indexOf("\n");
    return newline === -1 ? content.length : newline + 1;
  }
  if (style === "markdown" && content.startsWith("---\n")) {
    const end = content.indexOf("\n---\n", 4);
    if (end !== -1) return end + 5;
  }
  if (style === "xml" && content.startsWith("<?xml")) {
    const end = content.indexOf("?>");
    if (end !== -1) return end + 2 + (content[end + 2] === "\n" ? 1 : 0);
  }
  return 0;
}

function addHeader(file, content, style) {
  const offset = insertionOffset(file, content, style);
  const header = renderHeader(style);
  const before = content.slice(0, offset);
  let after = content.slice(offset);

  const prefix = style === "slash" ? "//" : style === "sql" ? "--" : "#";
  if (style !== "markdown" && style !== "xml") {
    const shortHeader = `${prefix} ${copyright}\n${prefix} SPDX-License-Identifier: MIT\n`;
    const leadingWhitespace = after.match(/^\n*/)?.[0] ?? "";
    const candidate = after.slice(leadingWhitespace.length);
    if (candidate.startsWith(shortHeader)) {
      after = leadingWhitespace + candidate.slice(shortHeader.length);
    } else {
      const upstreamPrefix = `${prefix} Copyright (c) 2021 Supabase, Inc. and contributors\n`;
      if (candidate.startsWith(upstreamPrefix + shortHeader)) {
        after =
          leadingWhitespace +
          upstreamPrefix +
          candidate.slice((upstreamPrefix + shortHeader).length);
      }
    }
  }

  if (content.includes(grant) && content.includes(copyright)) {
    const shortHeader = `${prefix} ${copyright}\n${prefix} SPDX-License-Identifier: MIT\n`;
    const fullHeader = `${header}\n`;
    let normalized = before + after;
    const fullHeaderOffset = normalized.indexOf(fullHeader);
    if (fullHeaderOffset !== -1) {
      const tailOffset = fullHeaderOffset + fullHeader.length;
      normalized =
        normalized.slice(0, tailOffset) +
        normalized.slice(tailOffset).replace(`\n${shortHeader}`, "");
    }
    return normalized;
  }

  const separator = before === "" || before.endsWith("\n") ? "" : "\n";
  const body = after.replace(/^\n+/, "");
  return body === ""
    ? `${before}${separator}${header}\n`
    : `${before}${separator}${header}\n\n${body}`;
}

function removeHeader(file, content) {
  if (!content.includes(grant) || !content.includes(copyright)) return content;
  const styles = ["slash", "hash", "sql", "markdown", "xml"];
  for (const style of styles) {
    const header = renderHeader(style);
    const offset = insertionOffset(file, content, style);
    const before = content.slice(0, offset);
    const after = content.slice(offset);
    if (!after.startsWith(header)) continue;
    return before + after.slice(header.length).replace(/^\n{1,2}/, "");
  }
  return content;
}

const trackedFiles = execFileSync(
  "git",
  ["ls-files", "--cached", "--others", "--exclude-standard", "-z"],
  { encoding: "utf8" },
)
  .split("\0")
  .filter(Boolean);
const missing = [];
const changed = [];
const unsupported = [];

for (const file of trackedFiles) {
  const style = commentStyle(file);
  if (style === null) {
    unsupported.push(file);
    if (file.split(path.sep).includes("testdata") || excludedPayloads.has(file)) {
      const content = fs.readFileSync(file, "utf8");
      const updated = removeHeader(file, content);
      if (updated !== content && !checkOnly) {
        fs.writeFileSync(file, updated);
        changed.push(file);
      }
    }
    continue;
  }
  const content = fs.readFileSync(file, "utf8");
  const updated = addHeader(file, content, style);
  if (updated === content) continue;
  missing.push(file);
  if (!checkOnly) {
    fs.writeFileSync(file, updated);
    changed.push(file);
  }
}

if (checkOnly && missing.length > 0) {
  console.error("Files missing the full BytePlus MIT license header:");
  for (const file of missing) console.error(`  ${file}`);
  process.exitCode = 1;
} else if (checkOnly) {
  console.log(`License headers verified in ${trackedFiles.length - unsupported.length} files.`);
} else {
  console.log(`Updated ${changed.length} files; skipped ${unsupported.length} unsupported files.`);
}
