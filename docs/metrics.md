<img src="assets/section-headers/metrics.svg" width="1012" alt="Sensor Metrics"/>

[Project README](../README.md)

## Sensor measurements

Sensor metrics use the `netatmo_sensor_` prefix.

| Metric suffix | Unit or meaning |
|---|---|
| `temperature_celsius` | Degrees Celsius |
| `humidity_percent` | Relative humidity |
| `co2_ppm` | Carbon dioxide concentration |
| `noise_db` | Sound level |
| `pressure_mb` | Atmospheric pressure |
| `rain_amount_mm` | Rainfall measurement |
| `rain_amount_last_hour_mm` | Rainfall during the last hour |
| `rain_amount_today_mm` | Daily rainfall |
| `wind_strength_kph` | Wind speed |
| `wind_direction_degrees` | Wind direction |
| `wind_gust_strength_kph` | Gust speed |
| `wind_gust_direction_degrees` | Gust direction |
| `battery_percent` | Battery level |
| `rf_signal_strength` | Netatmo RF signal indicator |
| `wifi_signal_strength` | Netatmo Wi-Fi signal indicator |
| `updated` | Original measurement Unix timestamp |
| `present` | Sensor presence indicator |
| `stale` | Measurement freshness indicator |

Metrics depend on module type and the fields supplied by the API.

## Exporter health

`netatmo_up` indicates successful Netatmo API access.

## Sensor identity

Sensor measurements use the `module`, `station` and `home` labels.

A missing measurement is not replaced with a synthetic zero.
A valid zero rainfall measurement remains a valid measurement.

Wireless signal indicators are native Netatmo values, not percentages.
