<img src="assets/section-headers/multi-station.svg" width="1012" alt="Multi-Station"/>

[Project README](../README.md)

## Multiple weather stations

The exporter supports weather stations in multiple homes and
multiple stations within the same home.

## Identity

Each sensor is identified by the combination of:

- Home.
- Station.
- Module.

The module label mapping is applied consistently to linked modules.

Label collisions within the same home and station are rejected
rather than silently merging measurements.

## Adding stations

Authorize access to the additional station through Netatmo.
The exporter discovers stations returned by the API.

New modules can use their original names or the configured
normalization mode.

Use the home and station labels when building dashboards.
Do not aggregate unrelated stations unintentionally.
