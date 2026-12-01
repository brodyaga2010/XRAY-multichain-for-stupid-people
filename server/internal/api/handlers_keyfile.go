package api

import (
	"errors"
	"mime"
	"net/http"
	"strconv"

	"xraypanel/internal/store"
	"xraypanel/internal/xray"
)

// ownKeyFile — файл своего ключа для приложения (?format=xray|singbox|clash|txt).
func (a *App) ownKeyFile(w http.ResponseWriter, r *http.Request) error {
	user, err := a.approvedUser(r)
	if err != nil {
		return err
	}
	return a.keyFile(w, r, user.ID)
}

// adminKeyFile — файл любого ключа для администратора.
func (a *App) adminKeyFile(w http.ResponseWriter, r *http.Request) error {
	if _, err := a.adminUser(r); err != nil {
		return err
	}
	return a.keyFile(w, r, 0)
}

// keyFile отдаёт файл ключа; ownerID > 0 — ключ должен принадлежать этому пользователю.
func (a *App) keyFile(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r, "key_id")
	if err != nil {
		return err
	}
	format, ok := xray.ParseClientFormat(r.URL.Query().Get("format"))
	if !ok {
		return invalid("Параметр format: xray, singbox, clash или txt")
	}
	key, err := a.st.KeyByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) || (err == nil && ownerID > 0 && key.OwnerID != ownerID) {
		return httpErr(http.StatusNotFound, "Ключ не найден")
	}
	if err != nil {
		return err
	}
	if key.Status != store.KeyActive {
		return httpErr(http.StatusConflict, "Ключ не активен — файл недоступен")
	}
	file, err := a.xray.ClientFile(format, key.UUID, key.Name)
	var cfgErr *xray.ConfigError
	if errors.As(err, &cfgErr) {
		return httpErr(http.StatusConflict, cfgErr.Msg)
	}
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", file.ContentType)
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	h.Set("Content-Length", strconv.Itoa(len(file.Body)))
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(file.Body)
	return err
}
