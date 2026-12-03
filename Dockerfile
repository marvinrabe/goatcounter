# syntax=docker/dockerfile:1

### Build frontend assets
from docker.io/node:24-alpine as assets
workdir /goatcounter
copy package.json package-lock.json ./
run --mount=type=cache,target=/root/.npm npm ci
copy vite.config.js ./
# Tailwind finds the classes in the views.
copy resources ./resources
copy public ./public
run npm run build

### Build GoatCounter
from docker.io/golang:1.27 as build
workdir /goatcounter
copy go.mod go.sum ./
run --mount=type=cache,target=/go/pkg/mod go mod download
copy . /goatcounter
# Pure Go, including SQLite, so the binary is static without a C toolchain.
env CGO_ENABLED=0
env GOTOOLCHAIN=auto
run --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
	go build -trimpath -ldflags='-s -w' -o goatcounter .

copy --from=assets /goatcounter/public/build ./public/build

### Build container
# Alpine for its wget, which the health check runs, and CA certificates for
# remote libSQL, OIDC, and the bot and spam list updates. The binary is static
# (no CGO) and embeds its own tzdata and views.
from docker.io/alpine:3.23
run adduser -D -H -h /app -u 1000 goatcounter
workdir /app
# Laravel serves public/ next to the binary: count.js and the dashboard's
# styles and scripts.
copy --from=build /goatcounter/public ./public
copy --from=build /goatcounter/goatcounter ./goatcounter

env        APP_ENV=production APP_DEBUG=false APP_NAME=GoatCounter
env        SERVER_HOST=0.0.0.0 SERVER_PORT=8080
env        LOG_CHANNEL=stderr CACHE_STORE=memory SESSION_DRIVER=cookie
# Stay well below one 64 MB block of bunny.net's memory billing, which also
# counts the binary's mapped pages (~24 MB). Two Ps are plenty for this mostly
# idle, I/O-bound app, and each P holds its own caches of heap spans; with the
# default of one P per host CPU, the runtime's own overhead alone takes most
# of a low memory limit. The soft limit makes the GC collect and return
# memory to the OS more aggressively above it. It counts all memory the Go
# runtime holds, not just the ~12 MB live heap, so lower values make the GC
# run almost continuously under load.
env        GOMAXPROCS=2 GOMEMLIMIT=28MiB
expose     8080
healthcheck cmd wget -q --spider "http://127.0.0.1:${SERVER_PORT}/up" || exit 1
user       1000:1000
entrypoint ["/app/goatcounter"]
cmd        ["serve"]
