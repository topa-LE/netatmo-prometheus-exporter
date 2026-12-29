<img src="assets/section-headers/security.svg" width="1012" alt="Security"/>

[Project README](../README.md)

## Transport security

HTTPS is supported using a certificate and private key supplied
through runtime configuration.

Configure both TLS file paths together.

Use a certificate trusted by the Prometheus client.
Do not disable certificate verification for routine operation.

## Setup protection

Configure a strong setup password of at least sixteen characters.

The protected setup interface uses HTTP Basic Authentication.
Use HTTPS whenever password protection is enabled.

TLS and setup password protection are configurable features.
Do not assume that they are enabled by default.

## Public endpoints

The metrics and version endpoints are not protected by the setup
password. Restrict access using firewall rules or a trusted
reverse proxy where appropriate.

## Credentials

- Keep application credentials and tokens outside Git.
- Keep `.env` files local.
- Restrict private credential and token files to mode `0600`.
- Protect backups containing OAuth state.
- Never include secrets in screenshots, logs or issue reports.

## Exposure

Do not expose an unprotected exporter directly to the Internet.
