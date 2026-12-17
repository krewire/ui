import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { renderCard, renderThemeCss } from "./index.ts";

describe("krewire-ui (TS)", () => {
  it("renders card and theme CSS using @krewire/ui and @krewire/ui-styles", () => {
    const html = renderCard("Dashboard");
    assert.ok(html.includes("kui-card"));
    assert.ok(html.includes("Dashboard"));
    assert.ok(renderThemeCss().includes("--kui-colors-primary"));
  });
});
