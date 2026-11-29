# Copyright The OpenTelemetry Authors
# SPDX-License-Identifier: Apache-2.0


FROM docker.io/library/golang:1.27.4-bookworm@sha256:b754301872c53d3dff666ec39e3fae971dc6f5ecd5a9b01fdefabbebb0f59901 AS builder

WORKDIR /usr/src/app/

COPY ./src/wishlist/go.mod go.mod
COPY ./src/wishlist/go.sum go.sum

RUN go mod download

COPY ./src/wishlist/main.go main.go

RUN CGO_ENABLED=0 GOOS=linux GO111MODULE=on go build -ldflags "-s -w" -o wishlist .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab

WORKDIR /usr/src/app/

COPY --from=builder /usr/src/app/wishlist/ ./

ARG WISHLIST_PORT=8071
EXPOSE ${WISHLIST_PORT}
ENTRYPOINT [ "./wishlist" ]
