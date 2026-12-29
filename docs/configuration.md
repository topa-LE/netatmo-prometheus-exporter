<img src="assets/section-headers/configuration.svg" width="1012" alt="Configuration"/>

[Project README](../README.md)

## Runtime configuration

| Environment variable | Purpose |
|---|---|
| `NETATMO_EXPORTER_ADDR` | HTTP or HTTPS listener address |
| `NETATMO_EXPORTER_EXTERNAL_URL` | Externally reachable exporter URL |
| `NETATMO_EXPORTER_TOKEN_FILE` | Persistent OAuth token file |
| `NETATMO_REFRESH_INTERVAL` | API refresh interval |
| `NETATMO_AGE_STALE` | Measurement freshness threshold |
| `NETATMO_LOG_LEVEL` | Logging verbosity |
| `NETATMO_MODULE_LABEL_MODE` | Native module naming mode |
| `NETATMO_MODULE_LABEL_MAP_FILE` | JSON mapping file |
| `NETATMO_TLS_CERT_FILE` | TLS certificate path |
| `NETATMO_TLS_KEY_FILE` | TLS private key path |
| `NETATMO_SETUP_PASSWORD` | Setup and runtime interface protection |

The reference deployment uses an eight-minute refresh interval
and a sixty-minute freshness threshold.

## Module mapping

An explicit mapping translates original Netatmo module names
into stable Prometheus labels.

```json
{
  "Example Indoor Module": "sensor_indoor",
  "Example Rain Gauge": "sensor_rain"
}
```

Use the `original` mode with explicit mappings to preserve names
for modules that are not listed in the mapping file.

The `snake_case` mode provides normalized names.

Avoid changing established labels after historical data has been
collected. Label changes create new Prometheus time series.

## Environment template and mounted files

The environment template contains empty credential fields.

Configure real credentials only in local deployment state.
TLS and module mapping paths refer to container paths.
Provide additional read-only bind mounts where required.
