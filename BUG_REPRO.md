# 缺陷复现说明

## 缺陷现象
顾客购物车里已经有 A 店的菜时，再点 B 店菜品会把原来的内容悄悄换成 B 店的，结算很容易下错店。请修复跨店加购必须被拒绝、并且原购物车不能被改掉的问题。

## 触发方式
# 1. 进入外卖项目；后续命令在项目根目录执行。
cd /workplace/get-eat
# 2. target-verify：重复检查跨店加购应返回 400，且 A 店购物车内容仍保留。
go test -race -v . -run '^TestAddingSecondMerchantItemKeepsOriginalCart$' -count=20
# 3. 检查购物车、订单和评价相关代码没有出现新的项目级回归。
go test ./...

## 触发后的实际错误输出

```text
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_a835efe08fab5777afaac355502736bb","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_686366bae5795d494ba88acedd13964b","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_f6c7d9008f44a548cd96173414a7543c","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_efbfc8c67e9ead47e7960b4d5a714cd7","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_fbe9d9645aba1a346182307d6d1957b4","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_dbcb403dbaa3d639337fa07bc0e030ca","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.01s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_9a5cfdb1bffd59f476607537103a9cd1","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_2153736c8e5ce3b0c9a2d2254d4f88c0","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_2d7fb4e093b751e6a684d0cfa1238d8a","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_7fce5d9484927c15eaf756005737b0d1","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_2fb3719c0c41fd991b36f8f6118e9ef5","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_a9c3804702dafd8d436e101758d1c946","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_88948e60b187f5784b8ee4ddeb42d1af","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_bb760c516e2ad8ed4177b4fa878a2694","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_a4ec4f5175c131b03eefa9c742594ee4","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_55faa24f785521356dd7228c39f23157","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_f3ff2252e777767a4cf14e889a088987","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_b6f4652814e8c7c867f6cdfdc4c54d1d","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_7e67445270778014a5f2f90178588125","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
=== RUN   TestAddingSecondMerchantItemKeepsOriginalCart
    cart_merchant_test.go:53: cross-merchant add status = 200, want 400; body={"id":"cart_c86da9933f76360107004fe3036cc47c","user_id":"customer-1","merchant_id":"merchant-b","items":[{"menu_item_id":"item-b","name":"B 店面条","price":18,"quantity":1}],"updated_at":0}
--- FAIL: TestAddingSecondMerchantItemKeepsOriginalCart (0.00s)
FAIL
FAIL	get-eat	0.074s
FAIL
```
