# How Stray works

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/development.md)

## Follow a purchase through the code

Consider a player who selects **Buy** and chooses a top hat.

1. [main.go](../../main.go) builds the command list and routes. [commands.go](../../commands.go) maps `buy` to the economy handler. [sync.go](../../sync.go) registers the slash command definitions.
2. [router.go](../../internal/game/router.go) acknowledges the interaction and determines whether to open a menu, continue a draft, or run a handler. Most interactions use private replies. Public scouting and guest encounters are exceptions.
3. [flow.go](../../internal/game/flow.go) builds the item picker. Redis stores a draft tied to the server and player. Each step consumes its previous key with `GETDEL`. A stale button cannot reuse that step. The final confirmation passes the selected item ID to the handler.
4. [actions.go](../../internal/game/actions.go) starts a PostgreSQL transaction. [economy.go](../../cogs/economy/economy.go) checks the item ID, debits the correct currency, and increments inventory. A failed requirement rolls back the transaction.
5. [panel.go](../../internal/game/panel.go) converts the result into Discord Components V2, including text, buttons, and artwork. [errors.go](../../internal/game/errors.go) handles failures at the interaction boundary. A failed response upload does not rerun the purchase.

**Why both Redis and PostgreSQL?** Redis tracks the current UI step. PostgreSQL decides whether the purchase is still valid. A player can spend their balance elsewhere between opening the menu and pressing Confirm.

## Code map

| Area | Entry points | Responsibilities |
| --- | --- | --- |
| Encounters | [hunt](../../cogs/hunt/hunt.go), [game](../../internal/game/game.go) | Schedule spawns, enforce the scouting cooldown, record attempts, and award the first correct claim |
| Collection | [collection](../../cogs/collection/collection.go), [travel](../../cogs/travel/travel.go) | Browse cats, cycle accessories, start walks, and record visits |
| Economy | [economy](../../cogs/economy/economy.go) | Balances, streaks, inventory, homes, and one-time rewards |
| Marketplace | [market](../../cogs/market/market.go), [social](../../cogs/market/social.go) | Listings, bids, expiration, swaps, ownership changes, and breeding |
| World | [world](../../cogs/world/world.go), [explore](../../cogs/world/explore.go) | Weather, shelter events, votes, expeditions, and mail |
| Administration | [admin](../../cogs/admin/admin.go), [owner](../../internal/game/owner.go), [emoji installer](../../internal/game/emojis.go) | Owner-only grants and server-admin emoji installation |

## Data and background jobs

[The schema](../../internal/game/schema.sql) defines the database tables, constraints, indexes, and ownership trigger. When a cat changes hands, the game records the new owner and revision. A first acquisition can earn fish. A transfer clears the equipped accessory and invalidates related offers.

The encounter loop checks due channels every 30 seconds and removes unclaimed expired cats. Market settlement runs at startup and once per minute, processing up to 100 due listings per pass. A bid reserves fish before the auction ends. Keep settlement and player actions consistent when changing how balances or ownership are updated.

## Artwork and localization

- [Cat portraits](../../internal/art/cat.go) derive traits from a stored seed. Existing cats must retain their appearance after an update. Version any change that would reinterpret old seeds.
- [Scenes](../../internal/art/scene.go) combine backgrounds with current player or expedition data. Static [menu banners](../../assets/menus/) are embedded at build time. An existing image on a result takes precedence over a banner.
- [Emoji mappings](../../internal/icons/icons.go) translate symbolic keys to inline Discord markup or a component emoji field. Keep server-specific IDs in [emojis.conf](../../emojis.conf).
- [English](../../lang/EN-en.json) and [Russian](../../lang/RU-ru.json) must agree on keys, format arguments, and the order of pipe-separated choices. An item’s position determines its numeric ID.

## Make a change

### Add a menu action

1. Register the handler in [commands.go](../../commands.go) or the base routes in [main.go](../../main.go). Add both `cmd.<name>` and `ui.<name>` to each language.
2. Add the action to the appropriate section in [panel.go](../../internal/game/panel.go). Check navigation and any server or owner permission checks in the handler.
3. For multi-step actions, define the fields and confirmation behavior in [flow.go](../../internal/game/flow.go). Validate ownership, quantities, and prices again inside the transaction.
4. Choose an icon in [emojis.go](../../internal/game/emojis.go) and add static art to the [banner generator](../../cmd/banners/) if needed. Update the expected action count and banner coverage in [panel tests](../../internal/game/panel_test.go).
5. Test both locales and a stale or repeated interaction. Restart the development bot to synchronize command changes.

### Change a shop item

Keep item IDs stable. Update both translated `pick.item` lists and the authoritative price in the economy handler. If you add an item, review the accessory and furniture ranges, room bit flags, owner grants, market validation, and artwork. Test purchase, use, resale, and removal with one copy and multiple copies.

## Verify the change

Run these commands from the repository root.

```sh
go test ./...
go vet ./...
go test ./internal/art -run '^$' -bench . -benchmem
```

Set `STRAY_TEST_DB` in the test process environment to a disposable PostgreSQL database to exercise real transactions with `go test -count=1 -v ./...`. The tests use an in-memory Redis substitute. They create schemas and write game records. Keep production credentials out of the test environment.

The optional [live command check](../../discord_verify_test.go) reads Discord’s global command list when `STRAY_VERIFY_COMMANDS=1`. It requires a bot token. Use a separate development application.

Regenerate assets only when changing the artwork. Review the resulting PNGs alongside the generator changes.

```sh
go generate ./assets
go run ./cmd/gallery
```

Before distributing a fork, review the [license](../../LICENSE). Preserve notices, describe your changes, and keep the same terms. Public bot directory listings require separate written permission.
