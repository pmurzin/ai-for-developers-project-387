FROM node:26.14.0-alpine AS web

WORKDIR /src

COPY package.json package-lock.json ./
COPY web/package.json ./web/
RUN npm ci

COPY web ./web
RUN npm run build -w web

FROM golang:1.27.5-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web /src/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.25.1

RUN apk add --no-cache ca-certificates \
  && addgroup -S app \
  && adduser -S -G app app

COPY --from=build /out/server /usr/local/bin/server

ENV PORT=8080 \
  LOG_LEVEL=info

USER app
EXPOSE ${PORT}

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT:-8080}/healthz" > /dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/server"]
