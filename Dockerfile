# syntax=docker/dockerfile:1
# Production image for Railway (DESIGN.md §17): one container runs the web server and
# the queue worker, with the SQLite database on a volume mounted at /data.

# 1. Frontend assets → public/build
FROM node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# 2. The Go binary. The SQLite driver is pure Go, so no C toolchain (CGO) is needed and
#    the binary is fully static.
FROM golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# 3. Runtime: the binary, the built assets and a writable storage/ directory.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /srv
COPY --from=binary /out/app ./app
COPY --from=assets /src/public ./public
COPY docker-entrypoint.sh ./
RUN mkdir -p storage/logs storage/app && chmod +x docker-entrypoint.sh

# Defaults for production; secrets (APP_KEY, Google keys) and APP_URL come from
# Railway's variables, which override these.
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_MAX_CONNECTIONS=512 \
    DATABASE_URL=sqlite:/data/database.sqlite \
    LOG_CHANNEL=stderr \
    INERTIA_SSR=false

# Runs as root: Railway mounts volumes owned by root, and the container is the boundary.
CMD ["./docker-entrypoint.sh"]
