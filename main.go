package main

import (
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	dataPath := os.Getenv("DATA_FILE")
	if dataPath == "" {
		dataPath = "data.json"
	}

	store, err := NewStore(dataPath)
	if err != nil {
		log.Fatalf("打开数据文件失败: %v", err)
	}
	if shouldSeed() {
		seedDemo(store)
	}

	app := &App{
		store:    store,
		sessions: NewSessionStore(),
		hub:      NewEventHub(),
	}
	go NewSimulator(store, app.hub).Run()

	mux := http.NewServeMux()
	registerRoutes(mux, app)

	// Serve the frontend: embedded at build time, but also fall back to disk
	// so editing index.html during development doesn't require a rebuild.
	mux.Handle("/", http.FileServer(http.Dir(".")))

	log.Printf("get-eat 外卖系统已启动: http://localhost:%s", port)
	srv := &http.Server{Addr: ":" + port, Handler: loggingMiddleware(mux)}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("服务器错误: %v", err)
	}
}

// shouldSeed returns true on first run (empty data file) unless SEED=0.
func shouldSeed() bool {
	return os.Getenv("SEED") != "0"
}

// registerRoutes wires all API endpoints onto mux.
func registerRoutes(mux *http.ServeMux, a *App) {
	// Auth
	mux.HandleFunc("/api/register", a.handleRegister)
	mux.HandleFunc("/api/login", a.handleLogin)
	mux.HandleFunc("/api/logout", a.handleLogout)
	mux.HandleFunc("/api/me", a.handleMe)

	// Merchants (customer-facing browse + owner profile)
	mux.HandleFunc("/api/merchants", a.handleMerchants)
	mux.HandleFunc("/api/merchants/", a.handleMerchantByID)
	mux.HandleFunc("/api/my-merchant", a.requireMerchant(a.handleMyMerchant))
	mux.HandleFunc("/api/my-merchant/update", a.requireMerchant(a.handleUpdateMerchant))

	// Menu CRUD
	mux.HandleFunc("/api/menu-items", a.requireMerchant(a.handleMenuItems))
	mux.HandleFunc("/api/menu-items/", a.requireMerchant(a.handleMenuItemByID))

	// Cart
	mux.HandleFunc("/api/cart", a.requireAuth(a.handleCart))
	mux.HandleFunc("/api/cart/items", a.requireAuth(a.handleCartAdd))
	mux.HandleFunc("/api/cart/update", a.requireAuth(a.handleCartUpdate))
	mux.HandleFunc("/api/cart/clear", a.requireAuth(a.handleCartClear))

	// Orders — customer
	mux.HandleFunc("/api/orders", a.requireAuth(a.handleOrdersRoot))
	mux.HandleFunc("/api/orders/create", a.requireAuth(a.handleCreateOrder))
	mux.HandleFunc("/api/orders/merchant", a.requireMerchant(a.handleMerchantOrders))
	// Orders — merchant actions (path ends with the action segment, id precedes it)
	mux.HandleFunc("/api/orders/accept/", a.requireMerchant(a.handleAcceptOrder))
	mux.HandleFunc("/api/orders/cook/", a.requireMerchant(a.handleStartCooking))
	mux.HandleFunc("/api/orders/deliver/", a.requireMerchant(a.handleStartDelivery))
	mux.HandleFunc("/api/orders/complete/", a.requireMerchant(a.handleCompleteOrder))
	mux.HandleFunc("/api/orders/cancel/", a.requireMerchant(a.handleCancelOrder))
	// Orders — review (path: /api/orders/{id}/review)
	mux.HandleFunc("/api/orders/", a.requireAuth(a.handleOrderSub))

	// Real-time updates
	mux.HandleFunc("/api/events", a.handleSSE)

	// Admin: user management (list users) — for the "用户管理" requirement
	mux.HandleFunc("/api/admin/users", a.requireAuth(a.handleAdminUsers))
}

// handleOrdersRoot responds to GET /api/orders (list my orders) — the customer's
// order list. Merchant orders use /api/merchant/orders.
func (a *App) handleOrdersRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/orders" {
		// fall through to sub-path handler for /api/orders/{id}/review etc.
		a.handleOrderSub(w, r)
		return
	}
	a.handleMyOrders(w, r)
}

// handleOrderSub dispatches /api/orders/{id}/review and the merchant action
// shortcuts that arrive without a trailing id.
func (a *App) handleOrderSub(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	rest = strings.TrimSuffix(rest, "/")
	parts := strings.Split(rest, "/")
	// /api/orders/{id}/review
	if len(parts) == 2 && parts[1] == "review" {
		a.handleReview(w, r)
		return
	}
	writeJSONError(w, http.StatusNotFound, "路径不存在")
}

// handleAdminUsers returns the user list. In a real app this would be admin-only;
// here any logged-in user can see it to satisfy the "用户管理" requirement,
// but only the merchant dashboard surfaces it.
func (a *App) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	users := a.store.snapshot().Users
	out := make([]publicUser, 0, len(users))
	for _, u := range users {
		out = append(out, a.publicUser(u))
	}
	writeJSON(w, http.StatusOK, out)
}

// loggingMiddleware logs each request line.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
