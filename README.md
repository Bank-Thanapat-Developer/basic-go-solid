# basic_solid — SOLID Principles in Go (Fiber v2 + GORM + PostgreSQL)

โปรเจ็คตัวอย่างสำหรับเรียนรู้การเขียน Go backend ตามหลักการ SOLID
ระบบที่จำลองคือ **ร้านขายสินค้าและคำสั่งซื้อแบบง่าย** มี product CRUD ครบ
และมี order ที่ตรวจ stock + ลด stock ในทรานแซกชันเดียว

> **อ่านบทเรียนแบบเต็มที่ [TUTORIAL.md](./TUTORIAL.md)**
> ในไฟล์นี้คืออธิบายหลัก SOLID ทุกข้อ ยกตัวอย่างจริงทุกข้อ
> พร้อม flow การทำงานเป็นภาษาไทยแบบ step-by-step

## Tech Stack

| Layer        | Library                                         | Version |
|--------------|-------------------------------------------------|---------|
| HTTP         | [`github.com/gofiber/fiber/v2`](https://docs.gofiber.io) | v2.52.x |
| ORM          | [`gorm.io/gorm`](https://gorm.io)               | v1.31.x |
| DB driver    | `gorm.io/driver/postgres`                       | v1.6.x  |
| Validation   | `github.com/go-playground/validator/v10`        | v10.x   |
| Testing      | `github.com/stretchr/testify`                   | v1.11.x |
| Database     | PostgreSQL                                      | 16      |

## Quick Start

```bash
# 1) เตรียม .env
cp .env.example .env

# 2) เปิด Postgres (จะรัน migrations/001_init.sql ให้อัตโนมัติ)
make db-up

# 3) รัน API
make run
# -> listening on :8080

# 4) ทดสอบ
curl http://localhost:8080/healthz
```

## REST Endpoints

| Method | Path                          | คำอธิบาย          |
|--------|-------------------------------|-------------------|
| POST   | `/api/v1/products`            | สร้างสินค้า       |
| GET    | `/api/v1/products`            | ดูรายการสินค้า    |
| GET    | `/api/v1/products/:id`        | ดูรายละเอียดสินค้า |
| PUT    | `/api/v1/products/:id`        | แก้ไขสินค้า       |
| DELETE | `/api/v1/products/:id`        | ลบสินค้า          |
| POST   | `/api/v1/orders`              | สร้างคำสั่งซื้อ    |
| GET    | `/api/v1/orders/:id`          | ดูรายละเอียดคำสั่งซื้อ |

## Project Structure

```
basic_solid/
├── cmd/api/main.go              # composition root (เดียวที่รู้จักทุก layer)
├── internal/
│   ├── config/                  # env loader
│   ├── database/                # GORM + Postgres bootstrap
│   ├── domain/                  # entities: User, Product, Order, OrderItem
│   ├── dto/                     # request/response shapes + validate tags
│   ├── repository/              # interfaces + GORM implementations
│   ├── service/                 # use cases (business logic) + unit tests
│   ├── handler/                 # Fiber HTTP adapters (thin)
│   └── router/                  # ผูก route → handler
├── pkg/
│   ├── apperr/                  # framework-agnostic error type
│   └── response/                # JSON envelope + error → status code mapping
├── migrations/001_init.sql      # schema (auto-loaded by docker compose)
├── docker-compose.yml
├── Makefile
└── go.mod
```

## Commands (Makefile)

```bash
make db-up        # docker compose up postgres
make db-down      # หยุด postgres
make db-logs      # ดู log postgres
make run          # รัน API server
make build        # compile → bin/api
make test         # รัน unit tests
make test-cov     # tests + coverage report
make tidy         # go mod tidy
```
