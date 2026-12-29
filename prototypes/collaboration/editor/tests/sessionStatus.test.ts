import assert from "node:assert/strict";
import { test } from "node:test";

import { describeConnection, describeEdits } from "../app/utils/sessionStatus.ts";

test("tells saving, unsaved and saved edits apart", () => {
  assert.equal(describeEdits({ unsaved: true, refused: false, waitingEdits: 1 }), "Saving");
  assert.equal(describeEdits({ unsaved: true, refused: false, waitingEdits: 0 }), "Unsaved edits");
  assert.equal(
    describeEdits({ unsaved: false, refused: false, waitingEdits: 0 }),
    "All edits saved",
  );
});

test("reports a refused edit even while a later one is saving", () => {
  assert.equal(
    describeEdits({ unsaved: true, refused: true, waitingEdits: 1 }),
    "Edits refused, kept only here",
  );
});

test("tells a lost connection from the first one, a chosen break and ended access", () => {
  const usual = { closeCode: null, pausedByUser: false };
  const lost = { closeCode: 1006, pausedByUser: false };
  assert.equal(describeConnection({ ...usual, connection: "connecting" }), "Connecting");
  assert.equal(describeConnection({ ...lost, connection: "connected" }), "Connected");
  assert.equal(
    describeConnection({ ...lost, connection: "disconnected" }),
    "Disconnected, reconnecting",
  );
  assert.equal(
    describeConnection({ ...lost, connection: "connecting" }),
    "Disconnected, reconnecting",
  );
  assert.equal(
    describeConnection({ connection: "disconnected", closeCode: 1006, pausedByUser: true }),
    "Disconnected by you",
  );
  assert.equal(
    describeConnection({ ...usual, connection: "closed", closeCode: 4401 }),
    "Access ended: the session is over",
  );
  assert.equal(
    describeConnection({ ...usual, connection: "closed", closeCode: 4403 }),
    "Access ended: you may not read this document",
  );
  assert.equal(
    describeConnection({ ...usual, connection: "closed", closeCode: 1009 }),
    "Stopped: the server rejected a message",
  );
});
