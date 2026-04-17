FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
WORKDIR /src/services/orders
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/orders ./cmd/orders

FROM alpine:3.19
RUN adduser -D -g '' appuser
USER appuser
WORKDIR /app
COPY --from=build /out/orders .
EXPOSE 8083
ENTRYPOINT ["/app/orders"]
