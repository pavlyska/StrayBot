# Data, visibility, and recovery

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/data.md)

## What follows a player

One deployment can serve several Discord servers. Your Discord user ID connects your wallet, inventory, and cats across that game. The market, rankings, and wanderers span the game. Each server has its own encounter channel, scouting cooldown, shelter, climate, and weekly vote.

A private menu limits who sees that response. It does not make every underlying record private. Other players can inspect cats, visit homes, see listings, and meet travelling cats. The bot uses Discord identifiers to connect those features. Treat database exports as private player data.

## PostgreSQL

The [schema](../../internal/game/schema.sql) defines 23 tables. Use this map to find the records relevant to a problem.

| Tables | Purpose |
| --- | --- |
| `colonies` | Channel, locale, and next scheduled encounter by server |
| `players`, `inventory`, `likes` | Balances, streaks, titles, room layout, items, and home likes |
| `cats`, `ownership` | Cat traits, current owner, revision, and ownership history |
| `attempts`, `visits` | One guess per encounter and one pet per player per walk |
| `awards`, `errands` | One-time achievements and daily quest claims |
| `lots`, `stars`, `offers` | Listings, current bidder, favorites, swap and breeding offers |
| `trips_out`, `photos`, `friendships` | Expedition teams, deadlines, snapshots, and pair scores |
| `mail` | Preset card IDs, sender, recipient, delivery time, and capsule amounts |
| `shelters`, `votes`, `rescues` | Server progress, weekly votes, and rescue participants |
| `legends`, `legend_log`, `feed` | Wanderer custody, keeper history, and game news |

Changing a bot token does not migrate the database. Disabling scheduled encounters with `/stop` removes the channel schedule and leaves game progress intact. There is no player-facing command for deleting all account data. Review related records and backups before handling a deletion request.

## Redis

| State | Lifetime | Effect of losing it |
| --- | --- | --- |
| Server scouting cooldown | 5 minutes | A server may scout again early |
| Menu draft | 15 minutes after the latest saved step | Reopen the command and make a fresh selection |
| Command sync lock | Up to 5 minutes | Concurrent starts may repeat registration |
| Successful command fingerprint | 24 hours | The next startup checks commands again |

Do not clear an entire shared Redis database to fix one stale menu. A new menu is usually sufficient.

## Back up a standalone game

Run from the repository root. The example writes the archive to the parent directory. Use a private destination outside the repository and a unique filename for each backup. The temporary file in the database container lets Compose copy binary data without shell redirection.

```sh
docker compose -f compose.standalone.yaml exec -T db pg_dump -U stray -d stray -Fc -f /tmp/stray-check.dump
docker compose -f compose.standalone.yaml cp db:/tmp/stray-check.dump ../stray-check.dump
```

The copy inside the container is temporary. Remove that copy after verifying the external backup. Keep configuration and secrets separately. For managed PostgreSQL, use the provider’s backup mechanism or an appropriately configured PostgreSQL client.

## Restore drill

Open a terminal in the directory containing the copied archive.

Use a separate test PostgreSQL server. The following commands use your local PostgreSQL client’s configured connection. Verify the target host and role first. Stop if the test database already exists. Run each line separately and stop on error. Use a disposable environment without a production bot token.

```sh
pg_restore --list stray-check.dump
createdb stray_restore_check
pg_restore --exit-on-error --no-owner --no-privileges -d stray_restore_check stray-check.dump
psql -d stray_restore_check -c "SELECT count(*) AS players FROM players"
psql -d stray_restore_check -c "SELECT count(*) AS owned_cats FROM cats WHERE owner_id IS NOT NULL"
```

Compare the counts to the backup source at the time of capture. Check a known inventory, a current listing, and an album in an isolated test instance. The drill skips original owners and grants. Recreate appropriate database privileges before a production recovery. Record the backup date, code revision, and test result.
