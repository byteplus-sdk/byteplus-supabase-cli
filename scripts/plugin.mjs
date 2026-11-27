#!/usr/bin/env node

import fs from "node:fs";
import path from "node:path";
import os from "node:os";
import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const skillName = "byteplus-supabase-mcp";
const source = path.join(root, "skills", skillName);
const destination = path.resolve(root, process.env.DOLA_PLUGIN_DIST || "dist");
const archive = path.join(destination, "byteplus-supabase-plugin.zip");
const serverKey = "byteplus-supabase";
const mcpURL = "https://mcp.supabase.bytepluses.com/mcp";
const description = "Manage BytePlus Supabase databases, Auth, Storage, Edge Functions, Pages, Sandbox and AI Gateway.";

function readIcon(name) {
  const filename = path.join(source, "assets", name);
  const data = fs.readFileSync(filename);
  if (data.length < 24 ||
      !data.subarray(0, 8).equals(Buffer.from([137, 80, 78, 71, 13, 10, 26, 10])) ||
      data.readUInt32BE(16) !== 512 || data.readUInt32BE(20) !== 512) {
    throw new Error(`Icon must be a 512x512 PNG: ${filename}`);
  }
  return data;
}

const skill = fs.readFileSync(path.join(source, "SKILL.md"), "utf8");
if (!/^---\r?\nname: (?:byteplus|byted)-supabase-mcp\r?\n/.test(skill)) {
  throw new Error("Expected the BytePlus Supabase MCP Skill");
}
const icon = readIcon("plugin-icon.png");
const chatIcon = fs.existsSync(path.join(source, "assets", "plugin-chat-icon.png"))
  ? readIcon("plugin-chat-icon.png") : icon;
fs.mkdirSync(destination, { recursive: true });
const stage = fs.mkdtempSync(path.join(os.tmpdir(), "dola-byteplus-"));
try {
  const skillDestination = path.join(stage, "skills", skillName);
  fs.mkdirSync(skillDestination, { recursive: true });
  const packagedSkill = skill
    .replace(/^name: (?:byteplus|byted)-supabase-mcp$/m, `name: ${skillName}`)
    .replaceAll("https://mcp.supabase.volces.com/mcp", mcpURL)
    .replaceAll("Volcengine", "BytePlus")
    .replaceAll("火山引擎", "BytePlus");
  fs.writeFileSync(path.join(skillDestination, "SKILL.md"), packagedSkill);
  for (const directory of ["references", "scripts", "assets"]) {
    const input = path.join(source, directory);
    if (fs.existsSync(input)) {
      fs.cpSync(input, path.join(skillDestination, directory), {
        recursive: true,
        filter: (entry) => {
          const name = path.basename(entry);
          if (fs.lstatSync(entry).isSymbolicLink()) return false;
          return !name.startsWith(".") && !["agents", "__pycache__", "node_modules"].includes(name);
        },
      });
    }
  }
  fs.mkdirSync(path.join(skillDestination, "assets"), { recursive: true });
  fs.writeFileSync(path.join(skillDestination, "assets", "icon.png"), icon);
  const assets = path.join(stage, "com.doubao", "assets");
  fs.mkdirSync(assets, { recursive: true });
  for (const name of ["plugin-icon.png", "plugin-chat-icon.png", "mcp-icon.png"]) {
    fs.writeFileSync(path.join(assets, name), name === "plugin-chat-icon.png" ? chatIcon : icon);
  }
  const display = {
    displayName: { en: "BytePlus Supabase" },
    displayDescription: { en: description },
  };
  const plugin = {
    name: serverKey,
    extensions: {
      "com.doubao": {
        ...display,
        icon: "./com.doubao/assets/plugin-icon.png",
        chatIcon: "./com.doubao/assets/plugin-chat-icon.png",
        mcpServers: {
          [serverKey]: { ...display, icon: "./com.doubao/assets/mcp-icon.png" },
        },
      },
    },
  };
  const mcp = { mcpServers: { [serverKey]: { type: "streamable-http", url: mcpURL } } };
  for (const [name, content] of [["plugin.json", plugin], ["mcp.json", mcp]]) {
    fs.writeFileSync(path.join(stage, name), `${JSON.stringify(content, null, 2)}\n`);
  }
  const temporary = path.join(stage, "package.zip");
  execFileSync("zip", ["-q", "-r", "-X", temporary, "."], { cwd: stage });
  const entries = execFileSync("unzip", ["-Z1", temporary], { encoding: "utf8" }).trim().split("\n");
  for (const required of ["plugin.json", "mcp.json", `skills/${skillName}/SKILL.md`, `skills/${skillName}/assets/icon.png`]) {
    if (!entries.includes(required)) throw new Error(`Missing package file: ${required}`);
  }
  if (entries.some((entry) => entry.startsWith("/") || entry.split("/").includes("..") || /__MACOSX|\.DS_Store/.test(entry))) {
    throw new Error("Unsafe archive entry");
  }
  if (fs.statSync(temporary).size > 16 * 1024 * 1024) throw new Error("Dola ZIP exceeds 16 MiB");
  execFileSync("unzip", ["-t", temporary], { stdio: "pipe" });
  fs.copyFileSync(temporary, archive);
  console.log(`Generated ${archive} (${fs.statSync(archive).size} bytes)`);
} finally {
  fs.rmSync(stage, { recursive: true, force: true });
}
