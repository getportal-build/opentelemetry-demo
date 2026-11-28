# Email Service

The Email service "sends" an email to the customer with their order details by
rendering it as a log message. It expects a JSON payload like:

```json
{
  "email": "some.address@website.com",
  "order": "<serialized order protobuf>"
}
```

`POST /send_review_thanks` "sends" a short thank-you to a shopper whose product
review was saved. It expects a JSON payload like:

```json
{
  "email": "some.address@website.com",
  "review": { "product_id": "OLJCESPC7Z", "author": "Ada", "rating": 5 }
}
```

## Local Build

We use `bundler` to manage dependencies. To get started, simply `bundle install`.

## Running locally

You may run this service locally with `bundle exec ruby email_server.rb`.

## Docker Build

From `src/email`, run `docker build .`
