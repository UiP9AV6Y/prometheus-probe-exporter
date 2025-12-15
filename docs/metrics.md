# Metrics

Exposed metrics can be grouped into two categories: exporter and probe related

## Probes

Labels are based on the configured probes and have a stable cardinality;
*module* is the probe implementation and *probe* the name used in the
configuration. Metric names are prefixed with `prober_` to be distinctive
from the metrics provided by the Prometheus Blackbox exporter, which
uses `probe_`.

| metric | labels | type |
| ------ | ------ | ---- |
| prober_module_success_total | module, probe | counter |
| prober_module_failure_total | module, probe | counter |
| prober_module_avg_execution_time_seconds | module, probe | gauge |
