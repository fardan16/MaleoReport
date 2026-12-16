FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /maleoreport ./cmd/api

FROM alpine:3.21

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /maleoreport .
COPY migrations ./migrations

RUN mkdir -p uploads logs

EXPOSE 8080
CMD ["./maleoreport"]
