package main

import (
	"net/http"
	"strings"
)

// --- Cart ---

// GET  /api/cart                 — get current cart
// POST /api/cart/items           — add/update an item {menu_item_id, quantity}
// POST /api/cart/clear           — empty the cart
// POST /api/cart/clear-merchant  — empty cart when switching merchant (unused by FE)
func (a *App) handleCart(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	cart, _ := a.store.Cart(u.ID)
	writeJSON(w, http.StatusOK, cart)
}

func (a *App) handleCartAdd(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	var req struct {
		MenuItemID string `json:"menu_item_id"`
		Quantity   int    `json:"quantity"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	item, ok := a.store.MenuItem(req.MenuItemID)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "菜品不存在")
		return
	}
	if !item.Available {
		writeJSONError(w, http.StatusBadRequest, "该菜品已下架")
		return
	}
	cart, _ := a.store.Cart(u.ID)
	// Enforce single-merchant cart: a customer can only hold one merchant's items.
	// Cross-merchant additions must be rejected outright, and the existing cart
	// left untouched. Silently swapping the cart's contents (as this used to do)
	// discarded the customer's original selection and let them check out from the
	// wrong store.
	if cart.ID != "" && cart.MerchantID != item.MerchantID {
		writeJSONError(w, http.StatusBadRequest, "购物车中已有其他商家的菜品，请先清空购物车再选购本店")
		return
	}
	cart.UserID = u.ID
	cart.MerchantID = item.MerchantID
	// Merge into existing line or append.
	merged := false
	for i, ci := range cart.Items {
		if ci.MenuItemID == item.ID {
			cart.Items[i].Quantity += req.Quantity
			merged = true
			break
		}
	}
	if !merged {
		cart.Items = append(cart.Items, CartItem{
			MenuItemID: item.ID,
			Name:       item.Name,
			Price:      item.Price,
			Quantity:   req.Quantity,
		})
	}
	if cart.ID == "" {
		cart.ID = newID("cart")
	}
	if err := a.store.SaveCart(cart); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "保存购物车失败")
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (a *App) handleCartUpdate(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	var req struct {
		MenuItemID string `json:"menu_item_id"`
		Quantity   int    `json:"quantity"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	cart, ok := a.store.Cart(u.ID)
	if !ok {
		writeJSON(w, http.StatusOK, cart)
		return
	}
	if req.Quantity <= 0 {
		// Remove the line.
		out := cart.Items[:0]
		for _, ci := range cart.Items {
			if ci.MenuItemID != req.MenuItemID {
				out = append(out, ci)
			}
		}
		cart.Items = out
	} else {
		for i, ci := range cart.Items {
			if ci.MenuItemID == req.MenuItemID {
				cart.Items[i].Quantity = req.Quantity
				break
			}
		}
	}
	if len(cart.Items) == 0 {
		a.store.DeleteCart(u.ID)
		cart = Cart{}
		writeJSON(w, http.StatusOK, cart)
		return
	}
	if err := a.store.SaveCart(cart); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "保存购物车失败")
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (a *App) handleCartClear(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	a.store.DeleteCart(u.ID)
	writeJSON(w, http.StatusOK, Cart{})
}

// --- Orders: customer side ---

func (a *App) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	cart, hasCart := a.store.Cart(u.ID)
	if !hasCart || len(cart.Items) == 0 {
		writeJSONError(w, http.StatusBadRequest, "购物车为空")
		return
	}
	var req struct {
		Address string `json:"address"`
		Phone   string `json:"phone"`
		Note    string `json:"note"`
	}
	_ = readJSON(w, r, &req)
	if strings.TrimSpace(req.Address) == "" {
		writeJSONError(w, http.StatusBadRequest, "请填写收货地址")
		return
	}
	if strings.TrimSpace(req.Phone) == "" {
		writeJSONError(w, http.StatusBadRequest, "请填写联系电话")
		return
	}
	// Re-validate each cart line against the live menu (price/availability).
	var total float64
	items := make([]CartItem, 0, len(cart.Items))
	for _, ci := range cart.Items {
		mi, ok := a.store.MenuItem(ci.MenuItemID)
		if !ok || !mi.Available {
			writeJSONError(w, http.StatusBadRequest, "菜品「"+ci.Name+"」已下架或不存在")
			return
		}
		line := CartItem{
			MenuItemID: mi.ID,
			Name:       mi.Name,
			Price:      mi.Price, // use live price, not stale cart price
			Quantity:   ci.Quantity,
		}
		items = append(items, line)
		total += mi.Price * float64(ci.Quantity)
	}
	order := Order{
		ID:         newID("order"),
		UserID:     u.ID,
		MerchantID: cart.MerchantID,
		Items:      items,
		TotalPrice: total,
		Address:    strings.TrimSpace(req.Address),
		Phone:      strings.TrimSpace(req.Phone),
		Note:       strings.TrimSpace(req.Note),
		Status:     StatusPending,
		Timeline: []TimelineEntry{{
			Status: StatusPending,
			At:     now(),
			Note:   "用户下单",
		}},
		CreatedAt: now(),
		UpdatedAt: now(),
	}
	if err := a.store.CreateOrder(order); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "下单失败")
		return
	}
	a.store.DeleteCart(u.ID)
	a.hub.Broadcast(OrderEvent{
		OrderID: order.ID, MerchantID: order.MerchantID,
		UserID: order.UserID, Status: order.Status, At: now(),
	})
	writeJSON(w, http.StatusCreated, a.toOrderView(order))
}

func (a *App) handleMyOrders(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	orders := a.store.OrdersByUser(u.ID)
	out := make([]orderView, 0, len(orders))
	for _, o := range orders {
		out = append(out, a.toOrderView(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// --- Orders: merchant side ---

func (a *App) handleMerchantOrders(w http.ResponseWriter, r *http.Request) {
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
	orders := a.store.OrdersByMerchant(m.ID)
	out := make([]orderView, 0, len(orders))
	for _, o := range orders {
		out = append(out, a.toOrderView(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// advanceOrder transitions an order to a target status, enforcing the legal
// progression and broadcasting the event. Used by merchant actions and cancel.
func (a *App) advanceOrder(w http.ResponseWriter, r *http.Request, id string, target OrderStatus, note string) {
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
	var updated Order
	var event OrderEvent
	notYours := false
	illegalTransition := false
	err := a.store.UpdateOrder(id, func(o *Order) {
		if o.MerchantID != m.ID {
			notYours = true
			return // not this merchant's order
		}
		if !canTransition(o.Status, target) {
			illegalTransition = true
			return
		}
		o.Status = target
		o.Timeline = append(o.Timeline, TimelineEntry{
			Status: target, At: now(), Note: note,
		})
		updated = *o
		event = OrderEvent{
			OrderID: o.ID, MerchantID: o.MerchantID,
			UserID: o.UserID, Status: o.Status, At: now(),
		}
	})
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "订单不存在")
		return
	}
	if notYours {
		writeJSONError(w, http.StatusNotFound, "订单不存在")
		return
	}
	if illegalTransition || updated.ID == "" {
		writeJSONError(w, http.StatusConflict, "当前订单状态无法进行此操作")
		return
	}
	a.hub.Broadcast(event)
	writeJSON(w, http.StatusOK, a.toOrderView(updated))
}

// canTransition enforces the legal status graph for manual actions.
func canTransition(from, to OrderStatus) bool {
	switch {
	case from == StatusPending && to == StatusAccepted:
		return true
	case from == StatusAccepted && to == StatusPreparing:
		return true
	case from == StatusPreparing && to == StatusDelivering:
		return true
	case from == StatusDelivering && to == StatusCompleted:
		return true
	case from == StatusPending && to == StatusCancelled:
		return true
	case from == StatusAccepted && to == StatusCancelled:
		return true
	}
	return false
}

func (a *App) handleAcceptOrder(w http.ResponseWriter, r *http.Request) {
	a.advanceOrder(w, r, pathID(r.URL.Path, "/api/orders/accept"), StatusAccepted, "商家接单")
}
func (a *App) handleStartCooking(w http.ResponseWriter, r *http.Request) {
	a.advanceOrder(w, r, pathID(r.URL.Path, "/api/orders/cook"), StatusPreparing, "开始制作")
}
func (a *App) handleStartDelivery(w http.ResponseWriter, r *http.Request) {
	a.advanceOrder(w, r, pathID(r.URL.Path, "/api/orders/deliver"), StatusDelivering, "开始配送")
}
func (a *App) handleCompleteOrder(w http.ResponseWriter, r *http.Request) {
	a.advanceOrder(w, r, pathID(r.URL.Path, "/api/orders/complete"), StatusCompleted, "订单完成")
}
func (a *App) handleCancelOrder(w http.ResponseWriter, r *http.Request) {
	a.advanceOrder(w, r, pathID(r.URL.Path, "/api/orders/cancel"), StatusCancelled, "订单取消")
}
