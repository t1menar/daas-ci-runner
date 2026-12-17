# syntax=docker/dockerfile:1

# Сборка на платформе билдера, бинарь под TARGETARCH, CGO выключен.
FROM --platform=$BUILDPLATFORM golang:1.23.12-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
COPY cmd ./cmd
ARG TARGETOS
ARG TARGETARCH
RUN GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH:-$(go env GOARCH)}" \
    go build -trimpath -o /out/daas-ci-runner ./cmd/daas-ci-runner

# Runtime: alpine 3.20, git и ca-certificates, пользователь daas uid 10001.
# Процесс CLI не слушает HTTP. В спеке daas-ci-runner нет /healthz, поэтому HEALTHCHECK не задан.
FROM alpine:3.20
RUN apk add --no-cache git ca-certificates \
    && addgroup -S -g 10001 daas \
    && adduser -S -D -H -u 10001 -G daas daas
COPY --from=build /out/daas-ci-runner /usr/local/bin/daas-ci-runner
USER daas
ENTRYPOINT ["/usr/local/bin/daas-ci-runner"]
