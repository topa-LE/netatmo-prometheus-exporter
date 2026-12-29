<p align="center"><img src="docs/assets/section-headers/project.svg" width="837" alt="Netatmo Prometheus Exporter"/></p>

# Netatmo Prometheus Exporter

A self-hosted Prometheus exporter for Netatmo weather stations, with native module naming, OAuth credential management, sensor availability tracking and optional HTTPS transport.

**Release:** 1.0.0 · **Language:** Go · **License:** MIT

## Documentation

<table width="837">
<tr>
<td width="279" align="center"><a href="docs/overview.md"><img src="docs/assets/navigation/overview.svg" width="279" alt="Overview"/></a></td>
<td width="279" align="center"><a href="docs/installation.md"><img src="docs/assets/navigation/installation.svg" width="279" alt="Installation"/></a></td>
<td width="279" align="center"><a href="docs/configuration.md"><img src="docs/assets/navigation/configuration.svg" width="279" alt="Configuration"/></a></td>
</tr>
<tr>
<td width="279" align="center"><a href="docs/oauth.md"><img src="docs/assets/navigation/oauth.svg" width="279" alt="OAuth Setup"/></a></td>
<td width="279" align="center"><a href="docs/metrics.md"><img src="docs/assets/navigation/metrics.svg" width="279" alt="Sensor Metrics"/></a></td>
<td width="279" align="center"><a href="docs/multi-station.md"><img src="docs/assets/navigation/multi-station.svg" width="279" alt="Multi-Station"/></a></td>
</tr>
<tr>
<td width="279" align="center"><a href="docs/availability.md"><img src="docs/assets/navigation/availability.svg" width="279" alt="Sensor Availability"/></a></td>
<td width="279" align="center"><a href="docs/security.md"><img src="docs/assets/navigation/security.svg" width="279" alt="Security"/></a></td>
<td width="279" align="center"><a href="docs/prometheus.md"><img src="docs/assets/navigation/prometheus.svg" width="279" alt="Prometheus"/></a></td>
</tr>
<tr>
<td width="279" align="center"><a href="docs/release.md"><img src="docs/assets/navigation/release.svg" width="279" alt="Release Quality"/></a></td>
<td width="279" align="center"><a href="docs/troubleshooting.md"><img src="docs/assets/navigation/troubleshooting.svg" width="279" alt="Troubleshooting"/></a></td>
<td width="279" align="center"><a href="docs/license.md"><img src="docs/assets/navigation/license.svg" width="279" alt="License"/></a></td>
</tr>
</table>

<img src="docs/assets/section-headers/architecture.svg" width="837" alt="System Architecture"/>

<img src="docs/assets/architecture.svg" width="837" alt="Architecture diagram"/>

## Features

- Native module label mapping and snake_case naming.
- Multiple weather stations and homes.
- Temperature, humidity, pressure, CO2, noise, rain and wind metrics.
- Battery and wireless signal monitoring.
- Independent sensor presence and freshness indicators.
- Preservation of valid zero measurements.
- Cached API access with concurrent refresh protection.
- OAuth token persistence and automatic token renewal.
- Optional HTTPS and password-protected setup.

## Release Status

Release 1.0.0 has passed collector regression tests, race tests and a production deployment acceptance test.

| Acceptance criterion | Result |
|---|---:|
| Weather station modules | 7/7 |
| Existing sensor series | 43/43 |
| Presence and freshness series | 14/14 |
| Total sensor series | 57/57 |
| Preserved Prometheus label identities | 57/57 |
| Container restarts at acceptance | 0 |

These counts describe the validated reference installation, not a fixed requirement for every deployment.

## Getting Started

Read the [installation guide](docs/installation.md) and [OAuth setup guide](docs/oauth.md) before deploying.

## Attribution

This project builds on the work of Robert Jacob and contributors to [xperimental/netatmo-exporter](https://github.com/xperimental/netatmo-exporter). Original MIT copyright and license notices are retained.

See [License and Attribution](docs/license.md).
