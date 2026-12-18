#!/usr/bin/env node
import { spawnSync } from "child_process";
import { createRequire } from "module";
import fs from "fs";

const require = createRequire(import.meta.url);

// npm blocked the name "win32", so the Windows package is called "windows"
const osName = process.platform === "win32" ? "windows" : process.platform;
const pkg = `bytefetch-${osName}-${process.arch}`;
const exe = process.platform === "win32" ? "bytefetch.exe" : "bytefetch";

let bin;
try {
  bin = require.resolve(`${pkg}/bin/${exe}`);
} catch {
  console.error(`bytefetch: unsupported platform ${process.platform}-${process.arch}`);
  process.exit(1);
}

try { fs.chmodSync(bin, 0o755); } catch {}

const r = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
process.exit(r.status ?? 1);
