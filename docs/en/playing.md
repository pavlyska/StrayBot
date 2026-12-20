# Playing Stray

[Stray](../../README.md) · [Contents](README.md) · [Русский](../ru/playing.md)

Start with `/menu`. Choose a section in the first dropdown and an action in the second. Slash commands work without arguments. When a form asks for a price, enter a whole number of fish. Review the summary before confirming.

Menus are private to the player. Encounters from `/scout` and `/guest` are visible to the channel. A menu draft expires after 15 minutes without a new step. If an old button stops working, reopen the command and check your balance or inventory before repeating a transaction.

## Collection and home

### Catch your first cat

Use `/scout` to start a three-minute encounter. Read the hint and pick fish, a box, or yarn. Each player gets one attempt. A wrong guess leaves the encounter open for others. The first correct guess takes the cat home and earns 25 fish before event and shelter bonuses. The five-minute scouting cooldown is shared by the server.

Open `/cats` to browse three cats at a time. Select a cat to see its portrait, traits, trip count, and wardrobe. Use `/inspect` to check a cat’s ownership history and ancestry. The `/top` leaderboard ranks the ten most-petted cats across the instance.

### Dress a cat or decorate your room

The scarf is available immediately. A first walk unlocks the crown. Three pets unlock the sprout. For paid accessories, open `/shop`, choose `/buy`, then use `/equip` to select a cat and an available copy.

| Item | Price | Use |
| --- | ---: | --- |
| Top hat | 90 fish | Accessory |
| Shades | 120 fish | Accessory |
| Bow | 75 fish | Accessory |
| Wings | 5 gems | Accessory |
| Ocean | 80 fish | Wallpaper |
| Night | 120 fish | Wallpaper |
| Sofa | 150 fish | Furniture |
| Aquarium | 200 fish | Furniture |
| Plant | 60 fish | Decoration |
| Tree | 4 gems | Decoration |

Check quantities in `/inventory`. Use `/decorate` to place an item and select it again to remove it. Only one wallpaper can be active. Your room displays up to three cats, ordered by newest cat ID. Open `/home` to view it or visit another player. Use `/like` once per other player’s home.

## Fish, gems, and titles

Open `/profile` for your balance, streak, title, cat count, and home likes. Currency belongs to your player account across servers connected to the same instance. Fish and gems have no real-world value.

| Command | How to earn | Reward |
| --- | --- | --- |
| `/daily` | Claim once per database calendar day | 110 fish on day one, 10 more per consecutive day up to 170, plus 1 gem. Every seventh day adds 3 extra gems. |
| `/quests` | Adopt a cat, send a postcard, or finish an expedition | 30 fish per completed daily task |
| `/achievements` | Meet a milestone such as owning ten cats or saving 500 fish | 50 fish, 1 gem, and a title per new achievement |
| `/dex` | Complete a collection of coats, patterns, rarities, or breeds | 50 fish, 1 gem, and a title per completed set |

Open the relevant screen to collect rewards. A missed daily claim resets the streak. The encyclopedia remembers cats you previously owned. Breed sets use combinations of ear and tail shapes.

## Trading and breeding

### Sell a cat or an item

1. Open `/sell` and select a cat or one copy of an item. Remove a decoration or accessory first if you need to free up the last copy.
2. Choose a fixed price for seven days or an auction for one hour. All market prices are in fish, including items originally bought with gems.
3. Check `/market` for live listings, ten per page. Use `/star` to toggle a favorite, `/favorites` for saved listings, and `/history` for recent sales.

Use `/purchase` for a fixed-price listing or `/bid` for an auction. The first bid must meet the asking price. Later bids must beat the current bid. Stray reserves the full bid immediately and refunds the previous bidder when outbid.

For example, if you have 300 fish and bid 120, you have 180 left to spend. If someone bids 130, you get the 120 back. The seller can use `/cancel` only before a bid arrives. The bot checks expired listings at startup and every minute. Unsold items return to inventory.

### Swap cats or breed a kitten

Use `/trade` to select the other player, your cat, and their cat. The recipient checks `/offers` and uses `/accept` to complete the swap. Either party can use `/decline` to end the offer. Offers expire after 24 hours. No direct message is sent. Ownership changes invalidate related offers, and accessories stay with the previous owner.

Use `/breed` with two of your own cats or request another owner’s participation. The requester pays 80 fish and keeps the kitten. A kitten earns its owner the usual 25 fish for a new cat. The game checks for shared ancestry, and both parents and the kitten must rest for 24 hours before breeding again.

A cat on a walk, listed for sale, or awaiting expedition rewards is unavailable for another activity that requires it to be free.

## Travel and mail

### A walk between servers

Send a cat on a one-hour walk from its passport in `/cats`. You receive 10 fish and a photo. During that hour a different player on another server can use `/guest` to meet a visiting cat. Each player can pet that cat once per walk. A server counts in the passport after the first pet there.

### A team expedition

Use `/expedition` to choose a route and one to three distinct cats. Collect completed journeys with `/return`. Cats stay busy until you claim the rewards.

| Route | Duration | Base fish per cat | Base gems per team |
| --- | ---: | ---: | ---: |
| Alley | 10 min | 15 | 0 |
| Park | 30 min | 30 | 0 |
| Market | 1 hour | 45 | 1 |
| Mansion | 3 hours | 60 | 1 |
| Pyramids | 8 hours | 75 | 1 |
| Space | 24 hours | 90 | 2 |

Two cats visiting the Market bring back at least 90 fish and one gem. Personality and the weekly winner can add bonuses. Each pair of teammates gains friendship. See `/friends` for a cat’s companions and `/album` for photos. A photo shows at most two cats.

### Postcards and time capsules

Use `/postcard` to send a preset message to a visiting cat’s owner. You can send one per recipient per day. Use `/capsule` to leave a message with 50 fish. After 24 hours, another player can find it through `/mail`. The finder receives the fish and the sender gets a notification in their own mailbox.

## Server events

- **Weather.** Check `/weather` for the hourly conditions and event. Seasons and weather use UTC. Daily claims follow the PostgreSQL session’s calendar. Read `/news` for recent events across the game.
- **Shelter.** View the current level with `/shelter`. Use `/donate` to contribute in-game fish. Every 100 points adds one fish per catch on that server, up to 49 extra fish.
- **Rescue.** During a rescue event, three different players must use `/rescue`. Each receives 75 fish when the group succeeds, and the shelter receives 100 points.
- **Cat of the week.** Use `/vote` for a local cat. Voting again replaces your choice. Check `/king` for current leaders and the previous winner. Claim an expedition with that winner on the winning server for one extra gem.
- **Wanderers.** Check `/legends` for six special cats with temporary keepers. Use `/legend` to host a free wanderer for 24 hours. The same player cannot hold consecutive turns. Wanderers are separate from your regular collection.

For automatic encounters, custom emoji, and the owner panel, see the [operator guide](hosting.md).
