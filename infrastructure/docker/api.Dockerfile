FROM golang:1.26-alpine AS build
WORKDIR /src
COPY services/api-gateway/go.mod services/api-gateway/go.sum ./
RUN go mod download
COPY services/api-gateway/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /qbit-api ./cmd/server
FROM alpine:3.22
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
RUN adduser -D -u 10001 qbit
COPY --from=build /qbit-api /usr/local/bin/qbit-api
USER qbit
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/qbit-api"]
