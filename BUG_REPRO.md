# 缺陷复现说明

## 缺陷现象
运营发现有用户能给自己从没下过的已完成订单提交五星评价，订单页上的评价就被覆盖了。文件先不要改，帮我定位这个越权是怎么发生的。

## 触发方式
# 1. 进入外卖项目；保持源码不变以复现越权评价。
cd /workplace/get-eat
# 2. target-verify：以非订单所有者身份评价已完成订单，预期暴露不应得到的 200 响应。
go test -v . -run '^TestOnlyOrderOwnerCanSubmitReview$' -count=20
# 3. 再运行一次聚焦用例，保留一份完整且可定位的失败输出。
go test -v . -run '^TestOnlyOrderOwnerCanSubmitReview$' -count=1

## 触发后的实际错误输出

```text
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
=== RUN   TestOnlyOrderOwnerCanSubmitReview
    review_owner_test.go:38: outsider review status = 200, want 409; body={"id":"order-completed","user_id":"customer-owner","merchant_id":"merchant-1","items":null,"total_price":0,"address":"","phone":"","note":"","status":"completed","timeline":null,"review":{"rating":5,"comment":"不是我的订单","created_at":1786934519},"created_at":0,"updated_at":0,"merchant_name":"","status_label":"已完成"}
--- FAIL: TestOnlyOrderOwnerCanSubmitReview (0.00s)
FAIL
FAIL	get-eat	1.024s
FAIL
```
