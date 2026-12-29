<img src="assets/section-headers/installation.svg" width="1012" alt="Installation"/>

[Project README](../README.md)

## Requirements

- Docker with Docker Compose.
- A Netatmo developer application.
- Persistent storage for OAuth state.
- Network access to the Netatmo API.
- Prometheus for time-series collection.

## Local image preparation

The release uses the image tag
`topa-le/netatmo-prometheus-exporter:1.0.0`.

Until a public image distribution is available, prepare the image
from the repository Dockerfile or load a verified release archive.

```shell
docker build -t topa-le/netatmo-prometheus-exporter:1.0.0 .
```

## Compose configuration

Review the repository Compose file and environment template before
deployment. Supply deployment-specific settings locally.

```shell
cp .env.example .env
chmod 600 .env
```

## Configure before starting

Edit the local environment file before starting the service.
Set the correct external URL and OAuth callback URL.
Configure HTTPS and a strong setup password for remote access.
Keep unprotected endpoints on trusted networks only.

After completing the configuration, validate and start:

```shell
docker compose config --quiet
docker compose up -d --no-build
```

## Persistent state

Preserve the exporter state directory across container replacements.
Do not run two exporters using the same OAuth refresh token.

## Production deployment

Use a fixed image version, retain the previous image and configuration,
validate the metrics endpoint, and verify fresh Prometheus samples.

Configure HTTPS and setup protection before exposing the service.
See [Security](security.md).

## Optional HTTPS and module mapping

The environment template includes native TLS, module mapping
and setup password settings.

Configure read-only Compose bind mounts for certificate,
private key and module mapping files when required.

Configured paths refer to files inside the container.
The standard Compose file does not automatically mount them.

Ensure that the container runtime user can read the required
files. Keep private keys outside source control.

Use the actual HTTPS endpoint as the external URL and configure
the corresponding Netatmo callback URL.

An empty setup password does not provide password protection.
Never expose an unprotected setup interface to untrusted networks.
