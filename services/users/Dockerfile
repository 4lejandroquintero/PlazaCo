FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
WORKDIR /src/services/users
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/users ./cmd/users

FROM alpine:3.19
RUN adduser -D -g '' appuser
USER appuser
WORKDIR /app
COPY --from=build /out/users .
EXPOSE 8082
ENTRYPOINT ["/app/users"]
