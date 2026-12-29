<img src="assets/section-headers/troubleshooting.svg" width="1012" alt="Troubleshooting"/>

[Project README](../README.md)

## Exporter health

Check container state and recent logs.

```shell
docker compose ps
docker compose logs --tail=100
```

## Missing weather measurements

Inspect `netatmo_up`, sensor presence, freshness and the original
measurement timestamp.

A dry rain gauge should report a valid zero when the API supplies it.
A missing or stale measurement must not be interpreted as zero.

## Prometheus connection

Check target health, TLS trust and the configured metrics endpoint.

Confirm that Prometheus has received a new scrape before evaluating
a configuration change.

## OAuth failures

Inspect logs without exposing credentials.
Verify persistent state permissions and the configured callback URL.

Reconnect only when authorization recovery is necessary.

## Duplicate sensor labels

Check home, station and module identities.
Review explicit module mappings for collisions.

## Configuration rollback

Restore the previous validated configuration and image if necessary.
Do not overwrite a newer OAuth token with an older backup.
