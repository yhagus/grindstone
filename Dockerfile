# syntax=docker/dockerfile:1

FROM golang:1.26.12-alpine AS base

# Development: the Go toolchain and Air, with the project mounted at /app by
# compose.yaml.
FROM base AS dev
RUN apk add --no-cache make && go install github.com/air-verse/air@v1.67.6
# The mounted checkout has .git but the image has no git binary.
ENV GOFLAGS=-buildvcs=false
WORKDIR /app
# Bind mounts do not always deliver file events, so poll for changes.
CMD ["air", "--build.poll", "true", "--build.poll_interval", "500"]

FROM base AS build
ARG APPLICATION_VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# Every command under cmd/ ships. Runtime files are read relative to the
# working directory. Ship the licenses of the embedded page and report fonts.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X grindstone/internal/version.Application=${APPLICATION_VERSION}" -o /out/ ./cmd/... && \
    cp -R configs /out/ && \
    if [ -d migrations ]; then cp -R migrations /out/; fi && \
    mkdir /out/licenses && cp internal/export/LICENSE-DejaVu internal/timesheet/fonts/*.LICENSE.txt /out/licenses/

# Production: static binaries on a distroless base, without Air or the Go
# toolchain. It stays last, so a build without a target makes it.
FROM gcr.io/distroless/static-debian12:nonroot AS production
WORKDIR /app
COPY --from=build /out/ /app/
ENV APP_ENV=production
EXPOSE 8000
USER nonroot:nonroot
# Pass api or worker to run one role; override the entrypoint with
# /app/migrate or /app/seed for database tasks.
ENTRYPOINT ["/app/server"]
