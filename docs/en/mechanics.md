# Traits, rarity, and events

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/mechanics.md)

## What stays with a cat

A cat ID identifies the individual. A seed determines its coat, pattern, eye color, ears, tail, rarity, personality, and name. Two cats with the same name can be different individuals. Use the ID when reviewing an offer. Changing an accessory does not reroll traits.

The encyclopedia tracks 10 coats, 5 patterns, 6 rarities, and 9 combinations of ears and tails. A complete category earns its own reward. [Trait generation](../../internal/art/cat.go) uses the following base distribution before weather or event changes.

| Rarity | Common | Uncommon | Rare | Epic | Legendary | Mythic |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Base chance | 55% | 25% | 14% | 5% | 0.9% | 0.1% |

## Reading a clue

The clue gives away the personality. Try the encounter first if you prefer to discover the answers yourself.

<details>
<summary>Show the correct choices and expedition bonuses</summary>

| Personality | Clue | Choice | Bonus per cat |
| --- | --- | --- | --- |
| Foodie | Sniffs a backpack | Fish | 5 fish |
| Sleepyhead | Looks for a place to sleep | Box | 1 gem on Mansion, Pyramids, or Space |
| Rascal | Follows shoelaces | Yarn | Twice the route number in fish |
| Sweet tooth | Looks at an empty bowl | Fish | 3 fish |

Routes are numbered 1–6 from Alley to Space. For example, a Rascal and a Sleepyhead visiting Mansion earn 2 × 60 + 8 = 128 fish and 1 + 1 = 2 gems before the weekly bonus. See the [route table](playing.md#travel-and-mail).

</details>

## Weather and special encounters

Stray calculates conditions from the server ID and current UTC hour. Two servers may have different events at the same time. An encounter keeps the event it spawned with.

- Fish rain adds 20 fish to a successful catch. A box event gives a 50% chance of one gem.
- The rare cat festival or a meteor shower takes the higher rarity of two rolls. If both happen together, the game still makes two rolls.
- Rain selects one coat. Snow has a 50% chance to select a snowy coat. Special encounters can override these choices.
- A one-in-eight special roll selects Spark during storms, Ghost in fog, or Galaxy during an eclipse. Galaxy is at least Epic. In other weather the special follows the season.
- From 03:00 to 03:59 UTC, a separate one-in-twelve roll can override the result with Night Owl, at least Legendary.

## Inheritance

The kitten inherits coat and eyes from different parents, one parent’s ears and the other’s tail, and one of the two patterns. A one-in-twenty mutation sets a special coat and raises rarity to at least Epic. A kitten’s rarity is not guaranteed by its parents’ rarity. See [inheritance](../../internal/art/scene.go) and [lineage checks](../../cogs/market/social.go).

[Server conditions](../../cogs/world/world.go) · [Expedition calculations](../../cogs/world/explore.go)
