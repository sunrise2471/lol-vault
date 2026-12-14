import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

import { sanitizeName } from "../functions/snapshot.js";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "..");
const contract = JSON.parse(readFileSync(join(root, "tests", "contract", "snapshot-sanitize.json"), "utf8"));

// The same JSON drives the Go test (snapshot_contract_test.go). A sanitization
// rule changed in only one implementation fails one of the two suites, so the
// gallery and the desktop app cannot silently diverge on what a shared snapshot
// looks like after identity is stripped.
test("JS snapshot name sanitization matches the shared contract", () => {
  for (const c of contract.sanitizeName) {
    assert.equal(sanitizeName(c.input, c.account, c.id), c.want, c.name);
  }
});
