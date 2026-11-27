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
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const INSTALLER = path.join(ROOT, "bin", "install.js");

function fixture() {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), "byted-supabase-global-install-"));
  const fakeBin = path.join(home, "fake-bin");
  const prefix = path.join(home, "npm-global");
  const log = path.join(home, "calls.log");
  fs.mkdirSync(fakeBin, { recursive: true });

  fs.writeFileSync(
    path.join(fakeBin, "npm"),
    `#!/bin/sh
echo "npm $*" >> "$INSTALL_TEST_LOG"
pwd >> "$INSTALL_TEST_LOG.pwd"
if [ "$1" = "prefix" ]; then
  printf '%s\\n' "$INSTALL_TEST_PREFIX"
  exit 0
fi
mkdir -p "$INSTALL_TEST_PREFIX/bin"
printf '#!/bin/sh\\necho "cli $*" >> "$INSTALL_TEST_LOG"\\nexit 0\\n' > "$INSTALL_TEST_PREFIX/bin/byteplus-supabase-cli"
chmod +x "$INSTALL_TEST_PREFIX/bin/byteplus-supabase-cli"
exit "\${INSTALL_TEST_NPM_STATUS:-0}"
`,
    { mode: 0o755 }
  );
  fs.writeFileSync(
    path.join(fakeBin, "npx"),
    `#!/bin/sh
echo "npx $*" >> "$INSTALL_TEST_LOG"
exit "\${INSTALL_TEST_NPX_STATUS:-0}"
`,
    { mode: 0o755 }
  );

  return {
    home,
    prefix,
    log,
    env: {
      ...process.env,
      HOME: home,
      PATH: `${fakeBin}${path.delimiter}${process.env.PATH}`,
      INSTALL_TEST_LOG: log,
      INSTALL_TEST_PREFIX: prefix,
    },
  };
}

function calls(f) {
  return fs.readFileSync(f.log, "utf8").trim().split("\n");
}

test("installer uses npm default global prefix and installs the standalone Skill", () => {
  const f = fixture();
  fs.writeFileSync(path.join(f.home, ".npmrc"), "prefix=/project-specific-prefix\n");
  const result = spawnSync(process.execPath, [INSTALLER], {
    env: f.env,
    encoding: "utf8",
    cwd: f.home,
  });

  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(calls(f), [
    "npm install -g @byteplus-supabase/cli@latest",
    "npm prefix -g",
    "cli __warm-cache",
  ]);
  const npmCwds = fs.readFileSync(`${f.log}.pwd`, "utf8").trim().split("\n");
  assert.equal(npmCwds.length, 2);
  for (const cwd of npmCwds) {
    assert.equal(fs.realpathSync(cwd), fs.realpathSync(os.tmpdir()));
  }
  assert.equal(fs.existsSync(path.join(f.home, ".byteplus-supabase-cli")), false);
  assert.equal(fs.existsSync(path.join(f.home, ".agents", "skills", "byteplus-supabase", "SKILL.md")), true);
  assert.equal(fs.existsSync(path.join(f.home, ".byteplus-supabase", "config", "skills-state.json")), false);
  assert.equal(fs.existsSync(path.join(f.home, ".zshrc")), false);
  assert.doesNotMatch(result.stderr, /--prefix/);
  assert.doesNotMatch(result.stderr, /PATH.*added|PATH.*modified/);
});

test("installer preserves existing Skills without invoking external cleanup", () => {
  const f = fixture();
  const existingSkill = path.join(f.home, ".agents", "skills", "byteplus-supabase", "SKILL.md");
  const otherSkill = path.join(f.home, ".agents", "skills", "bytedcloud-supabase", "SKILL.md");
  for (const skill of [existingSkill, otherSkill]) {
    fs.mkdirSync(path.dirname(skill), { recursive: true });
    fs.writeFileSync(skill, "existing Skill");
  }
  const result = spawnSync(process.execPath, [INSTALLER], {
    env: { ...f.env, INSTALL_TEST_NPX_STATUS: "1" },
    encoding: "utf8",
    cwd: f.home,
  });

  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(existingSkill, "utf8"), "existing Skill");
  assert.equal(fs.readFileSync(otherSkill, "utf8"), "existing Skill");
  assert.ok(calls(f).every(call => !call.startsWith("npx ")));
  assert.doesNotMatch(result.stderr, /bytedcloud|cleanup skipped|SKILLS_NO_MATCHING_SKILLS/);
});

test("uninstaller requires confirmation and removes CLI data and legacy cache", () => {
  const f = fixture();
  fs.mkdirSync(path.join(f.home, ".byteplus-supabase", "cache", "native"), { recursive: true });
  fs.mkdirSync(path.join(f.home, ".byteplus-supabase-cli", "0.1.0"), { recursive: true });
  fs.mkdirSync(path.join(f.home, ".agents", "skills", "byteplus-supabase"), { recursive: true });
  const otherSkill = path.join(f.home, ".agents", "skills", "bytedcloud-supabase");
  fs.mkdirSync(otherSkill, { recursive: true });
  const result = spawnSync(process.execPath, [INSTALLER, "uninstall", "--yes"], {
    env: f.env,
    encoding: "utf8",
  });
  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.existsSync(path.join(f.home, ".byteplus-supabase")), false);
  assert.equal(fs.existsSync(path.join(f.home, ".byteplus-supabase-cli")), false);
  assert.equal(fs.existsSync(path.join(f.home, ".agents", "skills", "byteplus-supabase")), false);
  assert.equal(fs.existsSync(otherSkill), true);
});

test("uninstaller still removes local data when npm uninstall fails", () => {
  const f = fixture();
  fs.mkdirSync(path.join(f.home, ".byteplus-supabase", "cache", "native"), { recursive: true });
  fs.mkdirSync(path.join(f.home, ".byteplus-supabase-cli", "0.1.0"), { recursive: true });
  fs.mkdirSync(path.join(f.home, ".agents", "skills", "byteplus-supabase"), { recursive: true });
  const result = spawnSync(process.execPath, [INSTALLER, "uninstall", "--yes"], {
    env: { ...f.env, INSTALL_TEST_NPM_STATUS: "1" },
    encoding: "utf8",
  });
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stderr, /Global npm uninstall did not complete/);
  assert.equal(fs.existsSync(path.join(f.home, ".byteplus-supabase")), false);
  assert.equal(fs.existsSync(path.join(f.home, ".byteplus-supabase-cli")), false);
  assert.equal(fs.existsSync(path.join(f.home, ".agents", "skills", "byteplus-supabase")), false);
});
