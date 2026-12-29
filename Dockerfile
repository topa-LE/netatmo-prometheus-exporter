FROM --platform=$BUILDPLATFORM golang:1.24.6-alpine@sha256:c8c5f95d64aa79b6547f3b626eb84b16a7ce18a139e3e9ca19a8c078b85ba80d AS builder

ARG TARGETOS
ARG TARGETARCH

ENV GOOS=$TARGETOS
ENV GOARCH=$TARGETARCH

RUN apk add --no-cache make git bash

WORKDIR /build

COPY go.mod go.sum /build/
RUN go mod download
RUN go mod verify

COPY *.go /build/
COPY internal/ /build/internal/
COPY LICENSE /build/LICENSE
COPY LICENSES/ /build/LICENSES/
ARG BUILD_VERSION=1.0.0
ARG BUILD_REVISION=uncommitted
RUN CGO_ENABLED=0 go build -tags netgo -ldflags "-w -X main.Version=${BUILD_VERSION} -X main.GitCommit=${BUILD_REVISION}" -o netatmo-exporter .

FROM busybox@sha256:850f8d5ddea5167d5818f023fbbf809d9dcffc9d3c844e597e26b27b401ab7d5
LABEL maintainer="topa-LE"
LABEL org.opencontainers.image.title="Netatmo Prometheus Exporter"
LABEL org.opencontainers.image.version="1.0.0"
LABEL org.opencontainers.image.source="https://github.com/topa-LE/netatmo-prometheus-exporter"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.description="Netatmo weather station Prometheus exporter with extended wind and rain metrics"
LABEL org.opencontainers.image.vendor="topa-LE"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /build/netatmo-exporter /bin/netatmo-exporter
COPY --from=builder /build/LICENSE /usr/share/licenses/netatmo-prometheus-exporter/LICENSE
COPY --from=builder /build/LICENSES/ /usr/share/licenses/netatmo-prometheus-exporter/LICENSES/


RUN mkdir -p /var/lib/netatmo-exporter/ \
 && chown nobody /var/lib/netatmo-exporter/

USER nobody
EXPOSE 9210

ENV NETATMO_EXPORTER_TOKEN_FILE=/var/lib/netatmo-exporter/netatmo-token.json
VOLUME /var/lib/netatmo-exporter/

ENTRYPOINT ["/bin/netatmo-exporter"]
