# =============================================================================
# Smile NOLA images. Build from the repository root:
#
#   docker build --target api   .   the Go API: database, email, VSCO, uploads
#   docker build --target web   .   the TanStack Start site, which asks the API
#   docker build --target booth .   both in one container, for a booth laptop
#
# The compiling stages run on the builder's own platform, so a multi-arch
# build only emulates the last, small stage.
# =============================================================================

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS api-build
WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api ./
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/server

FROM --platform=$BUILDPLATFORM node:24-alpine AS web-build
WORKDIR /src/apps/web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci
COPY apps/web ./
# The package builder's prices, shared with the API.
COPY apps/api/internal/catalog/catalog.json /src/apps/api/internal/catalog/
RUN VITE_BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)" npm run build

# -----------------------------------------------------------------------------
FROM alpine:3.23 AS api
# sqlite is for backups (see DEPLOY.md). The user's ids are those of the image
# this one replaced, so it can write to volumes that image made.
RUN apk add --no-cache ca-certificates tzdata sqlite \
 && addgroup -S -g 101 app && adduser -S -u 100 -G app app \
 && mkdir -p /data && chown app:app /data
COPY --from=api-build /out/api /usr/local/bin/api
ENV API_ADDR=:8080 SMILE_NOLA_DB_DIR=/data
USER app
EXPOSE 8080
CMD ["api"]

# -----------------------------------------------------------------------------
FROM node:24-alpine AS web
WORKDIR /app
ARG SOURCE_COMMIT=dev
ENV NODE_ENV=production HOST=0.0.0.0 PORT=3000 SOURCE_COMMIT=$SOURCE_COMMIT
# Nitro bundles what it needs, so there is no node_modules.
COPY --from=web-build /src/apps/web/.output ./.output
USER node
EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]

# -----------------------------------------------------------------------------
FROM node:24-alpine AS booth
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata tini \
 && addgroup -S -g 101 app && adduser -S -u 100 -G app app \
 && mkdir -p /data && chown app:app /data
ARG SOURCE_COMMIT=dev
ENV NODE_ENV=production HOST=0.0.0.0 PORT=3000 SOURCE_COMMIT=$SOURCE_COMMIT \
    API_ADDR=127.0.0.1:8080 API_URL=http://127.0.0.1:8080 \
    SMILE_NOLA_MODE=booth SMILE_NOLA_DB_DIR=/data
COPY --from=api-build /out/api /usr/local/bin/api
COPY --from=web-build /src/apps/web/.output ./.output
COPY scripts/booth-entrypoint.sh /usr/local/bin/booth
USER app
EXPOSE 3000
ENTRYPOINT ["/sbin/tini", "--"]
CMD ["booth"]
