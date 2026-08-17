package main

// seedDemo populates the store with sample merchants, menus, and accounts on
// first run (empty data file), so the system is usable immediately.
//
// Demo accounts (password for all: 123456):
//   customer / 123456   — a customer
//   merchant / 123456   — owner of "饿了么·快乐餐厅"
func seedDemo(store *Store) {
	if len(store.snapshot().Users) > 0 {
		return // already seeded
	}

	// --- Customer ---
	custPW, _ := hashPassword("123456")
	customer := User{
		ID: newID("user"), Username: "customer", PasswordHash: custPW,
		Role: RoleCustomer, CreatedAt: now(),
	}
	_ = store.CreateUser(customer)

	// --- Merchant + owner ---
	merchPW, _ := hashPassword("123456")
	owner := User{
		ID: newID("user"), Username: "merchant", PasswordHash: merchPW,
		Role: RoleMerchant, CreatedAt: now(),
	}
	_ = store.CreateUser(owner)

	merchant := Merchant{
		ID: newID("merch"), OwnerID: owner.ID,
		Name:        "饿了么·快乐餐厅",
		Description: "家常菜、盖饭、饮品，新鲜现做，30分钟必达",
		Address:     "科技园路 8 号",
		Phone:       "138-0000-0001",
		CreatedAt:   now(),
	}
	_ = store.CreateMerchant(merchant)

	// --- Menu ---
	type seedItem struct {
		name, desc, category string
		price                float64
	}
	items := []seedItem{
		{"红烧牛肉盖饭", "牛腩慢炖两小时，配时蔬与米饭", "盖饭", 32},
		{"宫保鸡丁盖饭", "鸡腿肉、花生、干辣椒，微辣", "盖饭", 28},
		{"番茄炒蛋盖饭", "家常番茄炒蛋，下饭神器", "盖饭", 22},
		{"鱼香肉丝", "川味鱼香汁，配米饭", "炒菜", 26},
		{"麻婆豆腐", "嫩豆腐、牛肉末、花椒", "炒菜", 20},
		{"可乐", "冰镇可口可乐 330ml", "饮品", 5},
		{"酸梅汤", "现熬酸梅汤，解腻", "饮品", 8},
		{"紫菜蛋花汤", "清淡暖胃", "汤品", 6},
	}
	for _, it := range items {
		_ = store.CreateMenuItem(MenuItem{
			ID: newID("item"), MerchantID: merchant.ID,
			Name: it.name, Description: it.desc, Price: it.price,
			Category: it.category, Available: true, CreatedAt: now(),
		})
	}
}
