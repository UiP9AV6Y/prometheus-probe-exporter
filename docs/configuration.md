# Configuration file

The exporter probes are declared as mapping in YAML format. The toplevel
keys are the various probe types, with the values being mappings from name
to the actual probe configuration.

```yaml
file:
  example:
    path: /tmp/example.txt
```

The above example configures a `file` probe named *example* which
defines a single input parameter _path_.
