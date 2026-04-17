FROM node:22-alpine3.22 AS frontend
WORKDIR /app
COPY web/package*.json ./
RUN npm ci --prefer-offline
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine3.22 AS builder
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=frontend /app/dist/ ./internal/static/dist/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -trimpath \
    -tags prod \
    -ldflags="-w -s" \
    -o /bin/gosiem-server ./cmd/server

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /bin/gosiem-server /gosiem-server

USER 65534:65534
EXPOSE 8443
ENTRYPOINT ["/gosiem-server"]
