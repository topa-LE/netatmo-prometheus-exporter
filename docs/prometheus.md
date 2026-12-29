<img src="assets/section-headers/prometheus.svg" width="1012" alt="Prometheus"/>

[Project README](../README.md)

## HTTPS scraping

Example configuration for an exporter using HTTPS on port 9211:

```yaml
scrape_configs:
  - job_name: netatmo
    scheme: https
    metrics_path: /metrics
    tls_config:
      ca_file: /etc/prometheus/certs/netatmo-ca.crt
    static_configs:
      - targets:
          - exporter.example.net:9211
```

Replace the example hostname and certificate path with your
deployment settings.

## Stable labels

Native module mapping avoids redundant Prometheus metric relabeling.

When migrating an existing installation, compare the complete
label identities before removing legacy rules.

Validate the configuration with `promtool check config`
before reloading Prometheus.

## Example queries

```promql
netatmo_sensor_temperature_celsius

netatmo_sensor_present == 0

netatmo_sensor_stale == 1

netatmo_up == 0
```

The freshness indicator describes sensor measurements, while
Prometheus target health describes the scrape connection.
