<img src="assets/section-headers/oauth.svg" width="1012" alt="OAuth Setup"/>

[Project README](../README.md)

## Authorization

Create a Netatmo developer application and configure its redirect URI
to match the exporter's externally reachable callback URL.

The callback path is `/auth/callback`.

## Setup workflow

1. Configure HTTPS and a strong setup password.
2. Open the exporter setup interface.
3. Enter the application credentials.
4. Authorize the application with Netatmo.
5. Confirm that the exporter can retrieve weather station data.

The protected setup interface uses the username `setup`.

## Persistent OAuth state

Application credentials and OAuth tokens are stored separately from
the source repository.

The exporter supports atomic token persistence and automatic renewal.
Preserve the state directory when upgrading or replacing containers.

## Recovery

If authorization is revoked or renewal fails permanently, inspect
the exporter logs and use the authorization interface to reconnect.

Do not publish client secrets, access tokens or refresh tokens.
Do not overwrite a newer token with an older backup during routine
rollback.
