# Stray 🐾

[Stray](../../README.md) · **English** · [Русский](../ru/README.md)

[Player guide](playing.md) · [Server setup and troubleshooting](hosting.md) · [How Stray works](development.md) · [License](../../LICENSE)

> **Bot listings require permission.** You need prior written permission from the original copyright holder(s) to list any Stray-based bot on a public bot monitoring site, directory, discovery service, ranking, or voting platform. This applies to free listings, forks, and renamed or modified bots. See [section 4 of the license](../../LICENSE).

Stray is a Discord game about collecting pixel cats and sending them on adventures between servers. A stray appears in a channel with a clue. Will it come closer for a fish, a cardboard box, or a ball of yarn?

![Eight Stray cats with different coats, eyes, and accessories](../../gallery.png)

Each cat has a persistent identity, a personality, and a passport. Stray draws its portraits and room scenes locally in Go. The interface supports English and Russian.

## Your first encounter

1. Use `/help` for information and links. Open `/menu` to browse the game privately. Use `/scout` to start an encounter everyone in the channel can join.
2. Read the clue and choose an item. The encounter lasts three minutes. Each player gets one guess, and the first correct answer wins the cat. The whole server shares a five-minute scouting cooldown.
3. Open `/cats` to see your new cat, change its outfit, or send it on a one-hour walk. Someone on another server running the same bot can use `/guest` to meet it. The first pet there adds that server to the cat’s passport.

## What you can do

| Activity | Commands |
| --- | --- |
| Browse your collection, discover traits, and see the most popular cats | `/cats`, `/dex`, `/inspect`, `/top` |
| Earn fish and gems through daily rewards, quests, and achievements | `/profile`, `/daily`, `/quests`, `/achievements` |
| Buy accessories, furnish a room, and visit other players’ homes | `/shop`, `/inventory`, `/equip`, `/decorate`, `/home` |
| List items, bid at auctions, trade cats, or breed a kitten | `/market`, `/sell`, `/bid`, `/trade`, `/breed` |
| Send up to three cats on an expedition and collect photos | `/expedition`, `/return`, `/album`, `/postcard` |
| Help the server shelter, join rescues, and vote for cat of the week | `/shelter`, `/donate`, `/rescue`, `/vote`, `/king` |

Commands open interactive menus. Pick a cat, choose an item, or enter a price directly in Discord.

## Documentation

| Reference | Contents |
| --- | --- |
| [All 52 commands](commands.md) | Find a command by section and check who can run it |
| [Traits and events](mechanics.md) | Rarity odds, inheritance, hourly events, and expedition bonuses |
| [Dokploy](dokploy.md) | Choose a Compose file, configure services, and verify a release |
| [Data and recovery](data.md) | Database tables, visibility, backups, and a restore drill |
| [Contributor checks](testing.md) | Reproduce gameplay flows and validate changes before release |

| I want to… | Read |
| --- | --- |
| Catch a cat, unlock accessories, and furnish a home | [Collection and home](playing.md#collection-and-home) |
| Calculate daily rewards and claim achievements | [Fish, gems, and titles](playing.md#fish-gems-and-titles) |
| Understand reserved bids, swaps, and breeding | [Trading and breeding](playing.md#trading-and-breeding) |
| Compare expedition times and rewards | [Travel and mail](playing.md#travel-and-mail) |
| Organize rescues and vote for a weekly winner | [Server events](playing.md#server-events) |
| Set permissions, update an instance, or fix missing commands | [Operator guide](hosting.md) |
| Follow a button click through the code or modify the game | [Developer guide](development.md) |


## Host your own bot

> [!IMPORTANT]
> Before running a fork, replace `OwnerID` in [internal/game/owner.go](../../internal/game/owner.go) with **your Discord user ID**. This account can use `/admin` to grant items and currency and change cat rarity. Server administrators do not automatically get this access.

### 1. Connect Discord

Create an application in the [Discord Developer Portal](https://discord.com/developers/applications). Obtain a bot token and install the app on a test server with the `bot` and `applications.commands` scopes.

Give the bot **View Channel**, **Send Messages**, **Embed Links**, and **Attach Files** in the game channel. Stray uses the Guilds gateway intent and needs no privileged intents.

### 2. Start a fresh game with Docker Compose

From the repository root, create a local `.env` file with the two settings below. Replace both values. Use the raw token without a `Bot ` prefix and a long random alphanumeric database password. Keep this file private.

```dotenv
DISCORD_TOKEN=your_discord_bot_token
POSTGRES_PASSWORD=your_random_alphanumeric_password
```

```sh
docker compose -f compose.standalone.yaml up -d --build
docker compose -f compose.standalone.yaml logs -f bot
```

The [standalone stack](../../compose.standalone.yaml) starts the bot, PostgreSQL 17, and Redis 7. Game data lives in the `pgdata` volume. This starts a new game with its own database. If you already have PostgreSQL and Redis, use the [existing-services stack](../../compose.dokploy.yaml) or run from source instead.

### 3. Check the game channel

Wait for `Stray online`, then try `/help` for links and `/menu` for game controls. A server **Administrator** can run `/setup`, choose the encounter channel and language, and press Save. Use `/stop` to turn automatic encounters off.

Stray registers commands globally for current and future servers. Run **one bot replica** per game. Back up PostgreSQL before upgrading, since Stray applies its [database schema](../../internal/game/schema.sql) at startup.

## Run from source

Use Go 1.26.2 or newer, PostgreSQL, and Redis 6.2 or newer. Copy [.env.example](../../.env.example) to `.env` and fill in the following settings.

| Variable | Purpose |
| --- | --- |
| `DISCORD_TOKEN` | Bot token from the Developer Portal |
| `DATABASE_URL` | PostgreSQL connection URL. The database role must be able to create tables, indexes, functions, and triggers in the target schema. |
| `REDIS_URL` | Redis connection URL for cooldowns, menu state, and command synchronization |
| `DISCORD_GUILD_ID` | Optional. Set only to refresh existing server-specific commands from an older installation. Leave empty for a new bot. |

```sh
go mod download
go run .
```

For Dokploy, follow the [deployment guide](dokploy.md).

## Optional custom emoji

Stray uses Unicode by default. The repository includes 40 original pixel emoji for menus, items, currencies, and actions.

![The 40 Stray interface emoji, including a paw, compass, top hat, and aquarium](../../assets/emoji-preview.png)

1. Choose a server with 40 free static emoji slots and give the bot **Create Expressions**.
2. Only the bot owner (`OwnerID`) can run `/sc`. If the command is hidden, use **Install emoji** in `/help`. The bot uploads the artwork and sends you a private configuration file. It reuses matching static emoji, so you can run it again after freeing up slots.
3. Copy the returned lines into [emojis.conf](../../emojis.conf) and restart Stray. For Docker, rebuild the image or mount the file at `/app/emojis.conf` read-only.

The configuration is shared across servers. Grant **Use External Emojis** where the bot needs to display emoji hosted on another server. Leave individual entries empty to keep their Unicode defaults.

## Development

| Directory | Contents |
| --- | --- |
| [cogs](../../cogs/) | Encounters, collections, trading, the economy, travel, and world events |
| [internal/game](../../internal/game/) | Discord interaction routing, menus, transactions, and game state |
| [internal/art](../../internal/art/) | Deterministic cat portraits and scene rendering |
| [cmd](../../cmd/) | Go generators for the gallery, banners, and emoji |
| [lang](../../lang/) | English and Russian strings |
| [assets](../../assets/) | Static PNGs embedded in the bot at build time |

Run the local checks from the repository root.

```sh
go test ./...
go vet ./...
```

For integration tests, set `STRAY_TEST_DB` to a **disposable PostgreSQL database** and run `go test -count=1 -v ./...`. These tests create tables and write game data. The live Discord command check is separate and runs only when `STRAY_VERIFY_COMMANDS=1`.

To rebuild the artwork, run `go generate ./assets` for the banners and emoji, then `go run ./cmd/gallery` for the cat gallery.

### Contributing

When changing gameplay, include a test that demonstrates the behavior. Keep the English and Russian translation keys, format arguments, and list order aligned. Preserve the mapping from existing cat seeds to their traits so players keep the cats they collected.

## License

Stray is **source-available for noncommercial use** under the [Stray Noncommercial License 1.0](../../LICENSE). You can run a free community bot, study the code, modify it, and share free forks. Keep the license and notices, mark your changes, and use the same terms for modified versions.

Monetization is prohibited, including paid access, managed hosting for a fee, paid upgrades, advertising, sponsorships, and donations tied to operating or distributing Stray. You can pay your own hosting bills. Players can trade in-game fish and items that have no real-world value.
