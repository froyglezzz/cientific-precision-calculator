# syntax=docker/dockerfile:1

# ---- Stage 1: build ---------------------------------------------------------
# Compile a fully static binary so the runtime image needs no C libraries.
FROM golang:1.23-alpine AS build

WORKDIR /src

# Copy go.mod first so the dependency layer is cached independently of source
# changes. (There are no third-party deps here, but this is the correct habit.)
COPY go.mod ./
RUN go mod download

# Copy the rest of the source and build.
COPY . .

# Run the test suite during the image build: a failing test fails the build,
# so a broken backend can never be shipped in an image.
RUN go vet ./... && go test ./...

# CGO_ENABLED=0 produces a static binary; -ldflags strips debug info for size.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/server .

# ---- Stage 2: runtime -------------------------------------------------------
# alpine (not scratch) so we retain a shell + wget for the container healthcheck.
FROM alpine:3.20 AS runtime

# Run as an unprivileged user — never as root inside the container.
RUN adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=build /out/server /app/server

ENV PORT=8080
EXPOSE 8080
USER appuser

# Liveness probe used by docker-compose / orchestrators.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/api/health" || exit 1

ENTRYPOINT ["/app/server"]
