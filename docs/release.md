<img src="assets/section-headers/release.svg" width="1012" alt="Release Quality"/>

[Project README](../README.md)

## Release 1.0.0

The validated release includes:

- Native module naming.
- Multi-station regression tests.
- Missing and stale sensor detection.
- Preservation of valid zero measurements.
- Concurrent scrape and refresh protection.
- OAuth credential setup and atomic token storage.
- Optional HTTPS transport.

## Quality gates

The release candidate passed Go tests, race detector tests,
concurrency regression tests and Go vet.

The production reference installation confirmed:

| Check | Result |
|---|---:|
| Modules present | 7 |
| Modules fresh | 7 |
| Native sensor series | 57 |
| Prometheus sensor series | 57 |
| Preserved label identities | 57 |
| Container restarts at acceptance | 0 |

## Image integrity

Release verification includes archive checksums, image configuration
digest, filesystem layers, operating system and architecture.

Use the actual image inspection results rather than copying
an intermediate build identifier.

## Deployment and rollback

Keep the previous image and configuration until the new release
has passed its operational acceptance test.

Preserve current OAuth state during rollback.

## Publication status

Production deployment is complete. Public repository and image
publication are separate release activities.

Long-term unattended OAuth renewal remains an operational
verification item.

## Controlled publication

The inherited automatic package publication workflow is disabled.
Source code, container images and release archives are published
through separately authorized release operations.

The pull-request validation workflow remains available.
