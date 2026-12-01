import { describe, expect, it } from "vitest";
import { parseDesign } from "./design";

describe("parseDesign", () => {
  it.each([
    ["стекло", "glass", "glass"],
    ["классика", "classic", "classic"],
    ["нет значения — стекло", null, "glass"],
    ["undefined — стекло", undefined, "glass"],
    ["незнакомое — стекло", "dark", "glass"]
  ])("%s", (_name, raw, want) => {
    expect(parseDesign(raw)).toBe(want);
  });
});
