package main

import (
	"errors"
)

var (
	errNotFound             = errors.New("not found")
	errConflict             = errors.New("conflict")
	errCartMerchantMismatch = errors.New("cart merchant mismatch")
)

// --- Users ---

func (s *Store) UserByUsername(username string) (User, bool) {
	var found User
	s.withRead(func(db *DB) {
		for _, u := range db.Users {
			if u.Username == username {
				found = u
				return
			}
		}
	})
	return found, found.ID != ""
}

func (s *Store) User(id string) (User, bool) {
	var found User
	s.withRead(func(db *DB) {
		for _, u := range db.Users {
			if u.ID == id {
				found = u
				return
			}
		}
	})
	return found, found.ID != ""
}

func (s *Store) CreateUser(u User) error {
	return s.withWrite(func(db *DB) error {
		for _, existing := range db.Users {
			if existing.Username == u.Username {
				return errConflict
			}
		}
		db.Users = append(db.Users, u)
		return nil
	})
}

// --- Merchants ---

func (s *Store) Merchants() []Merchant {
	return s.snapshot().Merchants
}

func (s *Store) Merchant(id string) (Merchant, bool) {
	var found Merchant
	s.withRead(func(db *DB) {
		for _, m := range db.Merchants {
			if m.ID == id {
				found = m
				return
			}
		}
	})
	return found, found.ID != ""
}

func (s *Store) MerchantByOwner(ownerID string) (Merchant, bool) {
	var found Merchant
	s.withRead(func(db *DB) {
		for _, m := range db.Merchants {
			if m.OwnerID == ownerID {
				found = m
				return
			}
		}
	})
	return found, found.ID != ""
}

func (s *Store) CreateMerchant(m Merchant) error {
	return s.withWrite(func(db *DB) error {
		db.Merchants = append(db.Merchants, m)
		return nil
	})
}

func (s *Store) UpdateMerchant(id string, patch Merchant) error {
	return s.withWrite(func(db *DB) error {
		for i := range db.Merchants {
			if db.Merchants[i].ID == id {
				patch.ID = id
				patch.OwnerID = db.Merchants[i].OwnerID
				patch.CreatedAt = db.Merchants[i].CreatedAt
				db.Merchants[i] = patch
				return nil
			}
		}
		return errNotFound
	})
}

// --- Menu items ---

func (s *Store) MenuItemsByMerchant(merchantID string) []MenuItem {
	var out []MenuItem
	s.withRead(func(db *DB) {
		for _, m := range db.MenuItems {
			if m.MerchantID == merchantID {
				out = append(out, m)
			}
		}
	})
	return out
}

func (s *Store) MenuItem(id string) (MenuItem, bool) {
	var found MenuItem
	s.withRead(func(db *DB) {
		for _, m := range db.MenuItems {
			if m.ID == id {
				found = m
				return
			}
		}
	})
	return found, found.ID != ""
}

func (s *Store) CreateMenuItem(m MenuItem) error {
	return s.withWrite(func(db *DB) error {
		db.MenuItems = append(db.MenuItems, m)
		return nil
	})
}

func (s *Store) UpdateMenuItem(id string, patch MenuItem) error {
	return s.withWrite(func(db *DB) error {
		for i := range db.MenuItems {
			if db.MenuItems[i].ID == id {
				patch.ID = id
				patch.MerchantID = db.MenuItems[i].MerchantID
				patch.CreatedAt = db.MenuItems[i].CreatedAt
				db.MenuItems[i] = patch
				return nil
			}
		}
		return errNotFound
	})
}

func (s *Store) DeleteMenuItem(id string) error {
	return s.withWrite(func(db *DB) error {
		for i := range db.MenuItems {
			if db.MenuItems[i].ID == id {
				db.MenuItems = append(db.MenuItems[:i], db.MenuItems[i+1:]...)
				return nil
			}
		}
		return errNotFound
	})
}

// --- Cart ---

func (s *Store) Cart(userID string) (Cart, bool) {
	var found Cart
	s.withRead(func(db *DB) {
		for _, c := range db.Carts {
			if c.UserID == userID {
				found = c
				return
			}
		}
	})
	return found, found.ID != ""
}

// AddCartItem validates the current menu item and updates the customer's cart as
// one persisted write. A cart that already belongs to another merchant is left
// untouched so a browser retry cannot silently replace an in-progress order.
func (s *Store) AddCartItem(input CartAddInput) (Cart, error) {
	return s.withCartWrite(func(db *DB) (Cart, error) {
		var item MenuItem
		for _, candidate := range db.MenuItems {
			if candidate.ID == input.MenuItemID {
				item = candidate
				break
			}
		}
		if item.ID == "" {
			return Cart{}, errNotFound
		}
		if !item.Available {
			return Cart{}, errConflict
		}

		cartIndex := -1
		for i := range db.Carts {
			if db.Carts[i].UserID == input.UserID {
				cartIndex = i
				break
			}
		}
		if cartIndex >= 0 && db.Carts[cartIndex].MerchantID != item.MerchantID {
			return Cart{}, errCartMerchantMismatch
		}

		cart := Cart{ID: newID("cart"), UserID: input.UserID, MerchantID: item.MerchantID}
		if cartIndex >= 0 {
			cart = db.Carts[cartIndex]
		}
		merged := false
		for i := range cart.Items {
			if cart.Items[i].MenuItemID == item.ID {
				cart.Items[i].Quantity += input.Quantity
				cart.Items[i].Name = item.Name
				cart.Items[i].Price = item.Price
				merged = true
				break
			}
		}
		if !merged {
			cart.Items = append(cart.Items, CartItem{
				MenuItemID: item.ID, Name: item.Name, Price: item.Price, Quantity: input.Quantity,
			})
		}
		cart.UpdatedAt = now()
		if cartIndex >= 0 {
			db.Carts[cartIndex] = cart
		} else {
			db.Carts = append(db.Carts, cart)
		}
		return cart, nil
	})
}

func (s *Store) SaveCart(c Cart) error {
	return s.withWrite(func(db *DB) error {
		c.UpdatedAt = now()
		for i := range db.Carts {
			if db.Carts[i].UserID == c.UserID {
				c.ID = db.Carts[i].ID
				db.Carts[i] = c
				return nil
			}
		}
		db.Carts = append(db.Carts, c)
		return nil
	})
}

func (s *Store) DeleteCart(userID string) {
	_ = s.withWrite(func(db *DB) error {
		for i := range db.Carts {
			if db.Carts[i].UserID == userID {
				db.Carts = append(db.Carts[:i], db.Carts[i+1:]...)
				return nil
			}
		}
		return nil
	})
}

// --- Orders ---

func (s *Store) CreateOrder(o Order) error {
	return s.withWrite(func(db *DB) error {
		db.Orders = append(db.Orders, o)
		return nil
	})
}

func (s *Store) Order(id string) (Order, error) {
	var found Order
	var ok bool
	s.withRead(func(db *DB) {
		for _, o := range db.Orders {
			if o.ID == id {
				found = o
				ok = true
				return
			}
		}
	})
	if !ok {
		return found, errNotFound
	}
	return found, nil
}

func (s *Store) OrdersByUser(userID string) []Order {
	var out []Order
	s.withRead(func(db *DB) {
		for _, o := range db.Orders {
			if o.UserID == userID {
				out = append(out, o)
			}
		}
	})
	return out
}

func (s *Store) OrdersByMerchant(merchantID string) []Order {
	var out []Order
	s.withRead(func(db *DB) {
		for _, o := range db.Orders {
			if o.MerchantID == merchantID {
				out = append(out, o)
			}
		}
	})
	return out
}

// UpdateOrder applies fn to the order and persists it. fn may mutate o freely.
func (s *Store) UpdateOrder(id string, fn func(o *Order)) error {
	return s.withWrite(func(db *DB) error {
		for i := range db.Orders {
			if db.Orders[i].ID == id {
				fn(&db.Orders[i])
				db.Orders[i].UpdatedAt = now()
				return nil
			}
		}
		return errNotFound
	})
}
