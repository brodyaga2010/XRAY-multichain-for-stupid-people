package api_test

import (
	"slices"
	"testing"

	"xraypanel/internal/api"
	"xraypanel/internal/store"
)

func TestAdminUpdateRole(t *testing.T) {
	tests := []struct {
		name       string
		actor      string // кто меняет: owner, admin или user
		target     string // кому: owner, admin, user, pending, suspended
		role       string
		wantStatus int
		wantRole   string
		wantAudit  string // пусто — записи в журнале нет
	}{
		{"владелец выдаёт права", "owner", "user", "admin", 200, "admin", "user.role_grant"},
		{"владелец забирает права", "owner", "admin", "user", 200, "user", "user.role_revoke"},
		{"права уже есть", "owner", "admin", "admin", 200, "admin", ""},
		{"забрать у заблокированного админа", "owner", "suspended-admin", "user", 200, "user", "user.role_revoke"},
		{"ждущему подтверждения нельзя", "owner", "pending", "admin", 409, "user", ""},
		{"заблокированному нельзя", "owner", "suspended", "admin", 409, "user", ""},
		{"с себя владелец права не снимает", "owner", "owner", "user", 400, "admin", ""},
		{"неизвестная роль", "owner", "user", "root", 422, "user", ""},
		{"админ не выдаёт", "admin", "user", "admin", 403, "user", ""},
		{"админ не забирает у владельца", "admin", "owner", "user", 403, "admin", ""},
		{"админ не меняет себя", "admin", "admin", "user", 403, "admin", ""},
		{"пользователь не выдаёт себе", "user", "user", "admin", 403, "user", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			users := map[string]*store.User{
				"owner":           e.makeUser("owner@example.com", asOwner),
				"admin":           e.makeUser("admin@example.com", asAdmin),
				"user":            e.makeUser("user@example.com"),
				"pending":         e.makeUser("pending@example.com", withStatus(store.UserPending)),
				"suspended":       e.makeUser("suspended@example.com", withStatus(store.UserSuspended)),
				"suspended-admin": e.makeUser("sa@example.com", asAdmin, withStatus(store.UserSuspended)),
			}
			e.login(users[tt.actor].Email)
			before := len(e.auditActions())

			resp := e.patch("/admin/users/"+itoa(users[tt.target].ID)+"/role", map[string]string{"role": tt.role})

			if resp.Status != tt.wantStatus {
				t.Fatalf("status %d, want %d: %s", resp.Status, tt.wantStatus, resp.Raw)
			}
			if got, _ := e.st.UserByID(t.Context(), users[tt.target].ID); got.Role != tt.wantRole {
				t.Errorf("роль = %s, want %s", got.Role, tt.wantRole)
			}
			added := e.auditActions()[before:]
			if tt.wantAudit == "" && len(added) != 0 || tt.wantAudit != "" && !slices.Equal(added, []string{tt.wantAudit}) {
				t.Errorf("журнал = %v, want %q", added, tt.wantAudit)
			}
		})
	}
}

func TestAdminUpdateRoleUnknownUser(t *testing.T) {
	e := newEnv(t)
	e.makeUser("owner@example.com", asOwner)
	e.login("owner@example.com")
	if resp := e.patch("/admin/users/999/role", map[string]string{"role": "admin"}); resp.Status != 404 {
		t.Errorf("status %d: %s", resp.Status, resp.Raw)
	}
}

// Права действуют в уже открытой сессии: и выданные, и отозванные.
func TestRoleChangeAppliesToOpenSession(t *testing.T) {
	e := newEnv(t)
	owner := e.makeUser("owner@example.com", asOwner)
	user := e.makeUser("user@example.com")
	e.login("user@example.com")
	for _, step := range []struct {
		role string
		want int
	}{{store.RoleUser, 403}, {store.RoleAdmin, 200}, {store.RoleUser, 403}} {
		if err := e.st.SetUserRole(t.Context(), user.ID, step.role); err != nil {
			t.Fatal(err)
		}
		if resp := e.get("/admin/users"); resp.Status != step.want {
			t.Errorf("роль %s: status %d, want %d", step.role, resp.Status, step.want)
		}
	}
	if owner.ID == user.ID {
		t.Fatal("пользователи совпали")
	}
}

// Другой администратор не может ничего изменить у владельца, а сам владелец — может.
func TestOwnerIsProtectedFromOtherAdmins(t *testing.T) {
	tests := []struct {
		name string
		call func(e *env, owner, keyID string) response
		self int // ответ самому владельцу
	}{
		{"блокировка", func(e *env, id, _ string) response { return e.post("/admin/users/"+id+"/suspend", nil) }, 400},
		{"подтверждение", func(e *env, id, _ string) response { return e.post("/admin/users/"+id+"/approve", nil) }, 200},
		{"восстановление", func(e *env, id, _ string) response { return e.post("/admin/users/"+id+"/restore", nil) }, 200},
		{"лимит", func(e *env, id, _ string) response {
			return e.patch("/admin/users/"+id+"/limits", map[string]int{"key_limit": 50})
		}, 200},
		{"подписка", func(e *env, id, _ string) response {
			return e.patch("/admin/users/"+id+"/subscription", map[string]any{"paid_until": nil})
		}, 200},
		{"новый ключ", func(e *env, id, _ string) response {
			return e.post("/admin/users/"+id+"/keys", map[string]string{"name": "ключ"})
		}, 201},
		{"отзыв ключа", func(e *env, _, keyID string) response { return e.delete("/admin/keys/" + keyID) }, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			owner := e.makeUser("owner@example.com", asOwner)
			e.makeUser("admin@example.com", asAdmin)
			e.login("owner@example.com")
			created := e.post("/keys", map[string]string{"name": "телефон"})
			if created.Status != 201 {
				t.Fatalf("ключ владельца: %d %s", created.Status, created.Raw)
			}
			keyID := itoa(int64(created.JSON()["id"].(float64)))

			e.login("admin@example.com")
			if resp := tt.call(e, itoa(owner.ID), keyID); resp.Status != 403 {
				t.Errorf("админу: status %d, want 403: %s", resp.Status, resp.Raw)
			}
			if !e.inXray(created.JSON()["uuid"].(string)) {
				t.Error("ключ владельца пропал из Xray")
			}
			e.login("owner@example.com")
			if resp := tt.call(e, itoa(owner.ID), keyID); resp.Status != tt.self {
				t.Errorf("владельцу: status %d, want %d: %s", resp.Status, tt.self, resp.Raw)
			}
		})
	}
}

func TestBulkSkipsOwnerForOtherAdmins(t *testing.T) {
	e := newEnv(t)
	owner := e.makeUser("owner@example.com", asOwner)
	user := e.makeUser("user@example.com")
	e.makeUser("admin@example.com", asAdmin)
	e.login("admin@example.com")

	resp := e.post("/admin/users/bulk", map[string]any{"action": "suspend", "user_ids": []int64{owner.ID, user.ID}})

	if resp.Status != 200 || resp.JSON()["skipped"].(float64) != 1 {
		t.Fatalf("ответ %d: %s", resp.Status, resp.Raw)
	}
	if got, _ := e.st.UserByID(t.Context(), owner.ID); got.Status != store.UserApproved {
		t.Error("владелец заблокирован")
	}
	if got, _ := e.st.UserByID(t.Context(), user.ID); got.Status != store.UserSuspended {
		t.Error("обычный пользователь не заблокирован")
	}
}

func TestSeedAdminOwner(t *testing.T) {
	e := newEnv(t)
	for _, step := range []struct {
		email string
		owner bool
	}{{"first@example.com", true}, {"second@example.com", false}} {
		if created, err := api.SeedAdmin(t.Context(), e.st, step.email, "password123"); err != nil || !created {
			t.Fatalf("%s: created=%v err=%v", step.email, created, err)
		}
		if u, _ := e.st.UserByEmail(t.Context(), step.email); u.Role != store.RoleAdmin || u.IsOwner != step.owner {
			t.Errorf("%s: роль %s, владелец %v, want %v", step.email, u.Role, u.IsOwner, step.owner)
		}
	}
}
