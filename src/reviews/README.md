# Reviews Service

Stores and serves product reviews over HTTP, backed by the `reviews-db`
Postgres database. The `reviews` table is created on startup if it does not
exist.

## API

- `GET /reviews?product=<id>` lists the reviews of a product, newest first.
- `POST /reviews` adds a review. Body:
  `{"product_id": "OLJCESPC7Z", "author": "Ada", "rating": 5, "text": "Great!"}`.
  `rating` must be between 1 and 5. An optional `email` field gets a thank-you
  email through the email service once the review is saved; it is not stored.

## Local Build

```sh
go build -o /go/bin/reviews/
```

## Docker Build

From the root directory, run:

```sh
docker compose build reviews
```
