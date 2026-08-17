package main

import (
	"net/http"
	"strings"
)

// --- Merchant (customer-facing) ---

// GET /api/merchants           — list all merchants
// GET /api/merchants?q=foo      — search by name/description
// GET /api/merchants/{id}       — merchant + its menu
func (a *App) handleMerchants(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	merchants := a.store.Merchants()
	out := make([]merchantView, 0, len(merchants))
	for _, m := range merchants {
		if q != "" {
			hay := strings.ToLower(m.Name + " " + m.Description)
			if !strings.Contains(hay, strings.ToLower(q)) {
				continue
			}
		}
		out = append(out, a.merchantView(m))
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleMerchantByID(w http.ResponseWriter, r *http.Request) {
	id := pathID(r.URL.Path, "/api/merchants")
	if id == "" || id == "search" {
		// /api/merchants/search is unused; fall back to list.
		a.handleMerchants(w, r)
		return
	}
	m, ok := a.store.Merchant(id)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "商家不存在")
		return
	}
	writeJSON(w, http.StatusOK, a.merchantView(m))
}

// --- Merchant profile (owner-facing) ---

func (a *App) handleMyMerchant(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok || u.Role != RoleMerchant {
		writeJSONError(w, http.StatusForbidden, "需要商家权限")
		return
	}
	m, ok := a.store.MerchantByOwner(u.ID)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "尚未创建商家资料")
		return
	}
	writeJSON(w, http.StatusOK, a.merchantView(m))
}

func (a *App) handleUpdateMerchant(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok || u.Role != RoleMerchant {
		writeJSONError(w, http.StatusForbidden, "需要商家权限")
		return
	}
	m, ok := a.store.MerchantByOwner(u.ID)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "尚未创建商家资料")
		return
	}
	var patch Merchant
	if !readJSON(w, r, &patch) {
		return
	}
	patch.ID = m.ID
	if err := a.store.UpdateMerchant(m.ID, patch); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "更新失败")
		return
	}
	updated, _ := a.store.Merchant(m.ID)
	writeJSON(w, http.StatusOK, a.merchantView(updated))
}

// --- Menu CRUD (merchant-facing) ---

// GET/POST /api/menu-items
// GET/PUT/DELETE /api/menu-items/{id}
func (a *App) handleMenuItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.listMenuItems(w, r)
	case http.MethodPost:
		a.createMenuItem(w, r)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

func (a *App) handleMenuItemByID(w http.ResponseWriter, r *http.Request) {
	id := pathID(r.URL.Path, "/api/menu-items")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "缺少 ID")
		return
	}
	switch r.Method {
	case http.MethodPut:
		a.updateMenuItem(w, r, id)
	case http.MethodDelete:
		a.deleteMenuItem(w, r, id)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

func (a *App) listMenuItems(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok || u.Role != RoleMerchant {
		writeJSONError(w, http.StatusForbidden, "需要商家权限")
		return
	}
	m, ok := a.store.MerchantByOwner(u.ID)
	if !ok {
		writeJSON(w, http.StatusOK, []MenuItem{})
		return
	}
	writeJSON(w, http.StatusOK, a.store.MenuItemsByMerchant(m.ID))
}

func (a *App) createMenuItem(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok || u.Role != RoleMerchant {
		writeJSONError(w, http.StatusForbidden, "需要商家权限")
		return
	}
	m, ok := a.store.MerchantByOwner(u.ID)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "尚未创建商家资料")
		return
	}
	var item MenuItem
	if !readJSON(w, r, &item) {
		return
	}
	if strings.TrimSpace(item.Name) == "" {
		writeJSONError(w, http.StatusBadRequest, "菜品名称不能为空")
		return
	}
	if item.Price < 0 {
		writeJSONError(w, http.StatusBadRequest, "价格不能为负")
		return
	}
	item.ID = newID("item")
	item.MerchantID = m.ID
	item.Available = item.Available || true
	if item.Category == "" {
		item.Category = "其他"
	}
	item.CreatedAt = now()
	if err := a.store.CreateMenuItem(item); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "创建失败")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a *App) updateMenuItem(w http.ResponseWriter, r *http.Request, id string) {
	_, u, ok := a.currentUser(r)
	if !ok || u.Role != RoleMerchant {
		writeJSONError(w, http.StatusForbidden, "需要商家权限")
		return
	}
	m, ok := a.store.MerchantByOwner(u.ID)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "尚未创建商家资料")
		return
	}
	existing, ok := a.store.MenuItem(id)
	if !ok || existing.MerchantID != m.ID {
		writeJSONError(w, http.StatusNotFound, "菜品不存在")
		return
	}
	var patch MenuItem
	if !readJSON(w, r, &patch) {
		return
	}
	if strings.TrimSpace(patch.Name) == "" {
		patch.Name = existing.Name
	}
	if patch.Price < 0 {
		writeJSONError(w, http.StatusBadRequest, "价格不能为负")
		return
	}
	patch.ID = id
	if err := a.store.UpdateMenuItem(id, patch); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "更新失败")
		return
	}
	updated, _ := a.store.MenuItem(id)
	writeJSON(w, http.StatusOK, updated)
}

func (a *App) deleteMenuItem(w http.ResponseWriter, r *http.Request, id string) {
	_, u, ok := a.currentUser(r)
	if !ok || u.Role != RoleMerchant {
		writeJSONError(w, http.StatusForbidden, "需要商家权限")
		return
	}
	m, ok := a.store.MerchantByOwner(u.ID)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "尚未创建商家资料")
		return
	}
	existing, ok := a.store.MenuItem(id)
	if !ok || existing.MerchantID != m.ID {
		writeJSONError(w, http.StatusNotFound, "菜品不存在")
		return
	}
	if err := a.store.DeleteMenuItem(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "删除失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "1"})
}
