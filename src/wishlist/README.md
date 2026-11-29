# Wishlist Service

Stores and serves shoppers' wishlists over HTTP, backed by the `wishlist-db`
Postgres database. The `wishes` table is created on startup if it does not
exist. A wishlist belongs to a session (the frontend's user id).

## API

- `GET /wishlist?session=<id>` lists the products on a session's wishlist,
  newest first.
- `POST /wishlist` adds a product. Body:
  `{"session_id": "8c1f...", "product_id": "OLJCESPC7Z"}`. Adding a product
  that is already on the wishlist is a no-op.
- `DELETE /wishlist?session=<id>&product=<id>` removes a product.

## Local Build

```sh
go build -o /go/bin/wishlist/
```

## Docker Build

From the root directory, run:

```sh
docker compose build wishlist
```
