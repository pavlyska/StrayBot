# Operating a Stray instance

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/hosting.md)

## Choose a deployment

| Situation | Start here | Where the game lives |
| --- | --- | --- |
| First installation with Docker | [Standalone quick start](README.md#host-your-own-bot) | PostgreSQL in the Compose project’s `pgdata` volume |
| Existing PostgreSQL and Redis | [Compose for existing services](../../compose.dokploy.yaml) | The databases named by your connection URLs |
| Development on your machine | [Run from source](README.md#run-from-source) | Your local or dedicated development services |

Keep one running replica per game. Servers using the same instance share players, cats, and the marketplace. Running a separate fork with a separate database creates an independent game. The bot makes outbound connections to Discord, PostgreSQL, and Redis. It does not need a public HTTP port.

Before building, set the owner account in [owner.go](../../internal/game/owner.go). Review the [license](../../LICENSE) before inviting players. Public bot listings require prior written permission from the original copyright holder(s), including for modified and renamed instances. Private uptime checks are allowed.

## Permissions and first launch

| Who | Permission | What it enables |
| --- | --- | --- |
| Bot | View Channel, Send Messages, Embed Links, Attach Files | Encounters, menus, and PNG attachments |
| Bot | Create Expressions | Uploading the optional emoji pack with `/sc` |
| Bot | Use External Emojis | Using the installed pack outside its home server |
| Member | Administrator | Configure the encounter channel with `/setup` or disable it with `/stop` |
| Bot owner | `OwnerID` | Run `/sc` on the current server |
| Configured owner | Discord user ID matches `OwnerID` | Open `/admin` for personal grants and rarity changes |

1. Check for `Stray online` in the logs. Open `/menu` and switch sections. Each section should display its own banner.
2. Open `/setup` as an administrator. Choose a text channel and public encounter language in the same panel, then press Save. Stray checks its permissions in that channel. Personal menus and command descriptions follow the Discord client language, with Russian for Russian clients and English otherwise.
3. Use `/scout` for an immediate public test. Automatic encounters are scheduled separately. The scheduler checks every 30 seconds and picks a delay of 30–60 minutes after a scheduled encounter.
4. To test travel, invite the same bot to a second server. Send a cat walking on the first server and have another account call `/guest` on the second.

## Owner panel

Open `/admin` with the account configured in [owner.go](../../internal/game/owner.go). Choose an item, fish, gems, or a rarity change. Review the selection and confirm. The panel only changes the owner's own inventory, balance, or cats. There is no recipient picker.

| Action | Limit per confirmation |
| --- | --- |
| Add an item | 1 to 1,000,000 copies of a single shop item |
| Add fish or gems | 1 to 1,000,000,000,000 units of the selected currency |
| Change rarity | One owned cat and one of six ranks. The other traits are preserved. |

If a cat is unavailable, wait for its walk to finish, collect expedition rewards, or resolve its listing first. Grants affect the real economy of the connected game. Use a separate test database for experiments.

## Configuration and persistence

For a fresh standalone stack, set `DISCORD_TOKEN` and `POSTGRES_PASSWORD`. Compose constructs the internal connection URLs. For existing services, set `DISCORD_TOKEN`, `DATABASE_URL`, and `REDIS_URL`. Inside a container, `localhost` points to that container. Use a reachable service name or database host.

PostgreSQL stores ownership, inventory, balances, offers, votes, photos, and server settings. Redis holds short-lived interaction drafts, cooldowns, and command synchronization state. If Redis loses its data, players may need to reopen a menu. A PostgreSQL backup is essential for restoring a game.

At startup, Stray registers slash commands globally. New servers inherit them. The optional `DISCORD_GUILD_ID` refreshes matching local overrides on an older installation. It does not restrict where global commands appear. Redis caches the command definitions’ fingerprint for 24 hours. Changing a command definition causes the next startup to sync it again.

## Custom emoji

Follow the [emoji installation steps](README.md#optional-custom-emoji). The installer checks for existing static emoji named `stray_*`. It reuses matching names, even if an image was uploaded manually. If an upload fails, keep the returned mappings, check permissions and available slots, then rerun `/sc`.

The command returns configuration privately. It does not write to the running container. Replace the corresponding entries in [emojis.conf](../../emojis.conf). For example, `coin = stray_coin:123456789012345678` maps the coin symbol. Leave a value empty to use its Unicode fallback. Restart the process after editing the active configuration. Rebuild if it was copied into a Docker image.

## Update an existing game

1. Back up PostgreSQL and confirm that you can restore the backup to a separate database. Save the active environment and emoji configuration privately.
2. Review changes to [schema.sql](../../internal/game/schema.sql). Startup applies the schema using the configured database role. New indexes can take time on large tables.
3. Keep the existing Compose project name, volume, and connection settings. For the standalone stack, run the following from the repository root.

```sh
docker compose -f compose.standalone.yaml up -d --build bot
docker compose -f compose.standalone.yaml logs --tail=100 bot
```

4. Check an existing player’s `/profile` and `/cats` before announcing the update. If data appears missing, verify the database and volume before making changes. Avoid `docker compose down -v` on a live game because it removes project volumes.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| No commands appear | Verify the application, the installation scopes, channel command permissions, and startup logs. Allow time for Discord to refresh global commands. |
| A menu choice expired | Reopen the command. Drafts are single-use and expire after 15 minutes. Check Redis connectivity if fresh choices also fail. |
| A purchase result could not be displayed | Check `/inventory`, `/profile`, and `/history` before retrying. The database may have committed before the Discord upload failed. |
| A cat is unavailable | Check its walk timer, active market listing, and `/return` for unclaimed expeditions. |
| Scheduled encounters stopped | Verify the configured channel still exists and the bot can attach files there. Select the channel again in `/setup`. |
| Emoji work on only one server | Check Use External Emojis on the destination server and confirm the original emoji still exist. |
| The database fails during startup | Verify host reachability and schema permissions. Standalone and existing-services Compose files use different connection settings. |

When reporting a problem, include the command, approximate time, bot version, and relevant error code. Remove tokens, connection URLs, webhook URLs, and private player data from logs.
