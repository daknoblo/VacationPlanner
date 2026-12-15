# syntax=docker/dockerfile:1

############################
# Build stage (cross-compiles for the target arch without QEMU)
############################
FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm AS build

# Pin the toolchain to the image's Go so builds never fetch one at runtime.
ENV GOTOOLCHAIN=local
WORKDIR /src

# Cache module downloads for faster rebuilds.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Build the statically linked binary.
COPY . .
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X github.com/daknoblo/vacationplanner/internal/version.Version=${VERSION}" \
    -o /out/vacationplanner ./cmd/server

# Prepare a writable data directory owned by the distroless non-root user (65532).
RUN mkdir -p /appdata

############################
# Runtime stage (multi-arch, distroless, non-root)
############################
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

WORKDIR /
COPY --from=build /out/vacationplanner /vacationplanner
COPY --from=build --chown=65532:65532 /appdata /appdata

ENV DB_PATH=/appdata/vacation.db
EXPOSE 8080
VOLUME ["/appdata"]
USER nonroot:nonroot

# Self-probe health check (no shell/curl in distroless).
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD ["/vacationplanner", "healthcheck"]

ENTRYPOINT ["/vacationplanner"]
