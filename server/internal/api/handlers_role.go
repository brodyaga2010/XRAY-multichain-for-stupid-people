package api

import (
	"net/http"

	"xraypanel/internal/store"
)

// protectOwner не даёт другим администраторам менять аккаунт и ключи владельца: иначе выданные им права
// позволили бы отобрать доступ у того, кто их выдал.
func protectOwner(actor, target *store.User) error {
	if target.IsOwner && actor.ID != target.ID {
		return httpErr(http.StatusForbidden, "Аккаунт владельца может менять только он сам")
	}
	return nil
}

// adminUpdateRole выдаёт или забирает права администратора. Доступно только владельцу. Роль проверяется
// по базе на каждом запросе, поэтому и выдача, и отзыв действуют сразу, без повторного входа.
func (a *App) adminUpdateRole(w http.ResponseWriter, r *http.Request) error {
	admin, err := a.adminUser(r)
	if err != nil {
		return err
	}
	if !admin.IsOwner {
		return httpErr(http.StatusForbidden, "Права администратора выдаёт и забирает только владелец")
	}
	id, err := pathID(r, "user_id")
	if err != nil {
		return err
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := decodeBody(w, r, &body); err != nil {
		return err
	}
	if body.Role != store.RoleAdmin && body.Role != store.RoleUser {
		return invalid("Роль должна быть admin или user")
	}
	user, err := a.getUser(r, id)
	if err != nil {
		return err
	}
	if user.IsOwner {
		return httpErr(http.StatusBadRequest, "Роль владельца изменить нельзя")
	}
	if user.Role == body.Role {
		writeJSON(w, http.StatusOK, toUserOut(user))
		return nil
	}
	action := "user.role_revoke"
	if body.Role == store.RoleAdmin {
		if user.Status != store.UserApproved {
			return httpErr(http.StatusConflict, "Сначала подтвердите или восстановите пользователя")
		}
		action = "user.role_grant"
	}
	ctx := detached(r)
	err = a.st.Tx(ctx, func(q *store.Queries) error {
		if err := q.SetUserRole(ctx, user.ID, body.Role); err != nil {
			return err
		}
		return q.InsertAudit(ctx, store.Audit{
			ActorID: &admin.ID, Action: action, TargetType: "user", TargetID: itoa(user.ID),
			Metadata: map[string]any{"role": body.Role},
		})
	})
	if err != nil {
		return err
	}
	updated, err := a.st.UserByID(ctx, user.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toUserOut(updated))
	return nil
}
