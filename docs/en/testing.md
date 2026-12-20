# Testing and release checklist

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/testing.md)

## Local checks

Run from the repository root. Start without live Discord credentials or production database settings.

```sh
go test -count=1 ./...
go vet ./...
go test ./internal/art -run '^$' -bench . -benchmem -count=3
```

Use the same machine and similar load to compare benchmark runs. Compare time per operation, bytes, and allocations. The benchmarks measure local PNG rendering, excluding network and database latency.

| Check | What it covers |
| --- | --- |
| [Panel tests](../../internal/game/panel_test.go) | Menu navigation, banner attachments, owner restrictions, and drafts |
| [Failure handling](../../internal/game/errors_test.go) | A panic or rejected upload produces a fallback without running the action twice |
| [Emoji installer](../../internal/game/emojis_test.go) | Partial uploads, duplicate prevention, and the 50-image ceiling |
| [Registration](../../sync_test.go) | Global and legacy commands, cached definitions, and failed sync retries |
| [Regression tests](../../regression_test.go) | Wardrobe unlocks and repeated reward claims with PostgreSQL |
| [Systems](../../systems_test.go) | Command definitions, inherited traits, scenes, and cross-feature game flows |

## Integration checks

1. Set `STRAY_TEST_DB` in the shell to a disposable database. Use a test role that can create schemas. Never use your game database.
2. Run `go test -count=1 -v ./...`. Inspect skipped tests. Without the variable, a green local run can omit PostgreSQL checks.
3. For an optional live check, deploy a separate test application first. Set its `DISCORD_TOKEN` and `STRAY_VERIFY_COMMANDS=1` in the shell. Run `go test -run '^TestVerifyLiveCommands$' -count=1 -v .`. This checks the global command list. It does not exercise button clicks or send chat messages.
4. Remove the test settings from the shell when finished.

## Manual scenarios

| Action | Expected result |
| --- | --- |
| Open `/help` in each language and switch sections | Localized labels, correct banner, no raw emoji identifiers |
| Have two players try the same encounter | A single winner. A second press cannot award the same cat again. |
| Buy an item and press the previous confirmation again | One debit and one new item. The old step is stale. |
| Bid on a test auction and let another player outbid you | The previous bid returns to the first player. The seller cannot cancel a lot with bids. |
| Start an Alley expedition and claim it after ten minutes | Rewards and a photo appear once. The cat becomes available again. |
| Restart with the same database | The existing profile, inventory, and cats remain. |
| Use an ordinary member account | Owner grants and server-admin tools remain restricted. |

Before release, verify both documentation languages, back up the database, and keep the previous revision available. Follow the [update procedure](hosting.md#update-an-existing-game).
