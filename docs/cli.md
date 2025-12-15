# Commandline arguments

Basic settings for the Prometheus exporter.

## Collectors

Apart from the probe metrics itself, the exporter can expose additional
data about its own internal state.

* `--[no-]collector.golang`

  Collect and expose Golang metrics.
* `--[no-]collector.process`

  Collect and expose process metrics.
* `--[no-]collector.version`

  Collect and expose version metrics.

## Logging

Change the log verbosity of various subsystems.

* `--log.format`

  Output format. Affects all loggers equaly.

  Valid values: logfmt, json

  Default: logfmt


* `--log.level`

  Only log messages with the given severity
                                
  Valid values: debug, info, warn, error

  Default: info

* `--log.ping`

  Same as `--log.level` but for incoming health requests.

* `--log.prober`

  Same as `--log.level` but for probe activity.

## Configuration

Settings for further application settings.

* `--config.file`

  Probe exporter configuration file.

  Default: ./probe.yml

* `--[no-]config.check`

  Validate the configuration file and exit
  instead of starting the application.

* `--secrets.env-prefix`

  Prefix for environment variables containing secrets
  used in the configuration file.
