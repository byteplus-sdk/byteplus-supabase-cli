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
import {execFileSync, spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import {fileURLToPath} from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const packageName = "@byteplus-supabase/cli";
const binaryName = "byteplus-supabase-cli";

function run(command, args, options = {}) {
  return execFileSync(command, args, {
    cwd: root,
    encoding: "utf8",
    stdio: ["ignore", "pipe", "pipe"],
    ...options,
  });
}

function writeExecutable(file, content) {
  fs.writeFileSync(file, content);
  fs.chmodSync(file, 0o755);
}

test("packed npm package installs and launches from a clean prefix", {timeout: 120_000}, () => {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), "byteplus-supabase-smoke-"));
  const packageRoot = path.join(temp, "package");
  const prefix = path.join(temp, "prefix");
  const npmCache = path.join(temp, "npm-cache");
  const packageVersion = "0.0.0-smoke";
  const targetPlatform = process.platform === "win32" ? "windows" : process.platform;
  const targetArch = process.arch === "x64" ? "amd64" : process.arch === "arm64" ? "arm64" : process.arch;
  const executable = process.platform === "win32" ? `${binaryName}.exe` : binaryName;

  try {
    if (!fs.existsSync(path.join(root, "dist", executable))) {
      const build = spawnSync("make", ["build"], {cwd: root, encoding: "utf8"});
      assert.equal(build.status, 0, `${build.stdout}\n${build.stderr}`);
    }
    const tarball = run("npm", ["pack", "--ignore-scripts", "--pack-destination", temp]).trim().split("\n").at(-1);
    const archive = path.join(temp, tarball);
    fs.mkdirSync(packageRoot, {recursive: true});
    run("tar", ["-xzf", archive, "-C", packageRoot, "--strip-components=1"]);

    const platformPackage = `${packageName}-${process.platform}-${process.arch}`;
    const platformDir = path.join(packageRoot, "platform-native");
    const nativeDir = path.join(platformDir, "npm-bin", `${targetPlatform}-${targetArch}`);
    fs.mkdirSync(nativeDir, {recursive: true});
    fs.copyFileSync(path.join(root, "dist", executable), path.join(nativeDir, executable));
    fs.chmodSync(path.join(nativeDir, executable), 0o755);
    fs.writeFileSync(
      path.join(platformDir, "package.json"),
      JSON.stringify({
        name: platformPackage,
        version: packageVersion,
        os: [process.platform],
        cpu: [process.arch],
        bin: {[`${binaryName}-${process.platform}-${process.arch}`]: `npm-bin/${targetPlatform}-${targetArch}/${executable}`},
        files: ["npm-bin/"],
      }),
    );

    const packageJSON = JSON.parse(fs.readFileSync(path.join(packageRoot, "package.json"), "utf8"));
    packageJSON.version = packageVersion;
    packageJSON.optionalDependencies = {};
    fs.writeFileSync(path.join(packageRoot, "package.json"), JSON.stringify(packageJSON, null, 2));

    const npm = process.platform === "win32" ? "npm.cmd" : "npm";
    const install = spawnSync(npm, ["install", "-g", packageRoot, "--prefix", prefix, "--ignore-scripts", "--no-audit", "--no-fund"], {
      cwd: temp,
      env: {
        ...process.env,
        npm_config_cache: npmCache,
        npm_config_offline: "true",
        npm_config_ignore_scripts: "true",
      },
      encoding: "utf8",
    });
    assert.equal(install.status, 0, `${install.stdout}\n${install.stderr}`);

    const installedPackage = path.join(prefix, "lib", "node_modules", ...packageName.split("/"));
    const installedPlatform = path.join(installedPackage, "node_modules", ...platformPackage.split("/"));
    fs.mkdirSync(path.dirname(installedPlatform), {recursive: true});
    fs.cpSync(platformDir, installedPlatform, {recursive: true});

    const installedBin = process.platform === "win32"
      ? path.join(prefix, `${binaryName}.cmd`)
      : path.join(prefix, "bin", binaryName);
    assert.ok(fs.existsSync(installedBin), `missing installed launcher: ${installedBin}`);
    const version = spawnSync(installedBin, ["--version"], {encoding: "utf8"});
    assert.equal(version.status, 0, version.stderr);
    assert.match(version.stdout, /^\d+\.\d+\.\d+/);
    const help = spawnSync(installedBin, ["--help"], {encoding: "utf8"});
    assert.equal(help.status, 0, help.stderr);
    assert.match(help.stdout, /projects/);
    assert.match(help.stdout, /inspect/);
  } finally {
    fs.rmSync(temp, {recursive: true, force: true});
  }
});
