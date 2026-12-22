FROM golang:1.24-alpine AS builder

WORKDIR /src/ledger
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN mkdir -p /out && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ledger .

FROM alpine:3.22 AS runner
RUN apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/ledger /usr/local/bin/ledger
USER app
EXPOSE 50051
ENTRYPOINT ["/usr/local/bin/ledger"]
