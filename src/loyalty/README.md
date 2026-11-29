# Loyalty Service

Tracks the loyalty points shoppers earn when they place an order, backed by
the `loyalty-db` Postgres database. The `loyalty_points` table is created on
startup if it does not exist.

An order earns one point per whole unit of its total. Points are recorded once
per order, so retrying the same order does not award them twice.

## API

- `GET /points?user=<id>` returns a shopper's balance:
  `{"user_id": "...", "points": 42}`.
- `POST /points` records the points for an order and returns the new balance.
  Body: `{"user_id": "...", "order_id": "...", "amount": 42.99}`.

## Local Build

```sh
go build -o /go/bin/loyalty/
```

## Docker Build

From the root directory, run:

```sh
docker compose build loyalty
```
