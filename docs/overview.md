<img src="assets/section-headers/overview.svg" width="1012" alt="Overview"/>

[Project README](../README.md)

## Purpose

The exporter retrieves weather station data from the Netatmo API
and exposes Prometheus-compatible metrics.

The exporter caches API responses to avoid unnecessary requests.
Concurrent scrapes share the refresh mechanism.

Prometheus stores measurements independently of the exporter.
Dashboard applications query Prometheus rather than the Netatmo API.

## Data flow

<img src="assets/architecture.svg" width="837" alt="Architecture"/>

The exporter does not require MQTT, Telegraf or InfluxDB.

## Design principles

- Preserve original measurements and timestamps.
- Distinguish zero measurements from missing values.
- Keep sensor identity stable across scrapes.
- Separate API failures from individual sensor availability.
- Keep OAuth credentials outside source control.
