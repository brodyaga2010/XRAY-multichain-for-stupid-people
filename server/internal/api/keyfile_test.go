package api_test

import (
	"encoding/json"
	"mime"
	"strings"
	"testing"
)

func TestKeyFileDownload(t *testing.T) {
	e := newEnv(t)
	e.makeUser("admin@example.com", asAdmin)
	anna := e.makeUser("anna@example.com")
	boris := e.makeUser("boris@example.com")
	e.login("admin@example.com")
	newKey := func(userID int64, name string) string {
		t.Helper()
		body := e.post("/admin/users/"+itoa(userID)+"/keys", map[string]string{"name": name}).JSON()
		return itoa(int64(body["id"].(float64)))
	}
	annaKey := newKey(anna.ID, "Мой телевизор")
	revoked := newKey(anna.ID, "Старый")
	borisKey := newKey(boris.ID, "b")
	if resp := e.delete("/admin/keys/" + revoked); resp.Status != 200 {
		t.Fatalf("отзыв: %d %s", resp.Status, resp.Raw)
	}

	tests := []struct {
		name       string
		as         string
		path       string
		wantStatus int
		wantType   string
		wantFile   string
	}{
		{"свой: Xray", "anna", "/keys/" + annaKey + "/config?format=xray", 200, "application/json", "Мой-телевизор.json"},
		{"свой: sing-box", "anna", "/keys/" + annaKey + "/config?format=singbox", 200, "application/json", "Мой-телевизор-singbox.json"},
		{"свой: Clash", "anna", "/keys/" + annaKey + "/config?format=clash", 200, "application/yaml; charset=utf-8", "Мой-телевизор-clash.yaml"},
		{"свой: текст", "anna", "/keys/" + annaKey + "/config?format=txt", 200, "text/plain; charset=utf-8", "Мой-телевизор.txt"},
		{"свой: без формата", "anna", "/keys/" + annaKey + "/config", 422, "", ""},
		{"свой: неизвестный формат", "anna", "/keys/" + annaKey + "/config?format=zip", 422, "", ""},
		{"свой: чужой ключ", "anna", "/keys/" + borisKey + "/config?format=xray", 404, "", ""},
		{"свой: нет такого", "anna", "/keys/999/config?format=xray", 404, "", ""},
		{"свой: отозванный", "anna", "/keys/" + revoked + "/config?format=xray", 409, "", ""},
		{"свой: id не число", "anna", "/keys/x/config?format=xray", 422, "", ""},
		{"админ: любой ключ", "admin", "/admin/keys/" + borisKey + "/config?format=clash", 200, "application/yaml; charset=utf-8", "b-clash.yaml"},
		{"админ: нет такого", "admin", "/admin/keys/999/config?format=xray", 404, "", ""},
		{"не админ: админский путь", "anna", "/admin/keys/" + annaKey + "/config?format=xray", 403, "", ""},
	}
	current := "admin"
	for _, tt := range tests {
		if tt.as != current { // вход ограничен по частоте — входим только при смене пользователя
			e.login(tt.as + "@example.com")
			current = tt.as
		}
		t.Run(tt.name, func(t *testing.T) {
			resp := e.get(tt.path)
			if resp.Status != tt.wantStatus {
				t.Fatalf("status %d: %s", resp.Status, resp.Raw)
			}
			if tt.wantStatus != 200 {
				return
			}
			if got := resp.Header.Get("Content-Type"); got != tt.wantType {
				t.Errorf("Content-Type = %q", got)
			}
			disposition, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
			if err != nil || disposition != "attachment" || params["filename"] != tt.wantFile {
				t.Errorf("Content-Disposition = %q (%v)", resp.Header.Get("Content-Disposition"), err)
			}
			if resp.Header.Get("Cache-Control") != "no-store" {
				t.Error("файл с ключом не должен кешироваться")
			}
			if strings.HasSuffix(tt.wantFile, ".json") && !json.Valid(resp.Raw) {
				t.Errorf("невалидный JSON: %s", resp.Raw)
			}
		})
	}
}
