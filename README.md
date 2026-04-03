# AP2 Assignment 1 – Clean Architecture Microservices (Order & Payment)

## Architecture Overview

This project implements a two-service platform using **Clean Architecture** principles and **REST** communication.

```
┌─────────────────────────────────────────────────────────────────┐
│                         CLIENT                                  │
└────────────────────────┬────────────────────────────────────────┘
                         │ HTTP REST
          ┌──────────────▼──────────────┐
          │        ORDER SERVICE        │  :8080
          │  ┌─────────────────────┐    │
          │  │  transport/http     │    │
          │  │  (Gin Handlers)     │    │
          │  └────────┬────────────┘    │
          │           │                 │
          │  ┌────────▼────────────┐    │
          │  │    usecase layer    │    │
          │  │  (Business Logic)   │    │
          │  └──┬─────────────┬───┘    │
          │     │             │         │
          │  ┌──▼──┐    ┌────▼──────┐  │
          │  │repo │    │  Payment  │  │
          │  │(PG) │    │  Client   │  │
          │  └──┬──┘    └────┬──────┘  │
          └─────┼─────────────┼─────────┘
                │             │ HTTP REST (timeout: 2s)
         ┌──────▼──┐   ┌──────▼──────────────────┐
         │ orders  │   │     PAYMENT SERVICE       │  :8081
         │   DB    │   │  ┌─────────────────────┐ │
         └─────────┘   │  │  transport/http     │ │
                       │  │  (Gin Handlers)     │ │
                       │  └────────┬────────────┘ │
                       │           │               │
                       │  ┌────────▼────────────┐  │
                       │  │    usecase layer    │  │
                       │  │  (Business Logic)   │  │
                       │  └────────┬────────────┘  │
                       │           │               │
                       │  ┌────────▼────────────┐  │
                       │  │  repository (PG)    │  │
                       │  └────────┬────────────┘  │
                       └───────────┼────────────────┘
                                   │
                            ┌──────▼──┐
                            │payments │
                            │   DB    │
                            └─────────┘
```

## Clean Architecture Layers (per service)

```
cmd/
└── main.go              ← Composition Root (manual DI)
internal/
├── domain/              ← Entities, business rules, no external deps
├── usecase/             ← Application logic, depends on interfaces (Ports)
│   └── ports.go         ← Repository & client interfaces
├── repository/          ← DB implementation (implements usecase.Repository)
├── transport/http/      ← Gin handlers (thin), HTTP client adapter
└── app/                 ← Wires all dependencies together
```

## Bounded Contexts

| Context        | Owns                          | Database     |
|----------------|-------------------------------|--------------|
| Order Service  | Orders, idempotency keys      | `orders_db`  |
| Payment Service| Payments, transactions        | `payments_db`|

- **No shared code** – each service has its own domain models.
- **No shared database** – strict DB-per-service isolation.

## Business Rules

1. `Amount` is always `int64` (cents). No `float64` for money.
2. Orders with `amount <= 0` are rejected (400).
3. Only `Pending` orders can be cancelled. `Paid` orders cannot be cancelled (409).
4. Payment Service declines any payment with `amount > 100000` (> $1000.00).
5. Order Service uses an HTTP client with **2-second timeout**.

## Failure Handling

If the Payment Service is **unavailable** (timeout or connection refused):
- The Order Service **does not hang** – the 2s timeout trips immediately.
- The order is marked as **`Failed`** in the database.
- The API responds with **503 Service Unavailable** and the order details.

**Why `Failed` and not `Pending`?**  
Marking as `Failed` is the correct choice because the payment attempt was made but could not be completed. Leaving it `Pending` would imply it could still be paid, which is misleading. During a retry (e.g., via idempotency key), the client can submit a new request.

## Idempotency (Bonus)

Pass an `Idempotency-Key` header with `POST /orders`:

```
Idempotency-Key: my-unique-request-id-123
```

If the same key is sent again, the original order is returned without creating a duplicate or re-calling the Payment Service.

## Running the Project

### With Docker Compose (recommended)

```bash
docker-compose up --build
```

Both services and their dedicated databases start automatically.

### Locally (without Docker)

**Start databases:**
```bash
# orders DB
createdb orders_db
psql orders_db < order-service/migrations/001_init.sql

# payments DB
createdb payments_db
psql payments_db < payment-service/migrations/001_init.sql
```

**Start Payment Service:**
```bash
cd payment-service
go run ./cmd/payment-service
# Runs on :8081
```

**Start Order Service:**
```bash
cd order-service
PAYMENT_SERVICE_URL=http://localhost:8081 go run ./cmd/order-service
# Runs on :8080
```

## Environment Variables

### Order Service
| Variable              | Default                    | Description              |
|-----------------------|----------------------------|--------------------------|
| `DB_HOST`             | `localhost`                | PostgreSQL host          |
| `DB_PORT`             | `5432`                     | PostgreSQL port          |
| `DB_USER`             | `postgres`                 | DB user                  |
| `DB_PASSWORD`         | `postgres`                 | DB password              |
| `DB_NAME`             | `orders_db`                | Database name            |
| `PAYMENT_SERVICE_URL` | `http://localhost:8081`    | Payment Service base URL |
| `SERVER_PORT`         | `8080`                     | HTTP port                |

### Payment Service
| Variable      | Default        | Description   |
|---------------|----------------|---------------|
| `DB_HOST`     | `localhost`    | PostgreSQL host |
| `DB_PORT`     | `5432`         | PostgreSQL port |
| `DB_USER`     | `postgres`     | DB user        |
| `DB_PASSWORD` | `postgres`     | DB password    |
| `DB_NAME`     | `payments_db`  | Database name  |
| `SERVER_PORT` | `8081`         | HTTP port      |

## API Examples (curl)

### Create Order (normal, will be Paid)
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-001", "item_name": "Laptop", "amount": 50000}'
```

**Response (201):**
```json
{
  "id": "a1b2c3d4-...",
  "customer_id": "cust-001",
  "item_name": "Laptop",
  "amount": 50000,
  "status": "Paid",
  "created_at": "2026-04-01T10:00:00Z"
}
```

### Create Order (amount > 100000, will be Failed/Declined)
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-002", "item_name": "Yacht", "amount": 200000}'
```

**Response (201):**
```json
{
  "id": "...",
  "status": "Failed",
  ...
}
```

### Create Order with Idempotency Key (bonus)
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-abc-123" \
  -d '{"customer_id": "cust-001", "item_name": "Laptop", "amount": 50000}'
```

Sending the same request again returns the same order without duplication.

### Get Order
```bash
curl http://localhost:8080/orders/{id}
```

### Cancel Order
```bash
curl -X PATCH http://localhost:8080/orders/{id}/cancel
```

**Response 409 if already Paid:**
```json
{"error": "paid orders cannot be cancelled"}
```

### Get Payment by Order ID
```bash
curl http://localhost:8081/payments/{order_id}
```

**Response (200):**
```json
{
  "id": "...",
  "order_id": "...",
  "transaction_id": "TXN-a1b2c3d4e5f6g7h8",
  "amount": 50000,
  "status": "Authorized"
}
```

### Simulate Payment Service Down (503)
```bash
# Stop payment-service, then:
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-001", "item_name": "Laptop", "amount": 50000}'
```

**Response (503):**
```json
{
  "error": "payment service unavailable",
  "order": {"id": "...", "status": "Failed", ...}
}
```

## Trade-offs & Design Decisions

1. **Manual DI in main.go** – No DI framework (wire, fx) is used. All dependencies are wired explicitly in `app.NewApp()` called from `main.go`. This keeps the composition root transparent and easy to trace.

2. **No shared package** – Each service defines its own internal models. This is intentional: it prevents tight coupling and allows each bounded context to evolve independently.

3. **int64 for money** – All monetary values are in cents (`int64`). This avoids floating-point precision issues inherent in `float64`.

4. **Timeout = 2 seconds** – The Order Service's HTTP client has a hard 2-second timeout. If the Payment Service doesn't respond within 2s, the order is marked `Failed` and a 503 is returned.

5. **Idempotency via DB table** – A separate `idempotency_keys` table stores `(key → order_id)` mappings. On duplicate requests, the existing order is returned immediately, preventing double charges.
