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

// Explicit setup flow for:
//
//   npx @byteplus-supabase/cli@latest install
//
// This is not a postinstall hook. It only runs when the user asks for setup,
// installs the CLI globally through npm, then copies the bundled Skill into
// the agent Skill directory.
"use strict";

import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const NPM_PACKAGE = "@byteplus-supabase/cli";
const PKG = `${NPM_PACKAGE}@latest`;
const BINARY = "byteplus-supabase-cli";
const SKILL_NAME = "byteplus-supabase";
const LEGACY_SKILL_NAMES = [
  "byteplus-supabase-cli",
  "byteplus-supabase",
  "bytedcloud-supabase-cli",
  "bytedcloud-supabase",
];
const SKILL_ROOT = path.join(os.homedir(), ".agents", "skills");
const BUNDLED_SKILL_DIR = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "skills", SKILL_NAME);
const DATA_ROOT = path.join(os.homedir(), ".byteplus-supabase");
const LEGACY_INSTALL_ROOT = path.join(os.homedir(), ".byteplus-supabase-cli");
const PATH_BLOCK_START = "# >>> byteplus-supabase-cli >>>";
const PATH_BLOCK_END = "# <<< byteplus-supabase-cli <<<";
const isWindows = process.platform === "win32";

function copyDirectory(source, target) {
  fs.mkdirSync(target, { recursive: true });
  for (const entry of fs.readdirSync(source, { withFileTypes: true })) {
    const from = path.join(source, entry.name);
    const to = path.join(target, entry.name);
    if (entry.isDirectory()) copyDirectory(from, to);
    else fs.copyFileSync(from, to);
  }
}

function removeLegacySkills() {
  for (const skillName of LEGACY_SKILL_NAMES) {
    try {
      run("npx", ["-y", "skills", "remove", skillName, "-g", "-y"], { cwd: os.tmpdir() });
    } catch (err) {
      console.error(`(Legacy Skill ${skillName} cleanup skipped: ${err.message})`);
    }
  }
}

function installBundledSkill(force) {
  const target = path.join(SKILL_ROOT, SKILL_NAME);
  if (process.env.BYTED_SUPABASE_CLI_SKIP_SKILL_INSTALL === "1") {
    console.error("\nSkipping Skill install.");
    return;
  }
  try {
    removeLegacySkills();
    if (!fs.existsSync(path.join(BUNDLED_SKILL_DIR, "SKILL.md"))) {
      throw new Error(`bundled Skill is missing SKILL.md at ${BUNDLED_SKILL_DIR}`);
    }
    if (!force && fs.existsSync(target)) {
      console.error(`\n${SKILL_NAME} Skill already exists (use --force to reinstall)`);
      return;
    }
    const staging = path.join(SKILL_ROOT, `.${SKILL_NAME}.tmp-${process.pid}`);
    fs.mkdirSync(SKILL_ROOT, { recursive: true });
    fs.rmSync(staging, { recursive: true, force: true });
    copyDirectory(BUNDLED_SKILL_DIR, staging);
    fs.rmSync(target, { recursive: true, force: true });
    fs.renameSync(staging, target);
    console.error(`\nInstalled ${SKILL_NAME} Skill to ${target}`);
  } catch (err) {
    console.error(`\n(Skill install skipped: ${err.message})`);
  }
}

function run(command, args, options = {}) {
  const actualCommand = isWindows ? "cmd.exe" : command;
  const actualArgs = isWindows ? ["/d", "/s", "/c", command, ...args] : args;
  const result = spawnSync(actualCommand, actualArgs, { stdio: "inherit", ...options });
  if (result.error) throw result.error;
  if (result.status !== 0) {
    const err = new Error(`${command} exited with status ${result.status ?? 1}`);
    err.status = result.status ?? 1;
    throw err;
  }
}

function capture(command, args, options = {}) {
  const actualCommand = isWindows ? "cmd.exe" : command;
  const actualArgs = isWindows ? ["/d", "/s", "/c", command, ...args] : args;
  const result = spawnSync(actualCommand, actualArgs, {
    encoding: "utf8",
    stdio: ["ignore", "pipe", "pipe"],
    ...options,
  });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(`${command} exited with status ${result.status ?? 1}`);
  return result.stdout.trim();
}

function globalBinaryPath() {
  const prefix = capture("npm", ["prefix", "-g"], { cwd: os.tmpdir() });
  return isWindows ? path.join(prefix, `${BINARY}.cmd`) : path.join(prefix, "bin", BINARY);
}

function profilePaths() {
  const home = os.homedir();
  const shell = path.basename(process.env.SHELL || "").toLowerCase();
  switch (shell) {
    case "zsh": return [path.join(process.env.ZDOTDIR || home, ".zshrc")];
    case "bash": return [path.join(home, process.platform === "darwin" ? ".bash_profile" : ".bashrc")];
    case "fish": return [path.join(home, ".config", "fish", "config.fish")];
    case "tcsh": return [path.join(home, ".tcshrc")];
    case "csh": return [path.join(home, ".cshrc")];
    case "nu":
    case "nushell": return [path.join(home, ".config", "nushell", "env.nu")];
    default: return [path.join(home, ".profile")];
  }
}

function removeLegacyPathBlock() {
  const pattern = new RegExp(`\\n?${PATH_BLOCK_START}[\\s\\S]*?${PATH_BLOCK_END}\\n?`);
  for (const profile of profilePaths()) {
    if (!fs.existsSync(profile)) continue;
    const existing = fs.readFileSync(profile, "utf8");
    const updated = existing.replace(pattern, "\n");
    if (updated !== existing) fs.writeFileSync(profile, updated);
  }
}

function uninstall() {
  if (!process.argv.slice(2).includes("--yes")) {
    console.error("Refusing to uninstall without --yes.");
    console.error("Run: byteplus-supabase-cli uninstall --yes");
    process.exit(2);
  }

  console.error(`Uninstalling ${NPM_PACKAGE} from the npm global prefix ...`);
  try {
    run("npm", ["uninstall", "-g", NPM_PACKAGE], { cwd: os.tmpdir() });
  } catch (err) {
    console.error(`\nGlobal npm uninstall did not complete: ${err.message}`);
    console.error(`Continuing to remove local CLI data. Retry the npm cleanup manually if the global binary remains: npm uninstall -g ${NPM_PACKAGE}`);
  }

  for (const directory of [DATA_ROOT, LEGACY_INSTALL_ROOT]) {
    try {
      fs.rmSync(directory, { recursive: true, force: true });
    } catch (err) {
      console.error(`Could not remove ${directory}: ${err.message}`);
      process.exit(1);
    }
  }
  for (const skillName of [SKILL_NAME, ...LEGACY_SKILL_NAMES]) {
    try {
      fs.rmSync(path.join(SKILL_ROOT, skillName), { recursive: true, force: true });
    } catch (err) {
      console.error(`Could not remove local CLI data: ${err.message}`);
      process.exit(1);
    }
  }
  removeLegacyPathBlock();
  console.error("Uninstall complete.");
}

function main() {
  const force = process.argv.slice(2).includes("--force");

  if (process.argv[2] === "uninstall") {
    uninstall();
    return;
  }

  console.error(`Installing ${PKG} globally ...`);
  try {
    const args = ["install", "-g", PKG];
    if (force) args.push("--force");
    run("npm", args, { cwd: os.tmpdir() });
  } catch (err) {
    console.error(`\nFailed to install the CLI: ${err.message}`);
    console.error(`Retry with: npm install -g ${PKG}`);
    process.exit(1);
  }

  let binary;
  try {
    binary = globalBinaryPath();
    if (!fs.existsSync(binary)) throw new Error(`installed binary not found at ${binary}`);
  } catch (err) {
    console.error(`\nCLI installed, but its global binary could not be located: ${err.message}`);
    console.error(`Run: npx @byteplus-supabase/cli@latest install`);
    process.exit(1);
  }

  console.error("\nPreparing native binary cache ...");
  try {
    run(binary, ["__warm-cache"]);
  } catch (err) {
    console.error(`(cache warm skipped: ${err.message})`);
  }

  installBundledSkill(force);
  console.error(`\nSetup complete. Run: ${BINARY} help`);
}

main();
