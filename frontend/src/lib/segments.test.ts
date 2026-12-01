import { describe, expect, it } from "vitest";
import { segmentWidth } from "./segments";

describe("segmentWidth", () => {
  it.each([
    ["только значки", [{}, {}], 44],
    ["короткие подписи — не уже минимума", [{ text: "Все" }, { text: "Ждут" }], 64],
    ["по самой длинной", [{ text: "Все", count: 4 }, { text: "Заблокированы", count: 0 }], Math.ceil(15 * 7.4 + 26)],
    ["счётчик добавляет ширину", [{ text: "Активные", count: 120 }], Math.ceil(12 * 7.4 + 26)],
    ["нет вариантов", [], 44]
  ])("%s", (_name, options, want) => {
    expect(segmentWidth(options)).toBe(want);
  });
});
