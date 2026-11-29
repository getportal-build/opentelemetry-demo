# Copyright The OpenTelemetry Authors
# SPDX-License-Identifier: Apache-2.0


FROM docker.io/library/golang:1.27.4-bookworm@sha256:b754301872c53d3dff666ec39e3fae971dc6f5ecd5a9b01fdefabbebb0f59901 AS builder

WORKDIR /usr/src/app/

COPY ./src/loyalty/go.mod go.mod
COPY ./src/loyalty/go.sum go.sum

RUN go mod download

COPY ./src/loyalty/main.go main.go

RUN CGO_ENABLED=0 GOOS=linux GO111MODULE=on go build -ldflags "-s -w" -o loyalty .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab

WORKDIR /usr/src/app/

COPY --from=builder /usr/src/app/loyalty/ ./

ARG LOYALTY_PORT=8075
EXPOSE ${LOYALTY_PORT}
ENTRYPOINT [ "./loyalty" ]
