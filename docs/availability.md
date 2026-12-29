<img src="assets/section-headers/availability.svg" width="1012" alt="Sensor Availability"/>

[Project README](../README.md)

## Independent sensor states

| Metric | Value | Meaning |
|---|---:|---|
| `netatmo_sensor_present` | 1 | Present in the last successful API snapshot |
| `netatmo_sensor_present` | 0 | Previously known but absent from the snapshot |
| `netatmo_sensor_stale` | 0 | Measurement timestamp is valid and current |
| `netatmo_sensor_stale` | 1 | Timestamp is missing, invalid or too old |
| `netatmo_up` | 0 | API access or refresh failure |

## Missing sensors

Previously discovered sensors remain in an in-memory inventory
for up to 24 hours after their last successful observation.

Missing sensors expose a presence indicator instead of fabricated
weather measurements.

The inventory is not persisted across exporter restarts.

## Stale measurements

Stale weather measurements are omitted.
Battery, wireless signal and timestamp information remain available
when the API supplies those fields.

## API failures

A failed API refresh does not mark every known sensor as missing.
API health is reported independently.

Cached data remains subject to freshness checks.

## Zero values

Zero rainfall, wind speed and other valid zero measurements
are preserved when provided by the API.
