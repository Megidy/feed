FROM golang:1.25.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o api ./cmd/api/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o bot ./cmd/bot/main.go


FROM scratch
WORKDIR /app
COPY --from=builder  /app/api /app/api
COPY --from=builder  /app/bot /app/bot


CMD ["echo","provide entry point"]