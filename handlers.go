package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// App bundles the shared dependencies passed to every handler.
type App struct {
	store    *Store
	sessions *SessionStore
	hub      *EventHub
}

// --- JSON helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// readJSON decodes the request body into v. Returns false on error (after writing a 400).
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSONError(w, http.StatusBadRequest, "请求体格式错误: "+err.Error())
		return false
	}
	return true
}

// --- Path helpers ---

// pathID extracts the last path segment of /api/.../things/{id}.
func pathID(path, prefix string) string {
	rest := strings.TrimPrefix(path, prefix)
	rest = strings.TrimPrefix(rest, "/")
	rest = strings.TrimSuffix(rest, "/")
	return rest
}

// --- Public view DTOs ---

// merchantView is what we show to customers browsing merchants.
type merchantView struct {
	Merchant
	Menu []MenuItem `json:"menu"`
}

// orderView decorates an order with merchant name and status label for display.
type orderView struct {
	Order
	MerchantName string `json:"merchant_name"`
	StatusLabel  string `json:"status_label"`
}

func (a *App) toOrderView(o Order) orderView {
	v := orderView{Order: o, StatusLabel: statusLabel[o.Status]}
	if m, ok := a.store.Merchant(o.MerchantID); ok {
		v.MerchantName = m.Name
	}
	return v
}

func (a *App) merchantView(m Merchant) merchantView {
	return merchantView{Merchant: m, Menu: a.store.MenuItemsByMerchant(m.ID)}
}

// --- Auth handlers ---

func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     Role   `json:"role"`
		Name     string `json:"name"` // merchant name, if role == merchant
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		writeJSONError(w, http.StatusBadRequest, "用户名和密码不能为空")
		return
	}
	if len(req.Password) < 6 {
		writeJSONError(w, http.StatusBadRequest, "密码至少 6 位")
		return
	}
	if req.Role != RoleCustomer && req.Role != RoleMerchant {
		req.Role = RoleCustomer
	}
	if req.Role == RoleMerchant && strings.TrimSpace(req.Name) == "" {
		writeJSONError(w, http.StatusBadRequest, "商家名称不能为空")
		return
	}
	if _, exists := a.store.UserByUsername(req.Username); exists {
		writeJSONError(w, http.StatusConflict, "用户名已存在")
		return
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "密码加密失败")
		return
	}
	userID := newID("user")
	user := User{
		ID:           userID,
		Username:     req.Username,
		PasswordHash: hash,
		Role:         req.Role,
		CreatedAt:    now(),
	}
	if err := a.store.CreateUser(user); err != nil {
		writeJSONError(w, http.StatusConflict, "用户名已存在")
		return
	}
	// Create the merchant record alongside the user.
	if req.Role == RoleMerchant {
		m := Merchant{
			ID:          newID("merch"),
			OwnerID:     userID,
			Name:        strings.TrimSpace(req.Name),
			Description: "",
			Address:     "",
			Phone:       "",
			CreatedAt:   now(),
		}
		_ = a.store.CreateMerchant(m)
	}
	a.startSession(w, user)
	writeJSON(w, http.StatusCreated, a.publicUser(user))
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	user, ok := a.store.UserByUsername(strings.TrimSpace(req.Username))
	if !ok || !checkPassword(user.PasswordHash, req.Password) {
		writeJSONError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	a.startSession(w, user)
	writeJSON(w, http.StatusOK, a.publicUser(user))
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookieName); err == nil {
		a.sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"ok": "1"})
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	writeJSON(w, http.StatusOK, a.publicUser(*u))
}

// startSession creates a session and sets the cookie.
func (a *App) startSession(w http.ResponseWriter, u User) {
	s := &Session{
		Token:     newToken(),
		UserID:    u.ID,
		Role:      u.Role,
		CreatedAt: time.Now(),
	}
	a.sessions.Put(s)
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: s.Token, Path: "/", HttpOnly: true, MaxAge: 86400 * 7,
	})
}

// publicUser is the user object returned to the client (no password hash).
type publicUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     Role   `json:"role"`
}

func (a *App) publicUser(u User) publicUser {
	return publicUser{ID: u.ID, Username: u.Username, Role: u.Role}
}
