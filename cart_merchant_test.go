package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddingSecondMerchantItemKeepsOriginalCart(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	customer := User{ID: "customer-1", Username: "customer", Role: RoleCustomer}
	if err := store.CreateUser(customer); err != nil {
		t.Fatal(err)
	}
	firstMerchant := Merchant{ID: "merchant-a", OwnerID: "owner-a", Name: "A 店"}
	secondMerchant := Merchant{ID: "merchant-b", OwnerID: "owner-b", Name: "B 店"}
	if err := store.CreateMerchant(firstMerchant); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateMerchant(secondMerchant); err != nil {
		t.Fatal(err)
	}
	firstItem := MenuItem{ID: "item-a", MerchantID: firstMerchant.ID, Name: "A 店盖饭", Price: 20, Available: true}
	secondItem := MenuItem{ID: "item-b", MerchantID: secondMerchant.ID, Name: "B 店面条", Price: 18, Available: true}
	if err := store.CreateMenuItem(firstItem); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateMenuItem(secondItem); err != nil {
		t.Fatal(err)
	}

	app := &App{store: store, sessions: NewSessionStore(), hub: NewEventHub()}
	app.sessions.Put(&Session{Token: "customer-token", UserID: customer.ID, Role: RoleCustomer})
	add := func(itemID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/cart/items", strings.NewReader(`{"menu_item_id":"`+itemID+`","quantity":1}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "customer-token"})
		rec := httptest.NewRecorder()
		app.handleCartAdd(rec, req)
		return rec
	}

	if got := add(firstItem.ID).Code; got != http.StatusOK {
		t.Fatalf("first add status = %d, want 200", got)
	}
	second := add(secondItem.ID)
	if got := second.Code; got != http.StatusBadRequest {
		t.Fatalf("cross-merchant add status = %d, want 400; body=%s", got, second.Body.String())
	}
	cart, ok := store.Cart(customer.ID)
	if !ok {
		t.Fatal("cart disappeared after rejected cross-merchant add")
	}
	if cart.MerchantID != firstMerchant.ID || len(cart.Items) != 1 || cart.Items[0].MenuItemID != firstItem.ID {
		t.Fatalf("cart changed after rejection: %#v", cart)
	}
}
