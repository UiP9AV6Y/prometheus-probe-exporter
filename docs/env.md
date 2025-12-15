# Environment variables

[Commandline arguments](./cli.md) take precedence over configuration provided
via environment variables.

| Environment variable | Commandline argument |
| -------------------- | -------------------- |
| PROMETHEUS_PROBE_EXPORTER_WEB_SYSTEMD_SOCKET | `--web.systemd-socket` |
| PROMETHEUS_PROBE_EXPORTER_WEB_LISTEN_ADDRESS | `--web.listen-address` |
| PROMETHEUS_PROBE_EXPORTER_WEB_CONFIG_FILE | `--web.config.file` |
| PROMETHEUS_PROBE_EXPORTER_COLLECTOR_GOLANG | `--collector.golang` |
| PROMETHEUS_PROBE_EXPORTER_COLLECTOR_PROCESS | `--collector.process` |
| PROMETHEUS_PROBE_EXPORTER_COLLECTOR_VERSION | `--collector.version` |
| PROMETHEUS_PROBE_EXPORTER_LOG_LEVEL | `--log.level` |
| PROMETHEUS_PROBE_EXPORTER_LOG_FORMAT | `--log.format` |
| PROMETHEUS_PROBE_EXPORTER_LOG_PING | `--log.ping` |
| PROMETHEUS_PROBE_EXPORTER_LOG_PROBER | `--log.prober` |
| PROMETHEUS_PROBE_EXPORTER_CONFIG_FILE | `--config.file` |
| PROMETHEUS_PROBE_EXPORTER_SECRETS_ENV_PREFIX | `--secrets.env-prefix` |
