# Payment Service (HTTP)

## What it does
- Exposes `POST /payments`
- Saves payment attempts into PostgreSQL
- Returns JSON compatible with the current `order-service`
- Declines payments when `amount > PAYMENT_DECLINE_THRESHOLD`

## Endpoints
### POST /payments
Request:
```json
{
  "order_id": "order-123",
  "amount": 5000
}
```

Response:
```json
{
  "id": "...",
  "order_id": "order-123",
  "transaction_id": "...",
  "amount": 5000,
  "status": "Authorized",
  "created_at": "2026-04-10T12:00:00Z"
}
```

### GET /payments/:id
Returns payment by payment id.

### GET /payments/order/:orderID
Returns payment by related order id.

### GET /health
Simple health check.

## Run
1. Apply `migrations/001_create_orders.sql` and `migrations/002_create_payments.sql`
2. Set env vars from `payment-service.env.example`
3. Start payment service:
```bash
go run ./cmd/payment-service
```
4. Start order service:
```bash
PAYMENT_SERVICE_URL=http://localhost:8081 go run ./cmd/order-service
```
