package economy

import (
	"bytes"
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"stray/internal/art"
	"stray/internal/game"
	"strings"
)

func Scene(m game.Result, b []byte) game.Result {
	m.Files = []*d.File{{Name: "room.png", ContentType: "image/png", Reader: bytes.NewReader(b)}}
	m.Embeds[0].Image = &d.MessageEmbedImage{URL: "attachment://room.png"}
	return m
}
func Handle(a *game.Action) game.Result {
	u, t := a.User, a.T
	v := a.Args["user"]
	if v == "" {
		v = u
	}
	item := a.N("item")
	id := a.N("cat")
	var lines []string
	switch a.Action {
	case "profile":
		var fish, gems, streak, title, cats, likes int64
		a.One(`SELECT fish,gems,streak,title,
		 (SELECT count(*) FROM cats WHERE owner_id=$1),
		 (SELECT count(*) FROM likes WHERE uid=$1)
		 FROM players WHERE uid=$1`, v)(&fish, &gems, &streak, &title, &cats, &likes)
		return a.Note("wallet", v, t.At("awards", int(title)), fish, gems, streak, cats, likes)
	case "daily":
		var streak int64
		a.One(`UPDATE players SET streak=CASE WHEN daily_at::date=current_date-1 THEN streak+1 ELSE 1 END,daily_at=now()
 WHERE uid=$1 AND (daily_at IS NULL OR daily_at::date<current_date) RETURNING streak`, u)(&streak)
		fish, gems := 100+10*min(streak, 7), int64(1)
		if streak%7 == 0 {
			gems += 3
		}
		a.Pay(u, -fish, -gems)
		return a.Note("dailyPay", streak, fish, gems)
	case "shop":
		items := strings.Split(t["pick.item"], "|")
		var fish, gems int64
		a.One("SELECT fish,gems FROM players WHERE uid=$1", u)(&fish, &gems)
		return game.Msg(t["ui.shop"], fmt.Sprintf("**%d** 🐟     **%d** 💎\n\n### %s\n%s\n### %s\n%s", fish, gems, t["ui.equip"], strings.Join(items[:4], "\n"), t["ui.decorate"], strings.Join(items[4:], "\n")))
	case "buy":
		a.Require(item >= 1 && item <= 10, "invalid")
		a.Pay(u, []int64{0, 90, 120, 75, 0, 80, 120, 150, 200, 60, 0}[item], []int64{0, 0, 0, 0, 5, 0, 0, 0, 0, 0, 4}[item])
		a.Give(u, item)
	case "inventory":
		for _, r := range a.Rows("SELECT item,qty FROM inventory WHERE uid=$1 AND qty>0 ORDER BY item", u) {
			lines = append(lines, fmt.Sprintf("**×%d**   %s", r[1], t.At("pick.item", int(r[0].(int32))-1)))
		}
		return a.List("cmd.inventory", lines)
	case "equip":
		a.Require(item >= 1 && item <= 4, "invalid")
		a.LockCat(id, u)
		qty := a.Int("SELECT qty FROM inventory WHERE uid=$1 AND item=$2 FOR UPDATE", u, item)
		a.Require(qty > a.Int("SELECT count(*) FROM cats WHERE owner_id=$1 AND hat=$2", u, item+3), "noitem")
		a.Exec("UPDATE cats SET hat=$2 WHERE id=$1", id, item+3)
	case "decorate":
		a.Require(item >= 5 && item <= 10, "invalid")
		a.Require(a.Int("SELECT qty FROM inventory WHERE uid=$1 AND item=$2 FOR UPDATE", u, item) > 0, "noitem")
		bit := 1 << (item - 1)
		a.Exec("UPDATE players SET room=CASE WHEN room & $2 <>0 THEN room # $2 ELSE (room & $3) | $2 END WHERE uid=$1", u, bit, map[bool]int{true: ^48, false: -1}[item <= 6])
	case "home":
		var room, likes int64
		a.One("SELECT room,(SELECT count(*) FROM likes WHERE uid=$1) FROM players WHERE uid=$1", v)(&room, &likes)
		var cats []art.Sprite
		for _, r := range a.Rows("SELECT seed,hat FROM cats WHERE owner_id=$1 ORDER BY id DESC LIMIT 3", v) {
			cats = append(cats, art.Sprite{Seed: r[0].(int64), Hat: int(r[1].(int32))})
		}
		return Scene(a.Note("house", v, likes), art.Scene(int(room), 0, cats))
	case "like":
		a.Require(v != u && a.Exec("INSERT INTO likes SELECT uid,$2 FROM players WHERE uid=$1 ON CONFLICT DO NOTHING", v, u) == 1, "repeat")
	case "dex", "achievements", "quests":
		return progress(a)
	}
	return a.Note("done")
}
func progress(a *game.Action) game.Result {
	u, t := a.User, a.T
	var lines []string
	earned := map[int]bool{}
	if a.Action != "quests" {
		for _, row := range a.Rows("SELECT badge FROM awards WHERE uid=$1", u) {
			earned[int(row[0].(int32))] = true
		}
	}
	award := func(i int, ok bool, label string) {
		icon := "▫️"
		if ok && !earned[i] && a.Exec("INSERT INTO awards VALUES($1,$2) ON CONFLICT DO NOTHING", u, i) > 0 {
			a.Exec("UPDATE players SET fish=fish+50,gems=gems+1,title=$2 WHERE uid=$1", u, i)
			icon = "🎁 +50 🐟 +1 💎"
		} else if ok || earned[i] {
			icon = "✅"
		}
		lines = append(lines, icon+" "+label+" · "+t.At("awards", i))
	}
	switch a.Action {
	case "dex":
		sets := []map[int]bool{{}, {}, {}, {}}
		for _, r := range a.Rows("SELECT DISTINCT seed FROM cats JOIN ownership o ON o.cat=cats.id WHERE o.uid=$1", u) {
			g := art.Genes(r[0].(int64))
			for i, n := range []int{g.Coat, g.Pattern, g.Rank, g.Ear*3 + g.Tail} {
				sets[i][n] = true
			}
		}
		for i, n := range []int{10, 5, 6, 9} {
			award(i+9, len(sets[i]) == n, fmt.Sprintf("%s %d/%d", t.At("sets", i), len(sets[i]), n))
		}
	case "achievements":
		var total, trips, pets, kids int64
		a.One("SELECT count(*),coalesce(sum(trips),0),coalesce(sum(pets),0),count(mother) FROM cats WHERE owner_id=$1", u)(&total, &trips, &pets, &kids)
		var decorated, rich, traveled bool
		a.One("SELECT room>0,fish>=500,EXISTS(SELECT 1 FROM trips_out WHERE uid=$1 AND claimed) FROM players WHERE uid=$1", u)(&decorated, &rich, &traveled)
		for i, ok := range []bool{total > 0, total >= 10, trips >= 10, pets >= 10, kids > 0, decorated, rich, traveled} {
			award(i+1, ok, t.At("goals", i))
		}
	case "quests":
		var done [3]bool
		a.One(`SELECT EXISTS(SELECT 1 FROM ownership WHERE uid=$1 AND rev=0 AND acquired>=current_date),
		 EXISTS(SELECT 1 FROM mail WHERE sender=$1 AND amount=0 AND deliver>=current_date),
		 EXISTS(SELECT 1 FROM trips_out WHERE uid=$1 AND claimed AND ends>=current_date)`, u)(&done[0], &done[1], &done[2])
		for i, complete := range done {
			icon := "▫️"
			if complete {
				icon = "✅"
				if a.Exec("INSERT INTO errands VALUES($1,current_date,$2) ON CONFLICT DO NOTHING", u, i) > 0 {
					a.Pay(u, -30, 0)
					icon = "🎁 +30 🐟"
				}
			}
			lines = append(lines, icon+" "+t.At("questNames", i))
		}
	}
	return a.List("cmd."+a.Action, lines)
}
