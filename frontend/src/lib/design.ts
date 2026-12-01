import { useSyncExternalStore } from "react";

/** Оформление кабинета: «Стекло» (Liquid Glass) или «Классика» — прежний вид. */
export type Design = "glass" | "classic";

export const DEFAULT_DESIGN: Design = "glass";
const STORAGE_KEY = "design";

/** Сохранённое оформление; пустое или незнакомое значение — по умолчанию. */
export function parseDesign(raw: string | null | undefined): Design {
  return raw === "glass" || raw === "classic" ? raw : DEFAULT_DESIGN;
}

function readDesign(): Design {
  try {
    return parseDesign(localStorage.getItem(STORAGE_KEY));
  } catch {
    return DEFAULT_DESIGN;
  }
}

let current: Design = typeof window === "undefined" ? DEFAULT_DESIGN : readDesign();
const listeners = new Set<() => void>();

function apply() {
  if (typeof document !== "undefined") document.documentElement.dataset.design = current;
}

function setDesign(design: Design) {
  current = design;
  try {
    localStorage.setItem(STORAGE_KEY, design);
  } catch {
    // выбор просто не запомнится
  }
  apply();
  listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

apply();

/** Текущее оформление и его смена; одно на всю страницу, выбор запоминается в браузере. */
export function useDesign() {
  const design = useSyncExternalStore(subscribe, () => current, () => DEFAULT_DESIGN);
  return [design, setDesign] as const;
}

/** true — включено стекло. */
export function useGlass() {
  return useDesign()[0] === "glass";
}
