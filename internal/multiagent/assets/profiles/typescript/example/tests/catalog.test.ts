import assert from "node:assert/strict";
import test from "node:test";

import { listPublished } from "../src/catalog.js";

test("listPublished returns only published catalog items", () => {
  const items = [
    { id: "1", title: "Service Catalog", published: true },
    { id: "2", title: "Draft Plugin", published: false }
  ];

  assert.deepEqual(listPublished(items), [
    { id: "1", title: "Service Catalog", published: true }
  ]);
});
