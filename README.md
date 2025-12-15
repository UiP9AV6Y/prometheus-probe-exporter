# Prometheus Probe Exporter

Monitoring tool to generate metrics from service health probes using a variety
of protocols (TCP, HTTP, Websockets, ...)

## Purpose

The exporter is intended to be used for monitoring local systems which do not
offer any Prometheus integration. Some probes can reach remote systems but the
metrics do not include any granular timing information; if this information is
required you might be better off using the [network_exoporter][].

Probe target are configured locally with the exporter; [multi-target] support
is not available nor planned to be implemented as the targets are probed
continuously and metrics are reported based on the results. For monitoring
targets based on requests from the scraping system
use the [blackbox_exporter][].

[blackbox_exporter]: https://github.com/prometheus/blackbox_exporter
[network_exporter]: https://github.com/syepes/network_exporter
[multi-target]: https://prometheus.io/docs/guides/multi-target-exporter/

## Usage

Probe exporter supports a variety of methods to determine the health
status of a service.

* [HTTP](./docs/probes/http.md)

  Requests can be customized from the HTTP request method to headers
  (including authentication) and optional body payloads.

  Response data can be inspected with the Common Expression Language
  ([CEL][]) and includes the HTTP status code, headers and the body
  (which can be optionally be decoded from JSON)
* [FCGI](./docs/probes/fcgi.md)

  Similar functionality to the HTTP probe but wrapped in the FCGI protocol.
* [Websocket](./docs/probes/websocket.md)

  Probe implementation performing a connection upgrade on a HTTP connection
  and sending a ping control message.
* [TCP](./docs/probes/tcp.md)

  Communicate plainly with services over TCP/IP. Probes can include
  messages to send to the monitored target and verify the responses.
* [File](./docs/probes/file.md)

  Local filesystem inspector to verify the age, size, or content of
  a file.

[CEL]: https://github.com/google/cel-go

### Metrics

[Health information](./docs/metrics.md) is exposed
as the [Prometheus text metric exposition format][] and are prefixed
with `prober_`.

[Prometheus text metric exposition format]: https://prometheus.io/docs/specs/om/open_metrics_spec/

### Configuration

Basic application behaviour is driven via [commandline arguments](./docs/cli.md)
or [environment variables](./docs/env.md) while monitoring probes are configured
via [file](./docs/configuration.md) (defaults to `./probe.yml`).

## Build

Build tags allow building custom variants of the exporter with various probes
disabled.

* probefcgi
* probefile
* probehttp
* probemock
* probetcp
* probewebsocket

The [helper script](./scripts/build.sh) can be used as starting point.

## License

Prometheus Probe Exporter is licensed under [Apache 2.0](./LICENSE.txt).
