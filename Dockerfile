FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o bin/master ./cmd/master
RUN go build -o bin/worker ./cmd/worker
RUN go build -o bin/client ./cmd/client

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/bin/ ./bin/
COPY --from=builder /app/data/ ./data/

RUN mkdir -p /tmp/results /tmp/spill

EXPOSE 8000 8001

CMD ["./bin/master"]
