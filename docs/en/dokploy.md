# Deploying with Dokploy

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/dokploy.md)

## Choose storage before deploying

Create a Docker Compose service in your Dokploy project. Connect the repository and select the branch or revision to build. Set the Compose path relative to the repository root. Start with automatic deployment disabled if you want to review changes before each release.

| Setting | Existing services | New standalone game |
| --- | --- | --- |
| Compose path | [./compose.dokploy.yaml](../../compose.dokploy.yaml) | [./compose.standalone.yaml](../../compose.standalone.yaml) |
| Required variables | `DISCORD_TOKEN`, `DATABASE_URL`, `REDIS_URL` | `DISCORD_TOKEN`, `POSTGRES_PASSWORD` |
| Optional | `DISCORD_GUILD_ID` | `DISCORD_GUILD_ID` |
| Storage | Your existing PostgreSQL and Redis | New PostgreSQL and Redis services, persistent PostgreSQL volume |

The standalone configuration constructs both URLs internally. Switching to it does not migrate an existing game. Keep the same project and volume when redeploying.

## Deploy and verify

1. Set your Discord user ID in [owner.go](../../internal/game/owner.go) before building. Keep secrets in the service environment. Do not pass them as Docker build arguments.
2. Paste the raw bot token without a `Bot ` prefix. For standalone PostgreSQL, use a long random alphanumeric password. For external services, use URLs reachable from the bot container and follow your provider’s TLS settings.
3. Check that the bot can reach Discord and the data services. No inbound public web route is needed. Keep one replica.
4. Deploy and look for `Stray online`. Open `/help`, verify the expected profile, and choose a channel and language in `/setup`. Check [permissions](hosting.md) if attachments are missing.
5. For updates, first perform a [backup and restore drill](data.md). If an update fails, inspect the logs and schema changes before selecting the previous revision. Rolling back code does not undo database changes.

Use Stop in Dokploy to deliberately take the game offline. The Compose restart policy is `unless-stopped`.
