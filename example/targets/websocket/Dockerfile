ARG GO_VERSION=1.25.0

FROM docker.io/library/golang:${GO_VERSION}-alpine AS websocket-target-builder

RUN set -xe ; \
    apk --no-cache add ca-certificates \
    && addgroup -S -g 10000 app \
    && adduser -S -u 10000 -g app app \
    && cat /etc/passwd \
    | grep -F app: \
    > /etc/passwd.app

ENV CGO_ENABLED=0
WORKDIR /go/src/app
COPY ./go.mod ./go.sum ./
RUN set -xe ; \
    go mod download
COPY ./ ./
RUN set -xe ; \
    go build \
      -tags examples \
      -ldflags '-s -w' \
      -installsuffix 'static' \
      -o /app ./app

FROM scratch AS app
COPY --from=websocket-target-builder /app /app
COPY --from=websocket-target-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=websocket-target-builder /etc/passwd.app /etc/passwd

USER app

ENTRYPOINT ["/app"]
