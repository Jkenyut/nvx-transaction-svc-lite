FROM golang:1.25.4-alpine AS builder

WORKDIR /app

# install dependencies
COPY go.mod go.sum ./

RUN go mod download

# copy source code
COPY . .

# build api and worker binaries
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/worker ./cmd/worker

# final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# copy built binaries from builder stage
COPY --from=builder /app/api /app/api
COPY --from=builder /app/worker /app/worker

# default command (can be overridden in docker-compose.yaml)
CMD ["/app/api"]
