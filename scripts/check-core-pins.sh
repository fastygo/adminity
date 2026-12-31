#!/usr/bin/env bash
# Fails when go.mod and the installed @fastygo npm packages do not match the pinned fastygo/core.
set -euo pipefail
cd "$(dirname "$0")/.."

bun -e '
const fs = require("fs");
const read = (p) => JSON.parse(fs.readFileSync(p, "utf8"));
const fail = (m) => { console.error(m); process.exit(1); };
const pkg = read("package.json");
const go = fs.readFileSync("go.mod", "utf8");
const goPin = (go.match(/github\.com\/fastygo\/core v[0-9.]*-[0-9]+-([0-9a-f]{12})/) || [])[1];
const core = pkg.fastygo?.coreCommit || "";
if (!goPin || !core) fail("Could not read the fastygo/core pins (package.json fastygo.coreCommit: " + core + ", go.mod: " + (goPin || "") + ").");
if (core.slice(0, 12) !== goPin) fail("fastygo/core pins differ: package.json " + core + ", go.mod " + goPin + ".");
let version = "";
for (const name of ["@fastygo/ui", "@fastygo/compose"]) {
  const declared = pkg.dependencies?.[name];
  const installed = read("node_modules/" + name + "/package.json").version;
  if (!declared || declared !== installed) fail(name + ": package.json declares " + declared + ", installed " + installed + ".");
  if (version && version !== installed) fail("@fastygo/ui and @fastygo/compose versions differ.");
  version = installed;
}
console.log("fastygo/core pins match: " + goPin + " (npm " + version + ").");
'
