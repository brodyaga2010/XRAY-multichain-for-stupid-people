import { describe, expect, it } from "vitest";
import { segmentWidth } from "./segments";

describe("segmentWidth", () => {
  it.each([
    ["только значки", [{}, {}], false, 44],
    ["короткие подписи — не уже минимума", [{ text: "Все" }, { text: "Ждут" }], false, 64],
    ["по самой длинной", [{ text: "Все", count: 4 }, { text: "Заблокированы", count: 0 }], false, Math.ceil(15 * 7.4 + 26)],
    ["счётчик добавляет ширину", [{ text: "Активные", count: 120 }], false, Math.ceil(12 * 7.4 + 26)],
    ["нет вариантов", [], false, 44],
    ["компактный: по самой длинной", [{ text: "7 дней" }, { text: "30 дней" }], true, Math.ceil(7 * 6.6 + 18)],
    ["компактный: не уже минимума", [{ text: "Все" }], true, 48],
    ["компактный: значки", [{}], true, 36],
    ["компактный: нет вариантов", [], true, 36]
  ])("%s", (_name, options, compact, want) => {
    expect(segmentWidth(options, compact)).toBe(want);
  });
});
