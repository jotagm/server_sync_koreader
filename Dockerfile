FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o koreader-server .

FROM scratch
COPY --from=builder /app/koreader-server /koreader-server
ENTRYPOINT ["/koreader-server"]
