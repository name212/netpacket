---
name: makefile-go-dockerfile
description: Write minimal, reproducible, multi-stage production Dockerfiles for Go services built with makefile-inc/go. Use when creating or updating a Dockerfile for a Go application in a makefile-go repository.
---

# Production Go Dockerfile Standard (`makefile-go`)

When creating or updating a `Dockerfile` for a Go service in a repository using **[makefile-inc/go](https://github.com)**, follow this multi-stage pattern (`golang:*-alpine` builder -> `scratch` runtime).

## Core Rules

1. **Configurable Builder Image (`ARG BUILD_GO_IMAGE`):**
   - Parameterize the builder image with a pinned `golang:<version>-alpine<version>` default so CI/CD pipelines can override it without editing the `Dockerfile`.
   - Install only minimal build tools (`make`, `bash`, `git`) in the builder stage and clean `/var/cache/apk/*` in the same `RUN` layer.
2. **Targeted Layer Caching (`COPY --parents`):**
   - Copy only the files required to build the target service (`VERSION`, `Makefile`, `*.mk`, `makefile-go`, and the specific service source directory) into `/src`.
   - Avoid `COPY . .` when unrelated docs, tests, or sibling services exist in the repository so unrelated edits do not invalidate the build cache.
3. **Build via `Makefile` with BuildKit Cache Mounts:**
   - Invoke the project's `Makefile` build target (which produces a static binary by default in `makefile-go`: `CGO_ENABLED=0`, `-ldflags="-s -w -extldflags '-static'"`).
   - Mount `/go/pkg/mod` and `/root/.cache/go-build` with `--mount=type=cache` so module downloads and compilation artifacts are cached across builds without bloating image layers.
4. **Pre-create Writable Runtime Directories in Builder:**
   - Because `FROM scratch` has no shell, `mkdir`, `chmod`, or `chown`, create any required runtime directories in the builder stage with mode `700` and ownership `65534:65534` (`nobody`), then copy them with `COPY --from=build`.
5. **Minimal `FROM scratch` Runtime Stage:**
   - Copy the compiled binary from `/src/.build/<project-name>-linux-<arch>` to `/server` (or `/<service-name>`).
   - If the service makes outbound HTTPS calls or needs timezone data, also copy `/etc/ssl/certs/ca-certificates.crt` (and `/usr/share/zoneinfo` if needed) from the builder stage.
   - Define `HEALTHCHECK` invoking a built-in health subcommand on the binary (e.g., `CMD ["/server", "_health"]`), since `curl`/`wget` do not exist in `scratch`.
   - Run as non-root `USER 65534` and use exec-form `ENTRYPOINT`.

## Reference Template

```dockerfile
ARG BUILD_GO_IMAGE="\${BUILD_GO_IMAGE:-golang:1.27.4-alpine3.24}"
FROM \${BUILD_GO_IMAGE} AS build

RUN apk add --update --no-cache make bash git && \
    rm -rf /var/cache/apk/*

COPY --parents \
    "VERSION" \
    "Makefile" \
    "*.mk" \
    "makefile-go" \
    "<service-dir>/src" \
    "/src"

WORKDIR /src

RUN --mount=id=<service>-cache-mod,type=cache,target=/go/pkg/mod \
    --mount=id=<service>-cache-build,type=cache,target=/root/.cache/go-build \
    make <build-target>

# Prepare any writable runtime directories owned by nobody (65534:65534)
RUN mkdir -p /tmp/app-data && \
    chmod -R 700 /tmp/app-data && \
    chown -R 65534:65534 /tmp/app-data

FROM scratch

ENV APP_BIND_HOST=0.0.0.0
ENV APP_BIND_PORT=8080

# Uncomment if the service makes outbound TLS/HTTPS requests:
# COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

COPY --from=build /src/.build/<project-name>-linux-amd64 /server
COPY --from=build /tmp/app-data /data

HEALTHCHECK \
    --interval=5s \
    --timeout=5s \
    --start-period=5s \
    --start-interval=3s \
    --retries=2 \
    CMD [ "/server", "_health" ]

USER 65534

ENTRYPOINT [ "/server" ]
```

## Notes for Multi-Architecture Builds

- If building for multiple architectures with `docker buildx`, use `ARG TARGETARCH` in the `FROM scratch` stage to select `/src/.build/<project-name>-linux-${TARGETARCH}` (passing `BUILD_ARCH=${TARGETARCH}` to the `make` build target).
