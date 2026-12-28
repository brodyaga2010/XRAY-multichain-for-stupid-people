import { describe, expect, it } from "vitest";
import type { UserRole, UserStatus } from "@/api";
import { canManage, roleAction, roleLabel } from "./roles";

const person = (id: number, role: UserRole, is_owner = false, status: UserStatus = "approved") => ({ id, role, is_owner, status });
const owner = person(1, "admin", true);
const admin = person(2, "admin");
const user = person(3, "user");

describe("roleAction", () => {
  it.each([
    ["владелец выдаёт пользователю", owner, user, "grant"],
    ["владелец забирает у админа", owner, admin, "revoke"],
    ["владелец забирает у заблокированного админа", owner, person(4, "admin", false, "suspended"), "revoke"],
    ["ждущему подтверждения — нельзя", owner, person(4, "user", false, "pending"), null],
    ["заблокированному — нельзя", owner, person(4, "user", false, "suspended"), null],
    ["себе — нельзя", owner, owner, null],
    ["админ не выдаёт", admin, user, null],
    ["админ не забирает у другого админа", admin, person(4, "admin"), null]
  ] as const)("%s", (_name, actor, target, want) => {
    expect(roleAction(actor, target)).toBe(want);
  });
});

describe("canManage", () => {
  it.each([
    ["админ — пользователя", admin, user, true],
    ["админ — другого админа", admin, person(4, "admin"), true],
    ["админ — владельца", admin, owner, false],
    ["владелец — себя", owner, owner, true],
    ["владелец — админа", owner, admin, true]
  ] as const)("%s", (_name, actor, target, want) => {
    expect(canManage(actor, target)).toBe(want);
  });
});

describe("roleLabel", () => {
  it.each([
    [owner, "Владелец"],
    [admin, "Администратор"],
    [user, "Пользователь"]
  ] as const)("%o", (who, want) => {
    expect(roleLabel(who)).toBe(want);
  });
});
