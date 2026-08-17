package main

import "time"

// Role identifies whether a user is a customer or a merchant.
type Role string

const (
	RoleCustomer Role = "customer"
	RoleMerchant Role = "merchant"
)

// User is a login account. A merchant user owns one Merchant record.
type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
	Role         Role   `json:"role"`
	CreatedAt    int64  `json:"created_at"`
}

// Merchant is a restaurant. Linked to a user via OwnerID.
type Merchant struct {
	ID          string `json:"id"`
	OwnerID     string `json:"owner_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	CreatedAt   int64  `json:"created_at"`
}

// MenuItem is a dish on a merchant's menu.
type MenuItem struct {
	ID          string  `json:"id"`
	MerchantID  string  `json:"merchant_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
	Available   bool    `json:"available"`
	CreatedAt   int64   `json:"created_at"`
}

// CartItem is one line in a cart or order.
type CartItem struct {
	MenuItemID string  `json:"menu_item_id"`
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
	Quantity   int     `json:"quantity"`
}

// Cart belongs to a customer and is scoped to a single merchant.
type Cart struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	MerchantID string     `json:"merchant_id"`
	Items      []CartItem `json:"items"`
	UpdatedAt  int64      `json:"updated_at"`
}

// CartAddInput describes one customer request to add a menu item to a cart.
// The store validates the menu item and preserves the single-merchant invariant
// while it holds the write lock.
type CartAddInput struct {
	UserID     string
	MenuItemID string
	Quantity   int
}

// OrderStatus is the lifecycle state of an order.
type OrderStatus string

const (
	StatusPending    OrderStatus = "pending"    // placed, awaiting merchant
	StatusAccepted   OrderStatus = "accepted"   // merchant accepted, will cook
	StatusPreparing  OrderStatus = "preparing"  // in the kitchen
	StatusDelivering OrderStatus = "delivering" // out for delivery
	StatusCompleted  OrderStatus = "completed"  // delivered
	StatusCancelled  OrderStatus = "cancelled"  // cancelled
)

// IsTerminal reports whether the status can no longer change.
func (s OrderStatus) IsTerminal() bool {
	return s == StatusCompleted || s == StatusCancelled
}

// TimelineEntry records a status transition with a timestamp and note.
type TimelineEntry struct {
	Status OrderStatus `json:"status"`
	At     int64       `json:"at"`
	Note   string      `json:"note"`
}

// Review is a customer's rating of a completed order.
type Review struct {
	Rating    int    `json:"rating"` // 1-5
	Comment   string `json:"comment"`
	CreatedAt int64  `json:"created_at"`
}

// Order is the central aggregate: items, price, status history, and review.
type Order struct {
	ID         string          `json:"id"`
	UserID     string          `json:"user_id"`
	MerchantID string          `json:"merchant_id"`
	Items      []CartItem      `json:"items"`
	TotalPrice float64         `json:"total_price"`
	Address    string          `json:"address"`
	Phone      string          `json:"phone"`
	Note       string          `json:"note"`
	Status     OrderStatus     `json:"status"`
	Timeline   []TimelineEntry `json:"timeline"`
	Review     *Review         `json:"review,omitempty"`
	CreatedAt  int64           `json:"created_at"`
	UpdatedAt  int64           `json:"updated_at"`
}

// DB is the on-disk JSON shape for the whole store.
type DB struct {
	Users     []User     `json:"users"`
	Merchants []Merchant `json:"merchants"`
	MenuItems []MenuItem `json:"menu_items"`
	Carts     []Cart     `json:"carts"`
	Orders    []Order    `json:"orders"`
}

// statusLabel maps a status to a Chinese label for display.
var statusLabel = map[OrderStatus]string{
	StatusPending:    "待接单",
	StatusAccepted:   "已接单",
	StatusPreparing:  "制作中",
	StatusDelivering: "配送中",
	StatusCompleted:  "已完成",
	StatusCancelled:  "已取消",
}

// nextStatus is the auto-simulation progression order.
var nextStatus = map[OrderStatus]OrderStatus{
	StatusPending:    StatusAccepted,
	StatusAccepted:   StatusPreparing,
	StatusPreparing:  StatusDelivering,
	StatusDelivering: StatusCompleted,
}

// statusDwellSeconds is how long auto-sim leaves an order in each state before
// advancing it. Pending is never auto-advanced — the merchant must accept.
var statusDwellSeconds = map[OrderStatus]int{
	StatusAccepted:   8,
	StatusPreparing:  15,
	StatusDelivering: 20,
}

// now returns the current unix timestamp. Wrapped so time can be injected in tests.
var now = func() int64 { return time.Now().Unix() }
