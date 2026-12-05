# Build stage
FROM golang:1.23-alpine AS builder
RUN apk add --no-cache git make gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /c2server ./cmd/c2server

# Runtime stage (distroless)
FROM gcr.io/distroless/static-debian12
COPY --from=builder /c2server /c2server
COPY --from=builder /src/configs /configs
COPY --from=builder /src/web /web
EXPOSE 3000 9090
ENTRYPOINT ["/c2server"]