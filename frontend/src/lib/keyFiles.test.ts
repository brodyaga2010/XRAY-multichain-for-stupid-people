import { describe, expect, it } from "vitest";
import { KeyFileFormat, KeyFileScope, keyFileUrl } from "./keyFiles";

describe("keyFileUrl", () => {
  it.each<[string, string, KeyFileScope, number, KeyFileFormat, string]>([
    ["свой ключ", "/api", "own", 7, "xray", "/api/keys/7/config?format=xray"],
    ["администратор", "/api", "admin", 12, "clash", "/api/admin/keys/12/config?format=clash"],
    ["база со слэшем", "/api/", "own", 1, "txt", "/api/keys/1/config?format=txt"],
    ["полный адрес API", "https://panel.example.com/api", "own", 3, "singbox", "https://panel.example.com/api/keys/3/config?format=singbox"]
  ])("%s", (_name, base, scope, id, format, want) => {
    expect(keyFileUrl(base, scope, id, format)).toBe(want);
  });
});
