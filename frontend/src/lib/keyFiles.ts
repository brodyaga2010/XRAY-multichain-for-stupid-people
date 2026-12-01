/** Форматы файла ключа — как параметр format в API. */
export type KeyFileFormat = "xray" | "singbox" | "clash" | "txt";

/** Файлы ключа в окне подключения: название, для каких приложений, расширение. */
export const keyFileFormats: Array<{ format: KeyFileFormat; title: string; apps: string; ext: string }> = [
  { format: "xray", title: "Xray", apps: "v2rayN, v2RayTun, Happ", ext: ".json" },
  { format: "singbox", title: "sing-box", apps: "Hiddify, sing-box, Karing", ext: ".json" },
  { format: "clash", title: "Clash Meta", apps: "Clash Verge, FlClash, Stash", ext: ".yaml" },
  { format: "txt", title: "Текст", apps: "Все ссылки ключа — удобно перенести на телевизор", ext: ".txt" }
];

/** Чей ключ скачивается: свой — через /keys, любой (для администратора) — через /admin/keys. */
export type KeyFileScope = "own" | "admin";

/** Адрес файла ключа; скачивание идёт обычной ссылкой — сессия передаётся cookie. */
export function keyFileUrl(apiBase: string, scope: KeyFileScope, keyId: number, format: KeyFileFormat) {
  const base = apiBase.replace(/\/+$/, "");
  const prefix = scope === "admin" ? "/admin/keys" : "/keys";
  return `${base}${prefix}/${keyId}/config?format=${format}`;
}
