import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "..");

// Wails only binds exported methods on App. The preview mock hand-copies that
// surface; if a binding is added or renamed and the mock misses it, the preview
// silently returns fake success for a method the desktop runtime never has (or
// crashes when a view calls a mock that no longer exists). This test reads both
// source files as text so it needs no build step and no Wails runtime.

function goBindings() {
  // Scan every root-level Go source so a binding added in a new file is still
  // checked without having to remember to update this test's file list.
  const files = readdirSync(root).filter((name) => name.endsWith(".go") && !name.endsWith("_test.go"));
  const names = new Set();
  const pattern = /^func \(a \*App\) ([A-Z][A-Za-z0-9_]*)\(/gm;
  for (const file of files) {
    const source = readFileSync(join(root, file), "utf8");
    for (const match of source.matchAll(pattern)) names.add(match[1]);
  }
  return names;
}

function mockBindings() {
  const source = readFileSync(join(root, "frontend", "dist", "app.js"), "utf8");
  const start = source.indexOf("const mockApi = {");
  assert.notEqual(start, -1, "mockApi block not found");
  // The block is a flat object literal; its closing brace is the first line at
  // the same indentation as the opening (two spaces inside the IIFE).
  const end = source.indexOf("\n  };", start);
  assert.notEqual(end, -1, "mockApi block end not found");
  const block = source.slice(start, end);
  const names = new Set();
  const pattern = /^    ([A-Za-z][A-Za-z0-9_]*):/gm;
  for (const match of block.matchAll(pattern)) names.add(match[1]);
  return names;
}

function diff(want, got) {
  const missing = [...want].filter((name) => !got.has(name)).sort();
  const extra = [...got].filter((name) => !want.has(name)).sort();
  return { missing, extra };
}

test("preview mock covers exactly the exported App bindings", () => {
  const go = goBindings();
  const mock = mockBindings();
  assert.ok(go.size > 0, "no exported App methods found");
  const { missing, extra } = diff(go, mock);
  assert.deepEqual(
    { missing, extra },
    { missing: [], extra: [] },
    `mockApi drifted from App bindings (missing from mock: ${missing.join(", ") || "none"}; extra in mock: ${extra.join(", ") || "none"})`,
  );
});
