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
const LAUNCHER = path.join(ROOT, "bin", "cli.js");

function writeExecutable(file, content) {
  fs.writeFileSync(file, content, { mode: 0o755 });
}

function calls(log) {
  return fs.existsSync(log) ? fs.readFileSync(log, "utf8").trim().split("\n") : [];
}

// ---- self-heal (missing native binary repaired via `npm install`) -----------

const PLATFORM_PKG = `@byteplus-supabase/cli-${process.platform}-${process.arch}`;

// A fake `npm` that mimics `install -g <pkg> --prefix <dir>` by materializing the
// platform package's binary under the prefix (POSIX `lib/node_modules` layout),
// so the launcher's self-heal can find and exec it. Redirects the cache HOME so
// the real ~/.byteplus-supabase cache is never touched.
function healFixture() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "byted-supabase-heal-"));
  const fakeBin = path.join(dir, "fake-bin");
  const home = path.join(dir, "home");
  const log = path.join(dir, "npm-calls.log");
  const pkg = path.join(dir, "pkg");
  fs.mkdirSync(fakeBin, { recursive: true });
  fs.mkdirSync(home, { recursive: true });
  fs.mkdirSync(path.join(pkg, "bin"), { recursive: true });
  fs.copyFileSync(LAUNCHER, path.join(pkg, "bin", "cli.js"));
  fs.copyFileSync(path.join(ROOT, "package.json"), path.join(pkg, "package.json"));

  writeExecutable(
    path.join(fakeBin, "npm"),
    `#!/bin/sh
echo "npm $*" >> "$HEAL_TEST_LOG"
prefix=""
pkgspec=""
while [ $# -gt 0 ]; do
  case "$1" in
    --prefix) prefix="$2"; shift 2 ;;
    @byteplus-supabase/*) pkgspec="$1"; shift ;;
    *) shift ;;
  esac
done
[ -n "$prefix" ] && [ -n "$pkgspec" ] || exit 1
[ "\${HEAL_TEST_NPM_STATUS:-0}" = "0" ] || exit "$HEAL_TEST_NPM_STATUS"
target_platform="${process.platform === "win32" ? "windows" : process.platform}"
target_arch="${process.arch === "x64" ? "amd64" : "arm64"}"
dest="$prefix/lib/node_modules/\${pkgspec%@*}/npm-bin/$target_platform-$target_arch"
mkdir -p "$dest"
printf '#!/bin/sh\\necho "NATIVE-RAN $*"\\n' > "$dest/byteplus-supabase-cli"
chmod +x "$dest/byteplus-supabase-cli"
exit 0
`
  );

  return {
    cli: path.join(pkg, "bin", "cli.js"),
    home,
    log,
    env: {
      ...process.env,
      PATH: `${fakeBin}:${process.env.PATH}`,
      HOME: home,
      HEAL_TEST_LOG: log,
    },
  };
}

test("launcher self-heals a missing native binary via npm install", { skip: process.platform === "win32" }, () => {
  const f = healFixture();
  const result = spawnSync(process.execPath, [f.cli, "help"], { env: f.env, encoding: "utf8" });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /NATIVE-RAN help/); // execed the healed binary, forwarding args
  const log = calls(f.log);
  assert.equal(log.length, 1, `expected exactly one npm call, got:\n${log.join("\n")}`);
  assert.match(log[0], /^npm install -g @byteplus-supabase\/cli-\S+ --prefix \S+ --os=\S+ --cpu=\S+/);
});

test("source launcher prefers the repo dist binary without npm download", { skip: process.platform === "win32" }, () => {
  const f = healFixture();
  const dist = path.join(path.dirname(path.dirname(f.cli)), "dist", "byteplus-supabase-cli");
  fs.mkdirSync(path.dirname(dist), { recursive: true });
  writeExecutable(dist, `#!/bin/sh\necho "SOURCE-DIST-RAN $*"\n`);

  const result = spawnSync(process.execPath, [f.cli, "help"], { env: f.env, encoding: "utf8" });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /SOURCE-DIST-RAN help/);
  assert.deepEqual(calls(f.log), []);
});

test("launcher self-heal is disabled by BYTED_SUPABASE_CLI_NO_AUTO_DOWNLOAD", { skip: process.platform === "win32" }, () => {
  const f = healFixture();
  const result = spawnSync(process.execPath, [f.cli, "help"], {
    env: { ...f.env, BYTED_SUPABASE_CLI_NO_AUTO_DOWNLOAD: "1" },
    encoding: "utf8",
  });

  assert.equal(result.status, 1);
  assert.deepEqual(calls(f.log), []); // npm never invoked
  assert.match(result.stderr, /Could not find or install the native binary/);
});

test("launcher reuses a cached native binary without invoking npm", { skip: process.platform === "win32" }, () => {
  const f = healFixture();
  const version = JSON.parse(fs.readFileSync(path.join(ROOT, "package.json"), "utf8")).version;
  const dest = cachedBinaryPath(f.home, version);
  fs.mkdirSync(path.dirname(dest), { recursive: true });
  writeExecutable(dest, `#!/bin/sh\necho "CACHED-RAN $*"\n`);

  const result = spawnSync(process.execPath, [f.cli, "version"], { env: f.env, encoding: "utf8" });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /CACHED-RAN version/);
  assert.deepEqual(calls(f.log), []); // cache hit → npm not called
});

// ---- proactive cache warming (no scanning, no reactive download) ------------

// A staged "installed package": a copy of the real launcher with its own sibling
// optional dependency, so require.resolve succeeds (as it would in a healthy
// install). A fake `npm` on PATH lets us assert it is NOT invoked. HOME is
// redirected so the real ~/.byteplus-supabase cache is untouched.
function stagedFixture(version, nativeEcho) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "byted-supabase-staged-"));
  const fakeBin = path.join(dir, "fake-bin");
  const home = path.join(dir, "home");
  const log = path.join(dir, "npm-calls.log");
  const pkg = path.join(dir, "pkg");
  fs.mkdirSync(fakeBin, { recursive: true });
  fs.mkdirSync(home, { recursive: true });
  writeExecutable(path.join(fakeBin, "npm"), `#!/bin/sh\necho "npm $*" >> "$HEAL_TEST_LOG"\nexit 0\n`);

  fs.mkdirSync(path.join(pkg, "bin"), { recursive: true });
  fs.copyFileSync(LAUNCHER, path.join(pkg, "bin", "cli.js"));
  fs.writeFileSync(
    path.join(pkg, "package.json"),
    JSON.stringify({
      name: "@byteplus-supabase/cli",
      version,
      type: "module",
      bin: { "byteplus-supabase-cli": "bin/cli.js" },
    }),
  );
  const dep = path.join(pkg, "node_modules", "@byteplus-supabase", `cli-${process.platform}-${process.arch}`);
  const targetPlatform = process.platform === "win32" ? "windows" : process.platform;
  const targetArch = process.arch === "x64" ? "amd64" : "arm64";
  const targetDir = path.join(dep, "npm-bin", `${targetPlatform}-${targetArch}`);
  fs.mkdirSync(targetDir, { recursive: true });
  fs.writeFileSync(path.join(dep, "package.json"), JSON.stringify({ name: PLATFORM_PKG, version }));
  writeExecutable(path.join(targetDir, "byteplus-supabase-cli"), `#!/bin/sh\necho "${nativeEcho} $*"\n`);

  return {
    home,
    log,
    cli: path.join(pkg, "bin", "cli.js"),
    env: { ...process.env, PATH: `${fakeBin}:${process.env.PATH}`, HOME: home, HEAL_TEST_LOG: log },
  };
}

const cachedBinaryPath = (home, version) =>
  path.join(
    home,
    ".byteplus-supabase",
    "cache",
    "native",
    version,
    "lib",
    "node_modules",
    PLATFORM_PKG,
    "npm-bin",
    `${process.platform === "win32" ? "windows" : process.platform}-${process.arch === "x64" ? "amd64" : "arm64"}`,
    "byteplus-supabase-cli"
  );

test("launcher mirrors a resolved binary into the per-user cache (no npm)", { skip: process.platform === "win32" }, () => {
  const version = "9.9.9";
  const f = stagedFixture(version, "RESOLVED-RAN");

  const result = spawnSync(process.execPath, [f.cli, "help"], { env: f.env, encoding: "utf8" });

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /RESOLVED-RAN help/); // execed the resolved optional-dep binary
  assert.ok(fs.existsSync(cachedBinaryPath(f.home, version)), "resolved binary should be mirrored into the cache");
  assert.deepEqual(calls(f.log), []); // mirror is a hardlink/copy — npm never invoked
});

test("mcp serve does not block on a missing binary; downloads in the background", { skip: process.platform === "win32" }, async () => {
  const f = healFixture();
  const version = JSON.parse(fs.readFileSync(path.join(ROOT, "package.json"), "utf8")).version;

  const result = spawnSync(process.execPath, [f.cli, "mcp", "serve"], { env: f.env, encoding: "utf8" });

  assert.equal(result.status, 1); // fast exit — did not hang waiting for the download
  assert.doesNotMatch(result.stdout, /NATIVE-RAN/); // did not exec a binary
  assert.match(result.stderr, /background/i); // told the user it is downloading in the background

  // The detached worker outlives our exit and populates the cache.
  const cached = cachedBinaryPath(f.home, version);
  const deadline = Date.now() + 15000;
  while (Date.now() < deadline && !fs.existsSync(cached)) {
    await new Promise((r) => setTimeout(r, 200));
  }
  assert.ok(fs.existsSync(cached), "detached background download should populate the cache");
});

test("__warm-cache downloads the binary into the cache when the optional dep is absent", { skip: process.platform === "win32" }, () => {
  const f = healFixture();
  const version = JSON.parse(fs.readFileSync(path.join(ROOT, "package.json"), "utf8")).version;

  const result = spawnSync(process.execPath, [f.cli, "__warm-cache"], { env: f.env, encoding: "utf8" });

  assert.equal(result.status, 0, result.stderr); // best-effort: never fails its caller
  assert.ok(fs.existsSync(cachedBinaryPath(f.home, version)), "warm should populate the cache");
  assert.equal(calls(f.log).length, 1, `warm downloads once via npm, got:\n${calls(f.log).join("\n")}`);
});
