FROM golang:1.21-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download 2>/dev/null || true
COPY . .
ARG AGENT_PATH
RUN CGO_ENABLED=0 go build -o agent ./$AGENT_PATH

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /build/agent .
CMD ["./agent"]
