package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnlyOrderOwnerCanSubmitReview(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	owner := User{ID: "customer-owner", Username: "owner", Role: RoleCustomer}
	outsider := User{ID: "customer-outsider", Username: "outsider", Role: RoleCustomer}
	if err := store.CreateUser(owner); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser(outsider); err != nil {
		t.Fatal(err)
	}
	order := Order{ID: "order-completed", UserID: owner.ID, MerchantID: "merchant-1", Status: StatusCompleted}
	if err := store.CreateOrder(order); err != nil {
		t.Fatal(err)
	}

	app := &App{store: store, sessions: NewSessionStore(), hub: NewEventHub()}
	app.sessions.Put(&Session{Token: "outsider-token", UserID: outsider.ID, Role: RoleCustomer})
	req := httptest.NewRequest(http.MethodPost, "/api/orders/order-completed/review", strings.NewReader(`{"rating":5,"comment":"不是我的订单"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "outsider-token"})
	rec := httptest.NewRecorder()
	app.handleReview(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("outsider review status = %d, want 409; body=%s", rec.Code, rec.Body.String())
	}
	stored, err := store.Order(order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Review != nil {
		t.Fatalf("outsider review was persisted: %#v", stored.Review)
	}
}
