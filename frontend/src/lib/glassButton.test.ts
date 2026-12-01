import { describe, expect, it } from "vitest";
import { glassButtonLook, glassLayoutClasses } from "./glassButton";

describe("glassButtonLook", () => {
  it.each([
    ["основная по умолчанию", undefined, undefined, { variant: "filled", destructive: false, size: "md", iconOnly: false }],
    ["основная", "default", "lg", { variant: "filled", destructive: false, size: "md", iconOnly: false }],
    ["обводка — стекло", "outline", "default", { variant: "glass", destructive: false, size: "md", iconOnly: false }],
    ["вторичная — стекло", "secondary", "sm", { variant: "glass", destructive: false, size: "sm", iconOnly: false }],
    ["прозрачная — стекло", "ghost", "xs", { variant: "glass", destructive: false, size: "sm", iconOnly: false }],
    ["удаление", "destructive", "default", { variant: "glass", destructive: true, size: "md", iconOnly: false }],
    ["значок", "ghost", "icon", { variant: "glass", destructive: false, size: "md", iconOnly: true }],
    ["маленький значок", "ghost", "icon-sm", { variant: "glass", destructive: false, size: "sm", iconOnly: true }],
    ["большой значок", "outline", "icon-lg", { variant: "glass", destructive: false, size: "md", iconOnly: true }]
  ] as const)("%s", (_name, variant, size, want) => {
    expect(glassButtonLook(variant, size)).toEqual(want);
  });
});

describe("glassLayoutClasses", () => {
  it.each([
    ["пусто", undefined, undefined],
    ["только цвета и высота — ничего", "h-11 bg-accent text-base rounded-lg", undefined],
    ["ширина и flex остаются", "h-10 w-full flex-1 bg-accent", "w-full flex-1"],
    ["адаптивные варианты", "max-sm:w-full sm:h-9 md:hidden", "max-sm:w-full md:hidden"],
    ["отступы", "mt-1 px-3 justify-self-start", "mt-1 justify-self-start"],
    ["size-* отбрасывается", "size-10 sm:size-9", undefined],
    ["important", "!w-full", "!w-full"],
    ["положение остаётся", "absolute top-2 right-2 rounded-full bg-muted", "absolute top-2 right-2"],
    ["inset и z", "fixed inset-x-0 z-30 h-9", "fixed inset-x-0 z-30"]
  ])("%s", (_name, input, want) => {
    expect(glassLayoutClasses(input)).toBe(want);
  });
});
