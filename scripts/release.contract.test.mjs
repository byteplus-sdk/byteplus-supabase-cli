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

import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const packageName = "@byteplus-supabase/cli";

test("release contract uses main and the canonical npm package", () => {
  const release = fs.readFileSync(path.join(root, "scripts/release.mjs"), "utf8");
  const pkg = JSON.parse(fs.readFileSync(path.join(root, "package.json"), "utf8"));
  const workflow = fs.readFileSync(path.join(root, ".github/workflows/release.yml"), "utf8");

  assert.equal(pkg.name, packageName);
  assert.equal(pkg.publishConfig.registry, "https://registry.npmjs.org/");
  assert.match(release, /const REGISTRY = "https:\/\/registry\.npmjs\.org\/"/);
  assert.match(release, /delete process\.env\.NPM_REGISTRY/);
  assert.doesNotMatch(release, /REGISTRY\s*=\s*process\.env\.NPM_REGISTRY/);
  assert.match(release, /RELEASE_BRANCH\s*=\s*process\.env\.RELEASE_BRANCH\s*\|\|\s*"main"/);
  assert.match(workflow, /RELEASE_BRANCH:\s*main/);
  assert.doesNotMatch(release, /@bytedance-supabase\/cli/);
  assert.match(release, /byteplus-supabase-cli/);
  assert.doesNotMatch(workflow, /BINARY:\s+byted-supabase-cli\b/);
  assert.match(workflow, /BINARY:\s+byteplus-supabase-cli\b/);
});

test("release dry-run reaches tag validation on main without publishing", () => {
  const branch = spawnSync("git", ["rev-parse", "--abbrev-ref", "HEAD"], {
    cwd: root,
    encoding: "utf8",
  }).stdout.trim();
  const result = spawnSync(process.execPath, [path.join(root, "scripts/release.mjs"), "--dry-run"], {
    cwd: root,
    env: {...process.env, RELEASE_BRANCH: branch},
    encoding: "utf8",
  });
  const output = `${result.stdout}\n${result.stderr}`;

  assert.notEqual(result.status, 0);
  assert.doesNotMatch(output, /Releases must run on 'master'/);
  assert.match(output, /HEAD has no semver tag|HEAD has multiple semver tags|Working tree is not clean/);
  assert.doesNotMatch(output, /npm publish/);
});

test("release dry-run builds a tagged clean main checkout", {timeout: 180_000}, () => {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), "byteplus-release-dry-run-"));
  const checkout = path.join(temp, "checkout");
  const fakeBin = path.join(temp, "bin");
  const publishLog = path.join(temp, "publish.log");
  const tag = "v0.0.1";

  try {
    const clone = spawnSync("git", ["clone", "--no-local", root, checkout], {
      encoding: "utf8",
    });
    assert.equal(clone.status, 0, `${clone.stdout}\n${clone.stderr}`);
    for (const args of [
      ["checkout", "-b", "main", "HEAD"],
      ["tag", tag],
    ]) {
      const result = spawnSync("git", args, {cwd: checkout, encoding: "utf8"});
      assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
    }

    fs.mkdirSync(fakeBin, {recursive: true});
    const fakeNpm = process.platform === "win32" ? "npm.cmd" : "npm";
    const fakeNpmPath = path.join(fakeBin, fakeNpm);
    if (process.platform === "win32") {
      fs.writeFileSync(fakeNpmPath, `@echo off\r\necho %*>>"${publishLog}"\r\nexit /b 0\r\n`);
    } else {
      fs.writeFileSync(
        fakeNpmPath,
        `#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"${publishLog}\"\ncase \"$1\" in\n  view) exit 1 ;;\n  publish) exit 0 ;;\nesac\nexit 0\n`,
      );
      fs.chmodSync(fakeNpmPath, 0o755);
    }

    const result = spawnSync(process.execPath, ["scripts/release.mjs", "--dry-run"], {
      cwd: checkout,
      env: {
        ...process.env,
        PATH: `${fakeBin}${path.delimiter}${process.env.PATH || ""}`,
        RELEASE_BRANCH: "main",
      },
      encoding: "utf8",
    });
    const output = `${result.stdout}\n${result.stderr}`;
    assert.equal(result.status, 0, output);
    assert.match(output, /Dry-run complete/);
    const publishes = fs.readFileSync(publishLog, "utf8").split("\n").filter(Boolean);
    assert.equal(publishes.filter((line) => line.startsWith("publish --dry-run")).length, 7);
    assert.equal(spawnSync("git", ["status", "--porcelain"], {cwd: checkout, encoding: "utf8"}).stdout, "");
  } finally {
    fs.rmSync(temp, {recursive: true, force: true});
  }
});

test("tracked user-facing files use the canonical npm package", () => {
  const files = [
    "README.md",
    "README.zh-CN.md",
    "skills/byteplus-supabase/SKILL.md",
  ];
  for (const file of files) {
    const content = fs.readFileSync(path.join(root, file), "utf8");
    assert.doesNotMatch(content, /@bytedance-supabase\/cli/, file);
    assert.match(content, /@byteplus-supabase\/cli/, file);
  }
});

test("user-facing authentication contract uses Console OAuth and not legacy site flows", () => {
  const files = [
    "README.md",
    "README.zh-CN.md",
    "docs/supabase/login.md",
    "skills/byteplus-supabase/SKILL.md",
    "skills/byteplus-supabase/references/tool-reference.md",
    "skills/byteplus-supabase/references/iam-permission-guide.md",
  ];
  for (const file of files) {
    const content = fs.readFileSync(path.join(root, file), "utf8");
    assert.doesNotMatch(content, /(?:^|[\s`])login --site\b|宿主 JWT 优先|宿主刷新 JWT/, file);
  }
  const login = fs.readFileSync(path.join(root, "cmd/login.go"), "utf8");
  assert.match(login, /BytePlus Console using OAuth 2\.0 \+ PKCE/);
  assert.doesNotMatch(login, /site/);
});
