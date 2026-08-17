# get-eat 外卖点餐系统

一个用 Go + 原生 HTML/JS 实现的外卖点餐系统：商家管理菜单（CRUD）、用户管理、购物车、订单全生命周期（下单/接单/制作/配送/完成）、订单状态实时推送、订单评价。数据以 JSON 文件持久化，模拟餐厅接单与配送流程。

## 运行

```bash
go run .                  # 默认 :8090，数据存到 ./data.json
# 或指定端口/数据文件
PORT=9000 DATA_FILE=my.json go run .
# 重新种子化演示数据（先删除 data.json 或 SEED=0 跳过）
rm data.json && go run .
```

打开 http://localhost:8090

## 演示账号

| 账号 | 密码 | 角色 |
|------|------|------|
| `customer` | `123456` | 顾客 |
| `merchant` | `123456` | 商家 |

首次启动会自动播种一家「饿了么·快乐餐厅」和 8 道菜。也可自行注册顾客/商家。

## 功能

- **商家管理**：商家注册即创建店铺资料；可编辑店名/介绍/地址/电话。
- **菜单 CRUD**：商家可新增/编辑/删除/上下架菜品，含名称、描述、价格、分类。
- **用户管理**：注册（顾客/商家）、登录、会话 Cookie 鉴权；商家后台可见用户清单与统计。
- **购物车**：加入/改数量/清空；**限制只能装同一商家**的商品，跨商家会被拒绝。下单时按实时菜单价重新校验价格与在售状态。
- **订单生命周期**：
  - 顾客下单 → `pending`（待接单）
  - 商家接单 → `accepted`（已接单）
  - 开始制作 → `preparing`（制作中）
  - 出餐配送 → `delivering`（配送中）
  - 确认送达 → `completed`（已完成）
  - 顾客/商家可取消（仅 pending/accepted 阶段）
- **实时更新**：基于 SSE（Server-Sent Events）推送，前端订阅 `/api/events`，订单每次状态变化都即时广播给所有在线客户端，并带 15s 心跳保活。
- **自动模拟配送**：后台 Simulator 每 5s 扫描，把处于 `accepted/preparing/delivering` 的订单按设定停留时间自动推进（分别 8s/15s/20s），`pending` 不自动推进——必须商家手动接单。
- **订单评价**：订单完成后顾客可评分（1-5 星）+ 评论，仅可评一次，重复评价/未完成订单会被拒绝。
- **权限与隔离**：未登录 401；顾客访问商家接口 403；商家只能操作自己店铺的订单和菜单，跨店操作返回「订单不存在」。

## 项目结构

```
get-eat/
├── main.go                  # 入口、路由注册、SSE/模拟器启动
├── models.go                # 数据模型、状态机、标签
├── store.go                  # 线程安全的 JSON 文件存储（原子写）
├── queries.go                # 增删改查数据访问层
├── auth.go                   # bcrypt 密码、会话、中间件、ID 生成
├── events.go                 # SSE 事件广播 hub
├── simulator.go              # 订单状态自动推进模拟器
├── handlers.go               # 公共工具 + 认证处理器
├── handlers_menu.go          # 商家/菜单 API
├── handlers_cart_order.go    # 购物车 + 订单 + 状态流转
├── handlers_review_sse.go    # 评价 + SSE 流
├── seed.go                   # 演示数据播种
├── index.html                # 单页前端（HTML/CSS/JS，无依赖）
├── go.mod / go.sum
└── data.json                 # 运行后生成，数据持久化
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/register` | 注册（body: username/password/role/name） |
| POST | `/api/login` | 登录 |
| POST | `/api/logout` | 登出 |
| GET  | `/api/me` | 当前用户 |
| GET  | `/api/merchants` | 商家列表（?q= 搜索） |
| GET  | `/api/merchants/{id}` | 商家 + 菜单 |
| GET/POST | `/api/my-merchant` / `/api/my-merchant/update` | 商家资料 |
| GET/POST | `/api/menu-items` | 菜单列表/新增 |
| GET/PUT/DELETE | `/api/menu-items/{id}` | 菜单详情/改/删 |
| GET/POST | `/api/cart` `/api/cart/items` `/api/cart/update` `/api/cart/clear` | 购物车 |
| GET  | `/api/orders` | 顾客的订单列表 |
| POST | `/api/orders/create` | 下单 |
| GET  | `/api/orders/merchant` | 商家订单列表 |
| POST | `/api/orders/accept/{id}` | 接单 |
| POST | `/api/orders/cook/{id}` | 开始制作 |
| POST | `/api/orders/deliver/{id}` | 出餐配送 |
| POST | `/api/orders/complete/{id}` | 确认送达 |
| POST | `/api/orders/cancel/{id}` | 取消 |
| POST | `/api/orders/{id}/review` | 评价 |
| GET  | `/api/events` | SSE 实时事件流 |
| GET  | `/api/admin/users` | 用户列表 |

## 设计要点

- **存储**：单个 `data.json`，写时先写 `.tmp` 再 `rename` 保证原子性；读写由 `sync.RWMutex` 保护。
- **会话**：服务端内存 SessionStore + HttpOnly Cookie，密码用 bcrypt 哈希。
- **状态机**：`canTransition` 显式定义合法流转，非法操作返回 409；`pending` 必须人工接单，其余可自动推进，模拟真实餐厅节奏。
- **实时性**：SSE 而非轮询；事件 hub 用带缓冲 channel，慢客户端非阻塞丢弃，避免拖垮广播。
- **价格一致性**：下单时按菜单实时价重算总价，避免购物车价格过期。
