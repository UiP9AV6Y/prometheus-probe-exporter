FROM docker.io/library/golang:1.25.0-bookworm AS builder

WORKDIR /usr/src/app

COPY .bingo .bingo/
RUN set -xe ; \
    go install github.com/bwplotka/bingo@latest \
    && bingo get -l

COPY go.mod go.sum ./
RUN set -xe ; \
    go mod download

ARG GO_BUILD_TAGS="probefcgi,probefile,probehttp,probemock,probetcp,probewebsocket"
COPY . ./
RUN set -xe ; \
    ./scripts/build.sh -o /go/bin

FROM gcr.io/distroless/static-debian13:nonroot

ENV PROMETHEUS_PROBE_EXPORTER_CONFIG_FILE=/etc/prometheus/probe.yml

COPY --from=builder /go/bin/prometheus-probe-exporter /usr/local/bin/
COPY ./probe.yml /etc/prometheus/
ENTRYPOINT ["/usr/local/bin/prometheus-probe-exporter"]
