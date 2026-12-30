import { test } from "node:test";
import assert from "node:assert/strict";
import { Cursor, Epoch, span, changed } from "../src/live.ts";
test("code points preserve original script", () => {
  assert.deepEqual(span("🙂नहीं!", [1, 5]), ["🙂", "नहीं", "!"]);
  assert.equal(span("x", [0, 9])[1], "");
});
test("insert and deletion", () => {
  assert.equal(changed("are safe", "are not safe")[2], "not ");
  assert.equal(changed("no risk", "risk")[1], "no ");
});
test("ignore duplicate, old and heartbeat", () => {
  const c = new Cursor();
  assert.deepEqual(
    ["id: 13", "id: 13", ": ok", "id: 8", "id: 19"].map((x) => c.consume(x)),
    [true, false, false, false, true],
  );
});
test("discard stale fetch", () => {
  const e = new Epoch(),
    old = e.begin(),
    latest = e.begin();
  assert.ok(!old() && latest());
});
