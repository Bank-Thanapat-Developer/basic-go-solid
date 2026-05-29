# Tutorial: เขียน Go ตามหลัก SOLID ด้วย Fiber v2 + GORM + PostgreSQL

> **ผู้อ่านควรรู้อะไรมาก่อน**: Go syntax พื้นฐาน, HTTP/REST, SQL พื้นฐาน
> **ใช้เวลา**: ~45 นาที อ่าน + ทดลองรัน
> **เป้าหมาย**: หลังจบบทเรียน คุณจะออกแบบ Go service ที่แยก layer ชัดเจน
> ทดสอบง่าย เปลี่ยน framework หรือ DB ได้โดยไม่ต้องแก้ business logic

---

## สารบัญ

1. [SOLID คืออะไร อธิบายภาษาคน](#1-solid-คืออะไร-อธิบายภาษาคน)
2. [ภาพรวมโครงสร้างโปรเจ็ค](#2-ภาพรวมโครงสร้างโปรเจ็ค)
3. [Database schema](#3-database-schema)
4. [Step 1 — Init project](#step-1--init-project)
5. [Step 2 — Docker compose + PostgreSQL](#step-2--docker-compose--postgresql)
6. [Step 3 — Config + Database connection](#step-3--config--database-connection)
7. [Step 4 — Domain models](#step-4--domain-models)
8. [Step 5 — DTOs และ validation](#step-5--dtos-และ-validation)
9. [Step 6 — Repository layer (DIP + ISP + LSP)](#step-6--repository-layer-dip--isp--lsp)
10. [Step 7 — Service layer (SRP + business logic)](#step-7--service-layer-srp--business-logic)
11. [Step 8 — Handler + Router (Fiber v2)](#step-8--handler--router-fiber-v2)
12. [Step 9 — main.go (composition root)](#step-9--maingo-composition-root)
13. [Step 10 — รัน server และ test API ด้วย curl](#step-10--รัน-server-และ-test-api-ด้วย-curl)
14. [Step 11 — Unit test service ด้วย mock](#step-11--unit-test-service-ด้วย-mock)
15. [ตัวอย่าง code ที่ผิด SOLID แล้ว refactor](#ตัวอย่าง-code-ที่ผิด-solid-แล้ว-refactor)
16. [Best practices สำคัญ](#best-practices-สำคัญ)

---

## 1) SOLID คืออะไร อธิบายภาษาคน

SOLID คือชุดหลัก 5 ข้อที่ Robert C. Martin (Uncle Bob) สรุปไว้ ใช้ออกแบบ code
ให้ "เปลี่ยนทีหลังไม่เจ็บ" จุดสำคัญคือทุกข้อพูดเรื่องเดียวกัน: **ลดการผูกติด
(coupling) และเพิ่มความสามารถในการเปลี่ยนของชิ้นใดชิ้นหนึ่งโดยไม่กระทบของอื่น**

### S — Single Responsibility Principle (SRP)

> "หนึ่ง struct / package / function ควรมีเหตุผลให้แก้แค่เหตุผลเดียว"

ในระบบของเรา:
- **Handler** ผิดถ้ามี business logic → handler เปลี่ยนเพราะ HTTP เปลี่ยนเท่านั้น
- **Service** ผิดถ้าไปคุยกับ DB ตรง ๆ → service เปลี่ยนเพราะ business rule เปลี่ยน
- **Repository** ผิดถ้าไปยุ่งกับ JSON → repository เปลี่ยนเพราะ schema/SQL เปลี่ยน

**ตัวอย่างใน code**: `internal/service/order_service.go` รู้แค่ "place order ต้องเช็ค stock
สร้าง order item คำนวณ total" — ไม่รู้ว่า DB ชื่ออะไร ไม่รู้ว่า HTTP request หน้าตายังไง

### O — Open/Closed Principle (OCP)

> "เปิดให้ขยาย แต่ปิดการแก้ของเดิม"

ตัวอย่างคลาสสิก: ถ้าวันหนึ่งต้องเพิ่ม **payment method** ใหม่ (PromptPay, Stripe, COD)
เราไม่ควรไปเปิดไฟล์ `order_service.go` แล้วเขียน `if paymentType == "promptpay" ...`
แต่ควรสร้าง `PaymentProcessor` interface แล้วเพิ่ม implementation ใหม่เข้ามาแทน

```go
// ปัจจุบัน — ถ้าจะเพิ่ม payment method ก็แค่เพิ่ม struct ใหม่
type PaymentProcessor interface {
    Charge(ctx context.Context, amount float64, ref string) error
}

type promptPay struct{ client *http.Client }
type stripeProcessor struct{ apiKey string }
type cashOnDelivery struct{}
```

Service รับ `PaymentProcessor` เป็น dependency → ขยายได้โดยไม่ต้องแก้ service เดิม

### L — Liskov Substitution Principle (LSP)

> "Subtype/implementation ใด ๆ ต้องแทนกันได้โดยไม่ทำลายโปรแกรม"

ในโปรเจ็คนี้ `ProductRepository` คือ interface
`gormProductRepository` คือ implementation จริงด้วย GORM
แต่เราเขียน `fakeProductRepo` (in-memory) ไว้ใน test และมันแทนกันได้ 100%
— service ทำงานถูกต้องเหมือนกันทั้งคู่ ไม่มีพฤติกรรมแปลก ๆ ที่เฉพาะ GORM

ถ้าพรุ่งนี้เปลี่ยนเป็น MongoDB → เขียน `mongoProductRepository` แล้ว swap ใน `main.go` จบ

### I — Interface Segregation Principle (ISP)

> "client ไม่ควรถูกบังคับให้พึ่ง method ที่มันไม่ใช้"

อย่ามี `MegaRepository` ที่มี 30 method แล้วบังคับให้ service ทุกตัวพึ่งทั้งหมด
แยก interface ให้เล็กตาม use case:

```go
type ProductRepository interface { Create / FindByID / List / Update / Delete }
type OrderRepository   interface { CreateWithItems / FindByID }
```

`OrderService` ใช้ `OrderRepository` + `ProductRepository` แต่ไม่รู้จัก method
อื่นที่ไม่ได้ใช้ — เปลี่ยน contract ทีหลังกระทบแค่ตัวที่เกี่ยวข้องจริง ๆ

### D — Dependency Inversion Principle (DIP)

> "Module ระดับสูงไม่ควรพึ่งระดับล่าง ทั้งคู่ควรพึ่ง abstraction"

แปลเป็นไทย: **service ห้าม `import gorm.io/gorm`**
service `import "internal/repository"` แล้วใช้ตัวที่เป็น `interface`
ตอน wire ใน `main.go` เราค่อยส่ง implementation จริง (GORM) เข้าไป

ผลลัพธ์ที่ได้:
- ทดสอบ service ด้วย mock ได้ไม่ต้องเปิด DB
- เปลี่ยน DB หรือ ORM ได้โดยไม่แตะ business logic
- โครงสร้างชัดว่า "ใครเป็นเจ้าของ rule ใครเป็นแค่ adapter"

---

## 2) ภาพรวมโครงสร้างโปรเจ็ค

```
basic_solid/
├── cmd/api/main.go              ← composition root
├── internal/
│   ├── config/                  ← env config
│   ├── database/                ← GORM bootstrap (เดียวที่ import driver)
│   ├── domain/                  ← entity ล้วน ๆ + พฤติกรรมเล็ก ๆ บน entity
│   ├── dto/                     ← request/response + validate tag
│   ├── repository/              ← interfaces (port) + GORM impl (adapter)
│   ├── service/                 ← use cases + tests
│   ├── handler/                 ← Fiber adapters (thin)
│   └── router/                  ← ผูก route
├── pkg/
│   ├── apperr/                  ← error type ไม่ผูก HTTP
│   └── response/                ← JSON envelope + map → status
└── migrations/001_init.sql      ← schema
```

**ทิศทาง dependency** (ลูกศรอ่านว่า "พึ่งพา"):

```
handler  →  service  →  repository (interface)
                              ↑
                        gorm impl (concrete)
   ↑                                 ↑
   └────────── main.go (wire ทุกอย่างเข้าด้วยกัน) ──┘
```

- ลูกศรชี้ลงเสมอ
- ไม่มีลูกศรชี้กลับขึ้น (`service` ห้ามรู้จัก `handler`, `repository` ห้ามรู้จัก `service`)
- ตรงนี้แหละคือ DIP ในเชิงโครงสร้าง

---

## 3) Database schema

```sql
CREATE TABLE users (
  id BIGSERIAL PRIMARY KEY,
  email VARCHAR(255) UNIQUE NOT NULL,
  name  VARCHAR(255) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE products (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  price NUMERIC(12,2) NOT NULL CHECK (price >= 0),
  stock INTEGER NOT NULL CHECK (stock >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE orders (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id),
  total_amount NUMERIC(14,2) NOT NULL CHECK (total_amount >= 0),
  status VARCHAR(32) NOT NULL DEFAULT 'pending',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE order_items (
  id BIGSERIAL PRIMARY KEY,
  order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  product_id BIGINT NOT NULL REFERENCES products(id),
  quantity INTEGER NOT NULL CHECK (quantity > 0),
  unit_price NUMERIC(12,2) NOT NULL CHECK (unit_price >= 0),
  subtotal NUMERIC(14,2) NOT NULL CHECK (subtotal >= 0)
);
```

หมายเหตุสำคัญ:
- เก็บ `unit_price` ใน `order_items` ด้วย ไม่ใช้ราคาปัจจุบันของสินค้าตอนเรียก
  เพราะ "ราคาขณะซื้อ" คือข้อเท็จจริงเชิงประวัติศาสตร์ ราคาสินค้าเปลี่ยนได้
- มี `CHECK` constraint ทุกฟิลด์ที่มีค่าต่ำสุดเชิงธุรกิจ (price/stock/quantity ≥ 0)
- โปรเจ็คนี้ใช้ SQL migration file (`migrations/001_init.sql`) ไม่ใช้ `AutoMigrate`
  ของ GORM เพราะ production จริง migration ต้อง review ได้

---

## Step 1 — Init project

```bash
mkdir basic_solid && cd basic_solid
go mod init github.com/<your-org>/basic_solid
```

ในโปรเจ็คนี้ module name คือ `github.com/komgriptech/basic_solid` ดู `go.mod`

**เกี่ยวกับ SOLID ยังไง?**
การวาง module + directory ตั้งแต่ต้น = วาง dependency graph ตั้งแต่ต้น
ถ้าวางผิดทีหลังจะ refactor ทั้ง package เพราะ Go ไม่ยอมให้มี circular import
— Go บังคับเราให้คิด layer ตั้งแต่ขั้นแรก

---

## Step 2 — Docker compose + PostgreSQL

ใช้ Postgres ใน container เพื่อให้ "เปิดเครื่องใหม่ทุกคนรันได้เหมือนกัน"

```yaml
# docker-compose.yml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: basic_solid
    ports: ["5432:5432"]
    volumes:
      - basic_solid_pgdata:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d:ro
volumes:
  basic_solid_pgdata:
```

**Trick**: mount `./migrations` ไป `/docker-entrypoint-initdb.d` Postgres
จะรันไฟล์ `.sql` ทุกไฟล์ตอน container ถูกสร้าง **ครั้งแรก** (volume ยังว่าง)
ลบ volume เมื่อไรก็เริ่มใหม่: `docker compose down -v`

```bash
make db-up         # เปิด postgres
make db-logs       # ดู log
```

---

## Step 3 — Config + Database connection

ดูไฟล์ [`internal/config/config.go`](./internal/config/config.go) และ
[`internal/database/postgres.go`](./internal/database/postgres.go)

**กฎเหล็ก**:
- มีแค่ `internal/database/postgres.go` เท่านั้นที่ `import gorm.io/driver/postgres`
- layer อื่นรู้แค่ `*gorm.DB` หรือ (ดีกว่า) รู้แค่ repository interface

```go
db, err := gorm.Open(postgres.Open(opts.DSN), &gorm.Config{
    SkipDefaultTransaction: true,
    PrepareStmt:            true,
})
sqlDB.SetMaxOpenConns(100)
sqlDB.SetMaxIdleConns(10)
sqlDB.SetConnMaxLifetime(time.Hour)
```

ทำไมต้องตั้ง pool? Postgres ไม่ใช่ stateless — ทุก connection กิน RAM ฝั่ง DB
ตั้งไว้บนสุดจะถูก reject ตั้งแต่ DB → กันระบบล่ม

---

## Step 4 — Domain models

`internal/domain/product.go`

```go
type Product struct {
    ID          uint64
    Name        string
    Description string
    Price       float64
    Stock       int
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

func (p *Product) HasEnoughStock(qty int) bool { return p.Stock >= qty }
```

จุดที่อยากให้สังเกต:
- มี method `HasEnoughStock` อยู่บน entity เอง — เป็น domain rule ที่ test ง่ายมาก
  (ไม่ต้องมี DB / HTTP / mock อะไรเลย)
- **โปรเจ็คนี้แชร์ struct เดียวระหว่าง domain กับ persistence** เพื่อความเรียบง่าย
  (มี tag GORM อยู่ใน domain struct) ถ้าโปรเจ็คใหญ่ขึ้นค่อยแยกเป็น `persistence.ProductModel`
  ต่างหากแล้วเขียน mapper

**SOLID อย่างไร**: SRP — entity รับผิดชอบเรื่อง "ตัวมันเองพร้อมขายมั้ย" ไม่ได้คุยกับ DB

---

## Step 5 — DTOs และ validation

`internal/dto/product.go`

```go
type CreateProductRequest struct {
    Name        string  `json:"name"        validate:"required,min=1,max=255"`
    Description string  `json:"description" validate:"max=2000"`
    Price       float64 `json:"price"       validate:"required,gt=0"`
    Stock       int     `json:"stock"       validate:"gte=0"`
}
```

**ทำไมต้องมี DTO แยกจาก domain?**
- ป้องกัน "JSON ไหลทะลุไปถึง DB" — client ใส่ field `id`, `created_at` มาเองไม่ได้
- API เปลี่ยน schema ไม่ตรงกับ DB ได้ เช่น API เรียก `productPrice` แต่ DB ใช้ `price`
- validate tag อยู่ที่ transport layer ตามหน้าที่ — ไม่ปนใน domain

**SOLID อย่างไร**: SRP — DTO มีหน้าที่เดียวคือ "describe the wire format"

---

## Step 6 — Repository layer (DIP + ISP + LSP)

`internal/repository/product_repository.go`

```go
type ProductRepository interface {
    Create(ctx context.Context, p *domain.Product) error
    FindByID(ctx context.Context, id uint64) (*domain.Product, error)
    List(ctx context.Context) ([]domain.Product, error)
    Update(ctx context.Context, p *domain.Product) error
    Delete(ctx context.Context, id uint64) error
}

type gormProductRepository struct{ db *gorm.DB }

func NewGormProductRepository(db *gorm.DB) ProductRepository {
    return &gormProductRepository{db: db}
}
```

ที่เป็นหัวใจ:
- **return type ของ constructor เป็น `interface`** (ไม่ใช่ `*gormProductRepository`)
  ทำให้ caller ใช้ผ่าน abstraction เสมอ
- struct ที่ implement เป็นตัวเล็ก lowercase — ภายนอก package เห็นแค่ interface

### LSP ในของจริง: order repository ใช้ทรานแซกชัน + atomic stock update

```go
func (r *gormOrderRepository) CreateWithItems(ctx context.Context, order *domain.Order) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        for i := range order.Items {
            item := &order.Items[i]
            // ลด stock เฉพาะถ้ายังพอ ใช้ statement เดียวกันทั้ง check + update
            res := tx.Model(&domain.Product{}).
                Where("id = ? AND stock >= ?", item.ProductID, item.Quantity).
                UpdateColumn("stock", gorm.Expr("stock - ?", item.Quantity))
            if res.RowsAffected == 0 {
                return apperr.New(apperr.KindConflict, "insufficient stock")
            }
        }
        return tx.Create(order).Error
    })
}
```

ทำไมต้องเขียนแบบนี้?
- ถ้าทำ `SELECT stock → if enough → UPDATE` ที่ service จะมี **race condition**
  สอง request พร้อมกันอาจอ่าน stock = 1 ทั้งคู่แล้วลดเป็น 0, -1
- `UPDATE ... WHERE stock >= ?` ทำในคำสั่งเดียว Postgres ล็อก row ให้
  ถ้า stock ไม่พอจะคืน `RowsAffected = 0` → เรา return error

**เกี่ยวกับ SOLID อย่างไร?** SRP — repository เป็นเจ้าของ "นโยบายเชิง atomic ของ DB"
service ไม่ต้องรู้ว่าเบื้องหลังใช้ transaction หรือ optimistic locking — มันรู้แค่
"ฉันโยน order ให้ ถ้า stock ไม่พอจะได้ error กลับมา"

---

## Step 7 — Service layer (SRP + business logic)

`internal/service/order_service.go`

```go
type OrderService interface {
    Create(ctx context.Context, req dto.CreateOrderRequest) (*domain.Order, error)
    GetByID(ctx context.Context, id uint64) (*domain.Order, error)
}

type orderService struct {
    orderRepo   repository.OrderRepository
    productRepo repository.ProductRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository) OrderService {
    return &orderService{orderRepo: orderRepo, productRepo: productRepo}
}
```

ลำดับการคิด business logic:
1. อ่าน product แต่ละชิ้นเพื่อรู้ราคา + stock ปัจจุบัน
2. ตรวจ stock เบื้องต้น (เพื่อ fail-fast ก่อนเปิด transaction)
3. คำนวณ subtotal + total พร้อม snapshot ราคา
4. ส่งทั้ง order ให้ repo (repo เป็นคนเปิด tx + atomic stock update)

**SOLID อย่างไร**:
- SRP: service พูดเรื่องเดียว = "วิธีคำนวณ order"
- DIP: service พึ่ง interface ทั้งคู่ ไม่มี import GORM, ไม่มี import Fiber
- OCP: ถ้าวันหนึ่งต้องเพิ่ม "ส่วนลด VIP" → เพิ่ม `DiscountStrategy` interface
  inject เข้ามา ไม่ต้องแก้ core logic

---

## Step 8 — Handler + Router (Fiber v2)

Handler ที่ดี = **thin**: parse → validate → call service → format response

`internal/handler/product_handler.go`

```go
func (h *ProductHandler) Create(c *fiber.Ctx) error {
    var req dto.CreateProductRequest
    if err := c.BodyParser(&req); err != nil {
        return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "invalid request body", err))
    }
    if err := h.validator.Struct(req); err != nil {
        return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "validation failed", err))
    }
    p, err := h.svc.Create(c.UserContext(), req)
    if err != nil {
        return response.WriteError(c, err)
    }
    return response.Created(c, toProductResponse(p))
}
```

จุดที่อยากให้สังเกต:
- `c.UserContext()` — Fiber v2 มี method นี้ให้ ส่ง `context.Context` มาตรฐานไป
  ทำให้ service / repo สามารถ cancel/timeout ผ่าน context ได้
- `response.WriteError` map error → HTTP status code ที่เดียว
- ไม่มี if-else เรื่อง business logic ใน handler **เลย**

`internal/router/router.go`

```go
api := app.Group("/api/v1")
products := api.Group("/products")
products.Post("/",    d.Products.Create)
products.Get("/",     d.Products.List)
products.Get("/:id",  d.Products.GetByID)
products.Put("/:id",  d.Products.Update)
products.Delete("/:id", d.Products.Delete)
```

---

## Step 9 — main.go (composition root)

`cmd/api/main.go` คือ **ที่เดียว** ที่รู้จักทุก concrete type
ทุก wire ของ dependency เกิดที่นี่ — ที่อื่นพึ่งแต่ interface

```go
productRepo := repository.NewGormProductRepository(db)
orderRepo   := repository.NewGormOrderRepository(db)

productSvc  := service.NewProductService(productRepo)
orderSvc    := service.NewOrderService(orderRepo, productRepo)

productHandler := handler.NewProductHandler(productSvc, v)
orderHandler   := handler.NewOrderHandler(orderSvc, v)

app := fiber.New(...)
router.Register(app, router.Deps{Products: productHandler, Orders: orderHandler})
```

อ่านไล่จากบนลงล่างจะเห็น **ทิศทาง dependency ทั้งหมด** ของ app ได้ใน 6 บรรทัด

**SOLID อย่างไร**: DIP เต็มที่ — production wire GORM, ใน test wire mock — ตัว
service/handler ไม่รู้สึกอะไรเลย

---

## Step 10 — รัน server และ test API ด้วย curl

```bash
make db-up
make run
# -> listening on :8080
```

### สร้างสินค้า

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Coffee",
    "description": "Hot black coffee",
    "price": 80,
    "stock": 100
  }'
```

ตัวอย่างผลลัพธ์:

```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "Coffee",
    "description": "Hot black coffee",
    "price": 80,
    "stock": 100
  }
}
```

### ดูรายการสินค้า

```bash
curl http://localhost:8080/api/v1/products
```

### ดูสินค้าเฉพาะตัว

```bash
curl http://localhost:8080/api/v1/products/1
```

### แก้ไขสินค้า (partial update)

```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H 'Content-Type: application/json' \
  -d '{ "price": 90, "stock": 80 }'
```

### ลบสินค้า

```bash
curl -i -X DELETE http://localhost:8080/api/v1/products/1
# HTTP/1.1 204 No Content
```

### สร้างคำสั่งซื้อ (มี user_id=1 ถูก seed ไว้แล้ว)

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": 1,
    "items": [
      { "product_id": 1, "quantity": 2 }
    ]
  }'
```

ผลลัพธ์:

```json
{
  "success": true,
  "data": {
    "id": 1,
    "user_id": 1,
    "total_amount": 180,
    "status": "confirmed",
    "items": [
      { "product_id": 1, "quantity": 2, "unit_price": 90, "subtotal": 180 }
    ]
  }
}
```

ตรวจว่า stock ลดจริง:

```bash
curl http://localhost:8080/api/v1/products/1
# stock จากเดิม 80 → 78
```

### กรณี stock ไม่พอ

```bash
curl -i -X POST http://localhost:8080/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"items":[{"product_id":1,"quantity":99999}]}'
# HTTP/1.1 409 Conflict
# {"success":false,"error":"insufficient stock for product Coffee"}
```

### Flow ทั้งหมดของ 1 request

```
Client
  │  HTTP POST /api/v1/orders
  ▼
┌──────────────────────────────────────────────────────────┐
│ Fiber middleware (recover → logger → cors)               │
└──────────────────────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────────────────────┐
│ Router  →  OrderHandler.Create(c)                        │
│   1. c.BodyParser → dto.CreateOrderRequest               │
│   2. validator.Struct(req)                               │
│   3. svc.Create(ctx, req)                                │
└──────────────────────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────────────────────┐
│ OrderService.Create                                      │
│   1. loop items → productRepo.FindByID                   │
│   2. HasEnoughStock check (fail-fast)                    │
│   3. คำนวณ subtotal + total + snapshot ราคา               │
│   4. orderRepo.CreateWithItems(ctx, order)               │
└──────────────────────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────────────────────┐
│ gormOrderRepository.CreateWithItems                      │
│   BEGIN                                                  │
│     UPDATE products SET stock = stock - q                │
│       WHERE id = ? AND stock >= q                        │
│     INSERT INTO orders ...                               │
│     INSERT INTO order_items ...                          │
│   COMMIT                                                 │
└──────────────────────────────────────────────────────────┘
  │
  ▲  *.OrderResponse + 201 Created
  │
Client
```

---

## Step 11 — Unit test service ด้วย mock

โครงสร้าง SOLID ที่วางไว้ทำให้เขียน test ได้โดย "ไม่ต้องมี DB"
ดูไฟล์ [`internal/service/order_service_test.go`](./internal/service/order_service_test.go)
และ [`internal/service/product_service_test.go`](./internal/service/product_service_test.go)

ตัวอย่างย่อ:

```go
type mockProductRepo struct{ mock.Mock }

func (m *mockProductRepo) FindByID(ctx context.Context, id uint64) (*domain.Product, error) {
    args := m.Called(ctx, id)
    if p := args.Get(0); p != nil {
        return p.(*domain.Product), args.Error(1)
    }
    return nil, args.Error(1)
}
// ... method อื่น ๆ

func TestOrderService_Create_InsufficientStock(t *testing.T) {
    productRepo := new(mockProductRepo)
    productRepo.On("FindByID", mock.Anything, uint64(1)).
        Return(&domain.Product{ID: 1, Name: "Coffee", Price: 80, Stock: 1}, nil)

    svc := service.NewOrderService(new(mockOrderRepo), productRepo)
    _, err := svc.Create(context.Background(), dto.CreateOrderRequest{
        UserID: 1,
        Items:  []dto.CreateOrderItemRequest{{ProductID: 1, Quantity: 5}},
    })

    require.Error(t, err)
    assert.Equal(t, apperr.KindConflict, apperr.KindOf(err))
}
```

รัน:

```bash
make test
```

ผลลัพธ์:

```
ok  github.com/komgriptech/basic_solid/internal/service  0.4s
```

### Mock vs hand-written fake — เลือกอะไร?

| สถานการณ์                                         | แนะนำ            |
|---------------------------------------------------|------------------|
| ทดสอบว่า "เรียก method ไหน ด้วย argument อะไร"   | testify/mock     |
| ต้องการ state จำลอง (สร้างแล้ว list ต้องเห็น)    | hand-written fake|
| Interface เปลี่ยนบ่อย ๆ                            | hand-written fake (compile-fail ทันที) |
| Test แบบ behavior-driven                          | testify/mock     |

โปรเจ็คนี้มีตัวอย่างทั้งคู่ — `order_service_test.go` ใช้ mock, `product_service_test.go`
ใช้ fake — เพื่อให้เห็นความต่างชัด ๆ

---

## ตัวอย่าง code ที่ผิด SOLID แล้ว refactor

### ผิด — handler ทำทุกอย่างเอง

```go
// product_handler_bad.go — DON'T DO THIS
func CreateProduct(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        var body map[string]any
        json.Unmarshal(c.Body(), &body)              // ไม่ validate
        if body["price"].(float64) <= 0 {            // business logic ใน handler
            return c.Status(400).SendString("bad price")
        }
        p := Product{
            Name:  body["name"].(string),
            Price: body["price"].(float64),
        }
        if err := db.Create(&p).Error; err != nil {  // คุยกับ DB ตรง
            return c.Status(500).SendString(err.Error())
        }
        return c.JSON(p)                             // leak struct + tag DB ไปถึง client
    }
}
```

ปัญหา:
1. SRP: handler รับผิดชอบทั้ง parse, validate, business rule, DB, format → 4 เหตุผลให้แก้
2. DIP: handler พึ่ง `*gorm.DB` ตรง ๆ test ก็ต้องเปิด DB จริง
3. OCP: เพิ่ม rule ใหม่ (เช่น "ลดราคา VIP") ต้องมาแก้ handler โดยตรง
4. Format ของ response ไม่สม่ำเสมอกับ endpoint อื่น

### ถูก — ตามโครงสร้างของโปรเจ็คนี้

```go
// handler — thin
func (h *ProductHandler) Create(c *fiber.Ctx) error {
    var req dto.CreateProductRequest
    if err := c.BodyParser(&req); err != nil { ... }
    if err := h.validator.Struct(req); err != nil { ... }
    p, err := h.svc.Create(c.UserContext(), req)
    if err != nil { return response.WriteError(c, err) }
    return response.Created(c, toProductResponse(p))
}

// service — business
func (s *productService) Create(ctx context.Context, req dto.CreateProductRequest) (*domain.Product, error) {
    p := &domain.Product{Name: req.Name, Price: req.Price, Stock: req.Stock}
    return p, s.repo.Create(ctx, p)
}

// repository — persistence
func (r *gormProductRepository) Create(ctx context.Context, p *domain.Product) error {
    return r.db.WithContext(ctx).Create(p).Error
}
```

ทุก layer มี "เหตุผลให้แก้" ของตัวเอง ทดสอบแยกชั้นได้ โต ได้

---

## Best practices สำคัญ

### 1) ใช้ interface "เมื่อมีประโยชน์จริง"

อย่าทำ interface สำหรับทุก struct ใน Go นิยมหลัก **"accept interfaces, return concrete types"**
ในโปรเจ็คนี้เรามี interface เฉพาะที่ขอบเขตของ layer (repo, service) เพราะมีคุณค่าจริง:
- swap implementation (mock, fake)
- ลด coupling ระหว่าง package

ไม่ทำ interface สำหรับ DTO, response helper, config

### 2) อย่า over-engineer

เห็นบทเรียน "Clean Architecture" บอกให้แยก persistence model กับ domain model
เป็นสอง struct ต่างหากแล้ว map กัน — เราข้ามตรงนั้นในโปรเจ็คนี้
เพราะมันแลกกับ code 2-3 เท่าโดยที่ปัญหายังไม่เกิด ใช้กฎเหล็ก
**"แยกเมื่อเริ่มเจ็บ ไม่ใช่แยกเผื่อ"**

### 3) Transaction boundary อยู่ที่ repository (สำหรับ atomic ภายใน 1 use case)

ในโปรเจ็คนี้ `CreateWithItems` เป็นทั้ง transaction และ atomic update
ถ้า use case ต้องครอบหลาย repository → ส่ง `tx` (`*gorm.DB`) เข้า service หรือ
เพิ่ม `UnitOfWork` pattern ทีหลัง

### 4) ใช้ `context.Context` ทุกที่ที่มี I/O

Fiber v2 ให้ผ่าน `c.UserContext()` GORM รับผ่าน `.WithContext(ctx)`
ทำแบบนี้แล้ว HTTP timeout / client cancel จะ propagate ไปถึง DB query

### 5) Error type ไม่ผูก HTTP

`pkg/apperr` มี `Kind` ที่บอกประเภทเชิง domain (Validation/NotFound/Conflict)
**ที่เดียว** ที่ map → HTTP status คือ `pkg/response/WriteError`
ถ้าวันหนึ่งย้าย service ไปเป็น gRPC → map ใหม่อันเดียวจบ

### 6) Response format สม่ำเสมอ

ทุก response success / error ใช้ envelope เดียวกัน:

```json
{ "success": true,  "data": ... }
{ "success": false, "error": "..." }
```

Client คาดเดาง่าย จับ error pattern เดียวพอ

### 7) Business logic ไม่ผูก framework

ลองดู `internal/service/order_service.go` ไม่มี `import "github.com/gofiber/fiber/..."`
ไม่มี `import "gorm.io/..."` เลย — ถ้าพรุ่งนี้เปลี่ยนเป็น Echo / Gin / gRPC
หรือเปลี่ยน ORM แตะ service ไม่ต้องเลย

### 8) Graceful shutdown

`main.go` ฟัง `SIGINT/SIGTERM` แล้วเรียก `app.ShutdownWithContext` ก่อนปิด DB
สำคัญมากใน production (k8s rolling deploy / container restart)

### 9) อย่า panic ใน production path

ใช้ middleware `recover.New()` ของ Fiber กันโปรเจ็คล่มถ้ามีจุดที่ panic หลุดมาจริง ๆ
แต่นโยบายหลักคือ "return error" เสมอ ไม่ใช่ panic

### 10) ตั้ง connection pool ตามขนาด DB จริง

ค่า default ของ Go (`MaxOpenConns = 0` = ไม่จำกัด) จะกินตาย DB เล็ก ๆ
ตั้ง:
- `MaxOpenConns` ≤ จำนวน connection ที่ Postgres จะรับได้ × 0.8
- `MaxIdleConns` ≤ 10–20 (re-use แต่ไม่ค้าง)
- `ConnMaxLifetime` 30 นาที – 1 ชั่วโมง (กัน connection ค้างกับ stale LB)

---

## สรุปการ map SOLID กับโปรเจ็คนี้

| ข้อ | จุดที่เห็นในโปรเจ็ค                                                            |
|----|--------------------------------------------------------------------------------|
| S  | handler/service/repository แต่ละตัวมีหน้าที่เดียว เปลี่ยนเพราะเหตุผลเดียว        |
| O  | เพิ่ม PaymentProcessor / DiscountStrategy ใหม่ได้โดยไม่แก้ `OrderService` เดิม     |
| L  | `gormProductRepository` กับ `fakeProductRepo` / `mockProductRepo` ใช้แทนกันได้สนิท |
| I  | `ProductRepository` กับ `OrderRepository` แยกตาม use case ไม่ใช่ super-interface |
| D  | service ไม่ import GORM/Fiber, main.go เป็นที่เดียวที่ wire concrete             |

ถ้าคุณอ่านจบและทดลองรันได้สำเร็จ — คุณได้รากของ Go backend ที่
**โต ขึ้นได้โดยไม่เจ็บ** เรียบร้อยแล้ว ยินดีด้วย
