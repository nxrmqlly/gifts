FROM golang:1.26.5-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/gifts .

# ---

FROM alpine:3.22 AS runner

RUN addgroup -S gifts && \
    adduser -S -G gifts gifts

COPY --from=builder /out/gifts /usr/local/bin/gifts

WORKDIR /app

USER gifts

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/gifts"]
