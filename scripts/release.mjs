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

// Release orchestrator for @byteplus-supabase/cli (optionalDependencies model).
//
// This distribution publishes directly to the public npm registry.
//
// Publishes 7 packages from a single build host (Go + Node + npm):
//   - 6 per-platform packages @byteplus-supabase/cli-<os>-<arch>, each containing
//     ONE native binary plus an os/cpu gate so npm installs only the matching one;
//   - the main package @byteplus-supabase/cli, whose optionalDependencies pin all
//     6 at the exact release version. Platform packages are published FIRST and the
//     main package LAST, so the main package's deps always already exist.
//
// Safety rails — ALL enforced before anything is published:
//   1. Must run on the release branch (default: main; override RELEASE_BRANCH).
//   2. Working tree must be clean.
//   3. HEAD must carry exactly one semver tag vX.Y.Z; that tag IS the version.
//   4. The open-source CLI must be a pinned remote require in go.mod (never a
//      local-path replace); the pinned version is stamped into every package
//      (upstreamVersion) and go.sum locks its content. Builds run GOWORK=off so
//      an uncommitted dev go.work can never leak into a release.
//   5. Versions are append-only — we never overwrite, only add. If the MAIN
//      package already exists at this version the release is complete: abort and
//      bump. If only some PLATFORM packages exist (a previous run died mid-way,
//      e.g. network failure), the release RESUMES: those are skipped and the
//      missing packages (always ending with the main one) are published — but
//      ONLY if their published gitHead matches HEAD. A version must ship the
//      same code on every platform, so a re-tag onto different code is refused:
//      bump the version instead (the orphaned platform packages are harmless —
//      the main package at that version never existed, nothing installs them).
//
// Auth: the npm auth token is read from a config file kept OUTSIDE the repo (so
// re-cloning never touches the secret). Default path:
//   $RELEASE_CONFIG  or  ~/.config/byteplus-supabase-cli/release.env
// Format: KEY=VALUE lines ('#' comments). Recognized keys: NODE_AUTH_TOKEN
// (required unless ~/.npmrc already has npm auth) and optionally RELEASE_BRANCH.
// Real environment variables win; the file only fills gaps. A prior `npm login`
// also works as a fallback.
// The token is never written to disk by this script — the generated .npmrc
// references ${NODE_AUTH_TOKEN} and npm expands it from the environment.
//
// Usage:
//   node scripts/release.mjs            # real release
//   node scripts/release.mjs --dry-run  # build + assemble + `npm publish --dry-run` (no upload, no auth, rails still enforced)
"use strict";

import { execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const DRY_RUN = process.argv.includes("--dry-run");

const SCOPE = "@byteplus-supabase";
const MAIN_PKG = `${SCOPE}/cli`;
const BINARY = "byteplus-supabase-cli";

const info = (m) => console.log(`• ${m}`);
const warn = (m) => console.warn(`⚠ ${m}`);
const fail = (m) => {
  console.error(`\n✖ ${m}\n`);
  process.exit(1);
};
const capture = (cmd, args, opts = {}) =>
  execFileSync(cmd, args, { encoding: "utf8", cwd: ROOT, ...opts }).trim();
const run = (cmd, args, opts = {}) =>
  execFileSync(cmd, args, { stdio: "inherit", cwd: ROOT, ...opts });

// ---- load secrets/config from an absolute-path file (kept outside the repo) --
const CONFIG_PATH =
  process.env.RELEASE_CONFIG ||
  path.join(os.homedir(), ".config", "byteplus-supabase-cli", "release.env");
function loadConfig() {
  if (!fs.existsSync(CONFIG_PATH)) return;
  // Warn if the secret file is group/world-readable.
  try {
    const mode = fs.statSync(CONFIG_PATH).mode & 0o777;
    if (mode & 0o077) warn(`${CONFIG_PATH} is mode ${mode.toString(8)} — run: chmod 600 ${CONFIG_PATH}`);
  } catch {
    /* ignore stat errors */
  }
  let raw;
  try {
    raw = fs.readFileSync(CONFIG_PATH, "utf8");
  } catch (e) {
    fail(`Cannot read release config ${CONFIG_PATH}: ${e.message}`);
  }
  for (const line of raw.split("\n")) {
    const s = line.trim();
    if (!s || s.startsWith("#")) continue;
    const eq = s.indexOf("=");
    if (eq === -1) continue;
    const key = s.slice(0, eq).trim();
    let val = s.slice(eq + 1).trim();
    if ((val.startsWith('"') && val.endsWith('"')) || (val.startsWith("'") && val.endsWith("'"))) {
      val = val.slice(1, -1);
    }
    if (key && process.env[key] === undefined) process.env[key] = val; // env wins
  }
  info(`Loaded release config from ${CONFIG_PATH}`);
}
loadConfig();

const REGISTRY = "https://registry.npmjs.org/";
process.env.NPM_CONFIG_REGISTRY = REGISTRY;
delete process.env.NPM_REGISTRY;
const RELEASE_BRANCH = process.env.RELEASE_BRANCH || "main";
// Host portion of the registry, used to scope the auth token in .npmrc
// (`//host/path/:_authToken=...`). npm keys auth by the registry's host+path.
const REGISTRY_AUTH_KEY = REGISTRY.replace(/^https?:\/\//, "").replace(/\/*$/, "/");

// GOOS/GOARCH (Go build) <-> process.platform/process.arch (npm os/cpu + names).
const TARGETS = [
  { goos: "darwin", goarch: "amd64", os: "darwin", cpu: "x64", exe: "" },
  { goos: "darwin", goarch: "arm64", os: "darwin", cpu: "arm64", exe: "" },
  { goos: "linux", goarch: "amd64", os: "linux", cpu: "x64", exe: "" },
  { goos: "linux", goarch: "arm64", os: "linux", cpu: "arm64", exe: "" },
  { goos: "windows", goarch: "amd64", os: "win32", cpu: "x64", exe: ".exe" },
  { goos: "windows", goarch: "arm64", os: "win32", cpu: "arm64", exe: ".exe" },
];
const platformPkgName = (t) => `${SCOPE}/cli-${t.os}-${t.cpu}`;

// ---- rail 1: branch ----------------------------------------------------------
const branch = capture("git", ["rev-parse", "--abbrev-ref", "HEAD"]);
if (branch !== RELEASE_BRANCH) {
  fail(`Releases must run on '${RELEASE_BRANCH}', but HEAD is on '${branch}'.`);
}

// ---- rail 2: clean tree ------------------------------------------------------
const dirty = capture("git", ["status", "--porcelain"]);
if (dirty) {
  fail(`Working tree is not clean — commit or stash first:\n${dirty}`);
}

// ---- rail 3: exactly one semver tag at HEAD ----------------------------------
const tags = capture("git", ["tag", "--points-at", "HEAD"])
  .split("\n")
  .filter((t) => /^v\d+\.\d+\.\d+$/.test(t));
if (tags.length === 0) {
  fail(
    `HEAD has no semver tag (vX.Y.Z). Tag the release commit first, e.g.:\n` +
      `    git tag v0.1.0 && git push origin v0.1.0`
  );
}
if (tags.length > 1) {
  fail(`HEAD has multiple semver tags: ${tags.join(", ")}. Leave exactly one.`);
}
const VERSION = tags[0].slice(1); // strip leading 'v'
info(`Releasing ${VERSION} (tag ${tags[0]}) from branch '${branch}'${DRY_RUN ? " [dry-run]" : ""}`);

// ---- rail 4: resolve this module's path for the version stamp ------------------
// The CLI's code lives in this repo's own module (it is no longer consumed as a
// remote upstream require), so read the module path from go.mod and stamp the
// version into <module>/internal/utils.Version below. Deriving it here — rather
// than hardcoding — keeps the `-X` stamp working if the module path ever changes;
// a stale path is silently ignored by the linker and ships binaries with no
// version (which breaks `--version` and the update check).
const goMod = fs.readFileSync(path.join(ROOT, "go.mod"), "utf8");
const moduleMatch = goMod.match(/^module\s+(\S+)$/m);
if (!moduleMatch) {
  fail("go.mod is missing a module declaration.");
}
const MODULE_PATH = moduleMatch[1];
info(`Module path: ${MODULE_PATH}`);

// ---- rail 5: never overwrite an existing version -----------------------------
const ALL_PKGS = [MAIN_PKG, ...TARGETS.map(platformPkgName)];
const versionExists = (pkg) => {
  try {
    const out = execFileSync("npm", ["view", `${pkg}@${VERSION}`, "version", "--registry", REGISTRY], {
      encoding: "utf8",
      cwd: ROOT,
      stdio: ["ignore", "pipe", "ignore"],
    }).trim();
    return out === VERSION;
  } catch {
    return false; // E404 / no such version → does not exist. (npm publish is the ultimate overwrite guard.)
  }
};
const publishedGitHead = (pkg) => {
  try {
    return execFileSync("npm", ["view", `${pkg}@${VERSION}`, "gitHead", "--registry", REGISTRY], {
      encoding: "utf8",
      cwd: ROOT,
      stdio: ["ignore", "pipe", "ignore"],
    }).trim();
  } catch {
    return "";
  }
};
const HEAD_SHA = capture("git", ["rev-parse", "HEAD"]);
const failDifferentCommit = (pkg, publishedHead) =>
  fail(
    `${pkg}@${VERSION} on the registry was built from commit\n` +
      `  ${publishedHead || "<unknown>"}\nbut HEAD is\n  ${HEAD_SHA}\n` +
      `A version must ship identical code on every platform, and published\n` +
      `versions cannot be replaced. Bump the version (tag a new vX.Y.Z on\n` +
      `this commit) instead of re-tagging ${VERSION}. The orphaned platform\n` +
      `packages at ${VERSION} are harmless: ${MAIN_PKG}@${VERSION} was never\n` +
      `published, so nothing ever installs them.`
  );
const existing = new Set(ALL_PKGS.filter(versionExists));
if (existing.has(MAIN_PKG)) {
  fail(
    `${MAIN_PKG}@${VERSION} is already published — this release is complete\n` +
      `(versions are append-only). Bump the version (new tag) for a new release.`
  );
}
if (existing.size > 0) {
  // The main package is published LAST, so platform packages existing without it
  // means a previous run was interrupted mid-publish. Resuming is only safe if
  // those packages were built from THIS commit — the same version must never
  // ship different code across platforms. Published packages carry their source
  // commit in `gitHead`; verify it before skipping anything.
  for (const pkg of existing) {
    const publishedHead = publishedGitHead(pkg);
    if (publishedHead !== HEAD_SHA) failDifferentCommit(pkg, publishedHead);
  }
  warn(
    `Resuming a partial release — already published at ${VERSION} from this\n` +
      `  commit (will skip):\n  ` +
      [...existing].join("\n  ")
  );
}

// ---- auth (skipped for dry-run) ----------------------------------------------
if (!DRY_RUN && !process.env.NODE_AUTH_TOKEN && !fs.existsSync(path.join(os.homedir(), ".npmrc"))) {
  fail(
    `No npm auth found. Put 'NODE_AUTH_TOKEN=<npm token>' in ${CONFIG_PATH}\n` +
      `(or set the env var, or run 'npm login').`
  );
}

// ---- build + assemble all 7 packages into dist/npm ---------------------------
const STAGE = path.join(ROOT, "dist", "npm");
fs.rmSync(STAGE, { recursive: true, force: true });
fs.mkdirSync(STAGE, { recursive: true });

// npm reads .npmrc from each package's OWN directory (its localPrefix) — a
// parent dir's .npmrc is ignored because every staged package has its own
// package.json. So drop one .npmrc into EACH package dir right before publishing.
// The token is referenced (${VAR}), never inlined, and npm always excludes
// .npmrc from the published tarball, so this is strictly publish-time auth.
const NPMRC = `registry=${REGISTRY}\n//${REGISTRY_AUTH_KEY}:_authToken=\${NODE_AUTH_TOKEN}\nalways-auth=true\n`;
const writeNpmrc = (dir) => {
  if (!DRY_RUN && process.env.NODE_AUTH_TOKEN) fs.writeFileSync(path.join(dir, ".npmrc"), NPMRC);
};

// Must track this module's path in go.mod — `-X` on an unknown symbol is silently
// ignored by the linker, so a stale path here ships binaries with no version.
// MODULE_PATH is read from go.mod above; mirrors the Makefile.
const ldflags = `-s -w -X ${MODULE_PATH}/internal/utils.Version=${VERSION}`;
const commonPkgFields = {
  version: VERSION,
  // Source-commit stamp: lets a resumed run prove that already-published
  // packages at this version were built from the same code (see rail 5).
  gitHead: HEAD_SHA,
  license: "MIT",
  homepage: process.env.PUBLIC_REPOSITORY_URL || "https://github.com/byteplus-sdk/byteplus-supabase-cli",
  repository: {
    type: "git",
    url: `${process.env.PUBLIC_REPOSITORY_URL || "https://github.com/byteplus-sdk/byteplus-supabase-cli"}.git`,
  },
  publishConfig: { registry: REGISTRY },
};

const stageDirs = [];
for (const t of TARGETS) {
  const name = platformPkgName(t);
  if (existing.has(name)) {
    info(`skipping build of ${name} (already published at ${VERSION} from this commit)`);
    continue;
  }
  const dir = path.join(STAGE, `cli-${t.os}-${t.cpu}`);
  const targetPlatform = t.os === "win32" ? "windows" : t.os;
  const targetDir = path.join(dir, "npm-bin", `${targetPlatform}-${t.goarch}`);
  fs.mkdirSync(targetDir, { recursive: true });
  const outBin = path.join(targetDir, `${BINARY}${t.exe}`);

  info(`building ${t.goos}/${t.goarch} → ${name}`);
  run("go", ["build", "-trimpath", "-ldflags", ldflags, "-o", outBin, "main.go"], {
    // GOWORK=off: an uncommitted dev go.work (pointing at ../aidap-cli) must
    // never override the pinned go.mod require in a release build.
    env: { ...process.env, CGO_ENABLED: "0", GOWORK: "off", GOOS: t.goos, GOARCH: t.goarch },
  });
  fs.chmodSync(outBin, 0o755);

  fs.writeFileSync(
    path.join(dir, "package.json"),
    JSON.stringify(
      {
        name,
        ...commonPkgFields,
        description: `Native byteplus-supabase-cli binary for ${t.os}-${t.cpu}`,
        os: [t.os],
        cpu: [t.cpu],
        // The binary is also declared as a bin so npm guarantees its +x bit on
        // install (belt-and-suspenders over tarball mode preservation). It only
        // ever links into a nested node_modules/.bin, never the global PATH.
        bin: {
          [`${BINARY}-${t.os}-${t.cpu}`]: `npm-bin/${targetPlatform}-${t.goarch}/${BINARY}${t.exe}`,
        },
        files: ["npm-bin/"],
      },
      null,
      2
    ) + "\n"
  );
  writeNpmrc(dir);
  stageDirs.push({ name, dir });
}

// Main package: copy the launcher/setup script, pin optionalDependencies to the exact version.
const mainDir = path.join(STAGE, "cli");
fs.mkdirSync(path.join(mainDir, "bin"), { recursive: true });
for (const f of ["cli.js", "install.js"]) {
  fs.copyFileSync(path.join(ROOT, "bin", f), path.join(mainDir, "bin", f));
}
for (const f of ["README.md", "LICENSE"]) {
  if (fs.existsSync(path.join(ROOT, f))) fs.copyFileSync(path.join(ROOT, f), path.join(mainDir, f));
}
const skillSource = path.join(ROOT, "skills", "byteplus-supabase");
if (!fs.existsSync(path.join(skillSource, "SKILL.md"))) {
  fail("skills/byteplus-supabase/SKILL.md is missing — the published package would ship no Skill");
}
fs.mkdirSync(path.join(mainDir, "skills"), { recursive: true });
fs.cpSync(skillSource, path.join(mainDir, "skills", "byteplus-supabase"), { recursive: true });
const rootPkg = JSON.parse(fs.readFileSync(path.join(ROOT, "package.json"), "utf8"));
const mainPkg = {
  name: rootPkg.name,
  version: VERSION,
  description: rootPkg.description,
  ...commonPkgFields,
  bugs: rootPkg.bugs,
  author: rootPkg.author,
  type: rootPkg.type,
  engines: rootPkg.engines,
  bin: rootPkg.bin,
  files: [
    "bin/cli.js",
    "bin/install.js",
    "skills/byteplus-supabase/",
  ],
  optionalDependencies: Object.fromEntries(TARGETS.map((t) => [platformPkgName(t), VERSION])),
};
fs.writeFileSync(path.join(mainDir, "package.json"), JSON.stringify(mainPkg, null, 2) + "\n");
writeNpmrc(mainDir);

// ---- publish: platform packages FIRST, main package LAST ---------------------
const publishArgs = DRY_RUN ? ["publish", "--dry-run"] : ["publish"];
const publishPackage = (name, dir) => {
  if (existing.has(name)) {
    info(`skipping ${name}@${VERSION} (already published)`);
    return;
  }
  info(`publishing ${name}@${VERSION}${DRY_RUN ? " (dry-run)" : ""}`);
  try {
    run("npm", publishArgs, { cwd: dir });
  } catch (e) {
    // The upload may have landed even though npm reported an error (lost
    // response, or a previous run's publish only propagated after the rail-4
    // check) — re-verify against the registry before treating it as a failure.
    // Same rule as rail 4: it only counts as published if it carries OUR commit;
    // a version that exists from different code is a hard stop, not a skip.
    if (!DRY_RUN && versionExists(name)) {
      const publishedHead = publishedGitHead(name);
      if (publishedHead !== HEAD_SHA) failDifferentCommit(name, publishedHead);
      warn(`${name}@${VERSION} is already on the registry — treating as published.`);
      return;
    }
    fail(
      `npm publish failed for ${name}@${VERSION}: ${e.message}\n` +
        `Re-run this script with the same tag to resume — packages already\n` +
        `published at ${VERSION} will be skipped automatically.`
    );
  }
};
for (const { name, dir } of stageDirs) {
  publishPackage(name, dir);
}
publishPackage(MAIN_PKG, mainDir);

console.log(
  `\n✓ ${
    DRY_RUN
      ? `Dry-run complete — would publish ${MAIN_PKG}@${VERSION} + ${TARGETS.length} platform packages`
      : `Published ${MAIN_PKG}@${VERSION} + ${TARGETS.length} platform packages`
  } to ${REGISTRY}.`
);
