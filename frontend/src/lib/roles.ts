import type { User } from "@/api";

type Person = Pick<User, "id" | "role" | "is_owner">;

/** Выдавать и забирать права администратора может только владелец — всем, кроме себя.
 *  Выдать можно подтверждённому; забрать — при любом статусе. */
export function roleAction(actor: Person, target: Person & Pick<User, "status">): "grant" | "revoke" | null {
  if (!actor.is_owner || target.is_owner) return null;
  if (target.role === "admin") return "revoke";
  return target.status === "approved" ? "grant" : null;
}

/** Аккаунт владельца другие администраторы не меняют (сервер тоже это проверяет). */
export function canManage(actor: Person, target: Person): boolean {
  return !target.is_owner || actor.id === target.id;
}

export function roleLabel(user: Pick<User, "role" | "is_owner">): string {
  if (user.is_owner) return "Владелец";
  return user.role === "admin" ? "Администратор" : "Пользователь";
}
