# syntax=docker/dockerfile:1

# Keep these equal to mise.toml. scripts/check-config.sh enforces it.
ARG GO_VERSION=1.27.5
ARG NODE_VERSION=26.15.0

# Both build stages run on the build machine's own architecture and cross-compile,
# so building for arm64 needs no emulation.
FROM --platform=$BUILDPLATFORM docker.io/library/node:${NODE_VERSION}-alpine AS web
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM docker.io/library/golang:${GO_VERSION}-alpine AS server
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ARG TARGETOS TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
      -ldflags "-s -w -X main.version=$VERSION -X main.commit=$COMMIT" \
      -o /out/fitball ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=server /out/fitball /app/fitball
COPY --from=web /src/dist /app/web
ENV HTTP_ADDR=:8080 STATIC_DIR=/app/web
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
  CMD ["/app/fitball", "healthcheck"]
ENTRYPOINT ["/app/fitball"]
CMD ["serve"]
