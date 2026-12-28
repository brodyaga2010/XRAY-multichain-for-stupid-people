package store

import (
	"errors"
	"testing"
)

func TestMigrateAssignsOwner(t *testing.T) {
	tests := []struct {
		name  string
		roles []string // роли пользователей с id 1, 2, 3…
		want  int64    // 0 — владельца нет
	}{
		{"первый администратор, а не первый пользователь", []string{RoleUser, RoleAdmin, RoleAdmin}, 2},
		{"администраторов нет", []string{RoleUser}, 0},
		{"пустая база", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			st := openTemp(t)
			if _, err := st.DB().Exec(alembic0001); err != nil {
				t.Fatal(err)
			}
			for i, role := range tt.roles {
				if _, err := st.DB().Exec(`INSERT INTO users (id, email, password_hash, role) VALUES (?, ?, 'x', ?)`,
					i+1, string(rune('a'+i))+"@example.com", role); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := st.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			owner, err := st.Owner(ctx)
			if tt.want == 0 {
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("владелец %+v, err %v", owner, err)
				}
				return
			}
			if err != nil || owner.ID != tt.want {
				t.Errorf("владелец %+v, err %v, want id %d", owner, err, tt.want)
			}
		})
	}
}

func TestOwnerIsSingleAndFirst(t *testing.T) {
	ctx := t.Context()
	st := openMigrated(t)
	users := []*User{
		{Email: "admin@example.com", PasswordHash: "x", Role: RoleAdmin, Status: UserApproved},
		{Email: "owner@example.com", PasswordHash: "x", Role: RoleAdmin, Status: UserApproved, IsOwner: true},
	}
	for _, u := range users {
		if err := st.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	if first, err := st.FirstAdmin(ctx); err != nil || first.ID != users[1].ID {
		t.Errorf("действия из Telegram — от имени %+v (%v), а не владельца", first, err)
	}
	second := &User{Email: "second@example.com", PasswordHash: "x", Role: RoleAdmin, Status: UserApproved, IsOwner: true}
	if err := st.CreateUser(ctx, second); err == nil {
		t.Error("второй владелец создан")
	}
}
