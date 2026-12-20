package world

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"stray/internal/art"
	"stray/internal/game"
	"strings"
	"time"
)

type Climate struct {
	Weather, Season, Event int
	Slot                   int64
}

func Now(guild string, at time.Time) Climate {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s/%d", guild, at.Unix()/3600)
	v := h.Sum64()
	return Climate{int(v % 7), int(at.UTC().Month()) % 12 / 3, int(v / 7 % 5), at.Unix() / 3600}
}
func (c Climate) Label(t game.Text) string {
	return t.At("season", c.Season) + " · " + t.At("weatherNames", c.Weather) + "\n" + t.At("eventNames", c.Event)
}
func (c Climate) Wild(at time.Time) (int64, int) {
	seed := rand.Int64()
	g := art.Genes(seed)
	special := 0
	if c.Event == 4 || c.Weather == 5 {
		g.Rank = max(g.Rank, art.Genes(rand.Int64()).Rank)
	}
	if c.Weather == 2 && rand.IntN(2) == 0 {
		g.Coat = 9
	}
	if c.Weather == 1 {
		g.Coat = 7
	}
	if rand.IntN(8) == 0 {
		switch c.Weather {
		case 3:
			special = 1
			g.Coat = 4
		case 4:
			special = 2
			g.Coat = 1
		case 6:
			special = 3
			g.Coat = 8
			g.Rank = max(3, g.Rank)
		default:
			special = []int{5, 6, 7, 4}[c.Season]
			g.Coat = []int{9, 6, 0, 3}[c.Season]
		}
	}
	if at.UTC().Hour() == 3 && rand.IntN(12) == 0 {
		special = 8
		g.Coat = 3
		g.Rank = max(4, g.Rank)
	}
	if art.Genes(seed) != g {
		seed = art.Encode(g)
	}
	return seed, special
}

const winner = "SELECT coalesce((SELECT cat FROM votes WHERE guild=$1 AND week=date_trunc('week',now())::date-7 GROUP BY cat ORDER BY count(*) DESC,cat LIMIT 1),0)"

func Handle(a *game.Action) game.Result {
	u, t, g := a.User, a.T, a.Guild
	c := Now(g, time.Now())
	var lines []string
	switch a.Action {
	case "weather":
		return game.Msg(t["cmd.weather"], c.Label(t))
	case "donate", "shelter":
		n := a.N("price")
		if a.Action == "donate" {
			a.Require(n > 0 && n <= 100000, "invalid")
			a.Pay(u, n, 0)
		}
		p := a.Int("INSERT INTO shelters VALUES($1,$2) ON CONFLICT(guild) DO UPDATE SET points=shelters.points+excluded.points RETURNING points", g, n)
		level := min(int64(50), p/100+1)
		stage := 0
		for _, i := range []int64{5, 10, 20, 50} {
			if level >= i {
				stage++
			}
		}
		return a.Note("haven", t.At("stages", stage), level, p, level-1)
	case "vote":
		a.Require(a.Exec(`INSERT INTO votes SELECT $1,date_trunc('week',now())::date,$2,id FROM cats WHERE id=$3 AND guild=$1 AND owner_id IS NOT NULL ON CONFLICT(guild,week,uid) DO UPDATE SET cat=excluded.cat`, g, u, a.N("cat")) == 1, "unavailable")
		return a.Note("done")
	case "king":
		if id := a.Int(winner, g); id > 0 {
			lines = append(lines, t.F("crown", id))
		}
		for _, r := range a.Rows("SELECT cat,count(*) FROM votes WHERE guild=$1 AND week=date_trunc('week',now())::date GROUP BY cat ORDER BY count(*) DESC,cat LIMIT 10", g) {
			lines = append(lines, fmt.Sprintf("🐈 #%d · 🗳 %d", r[0], r[1]))
		}
	case "rescue":
		a.Require(c.Event == 3, "repeat")
		a.Exec("INSERT INTO shelters(guild) VALUES($1) ON CONFLICT DO NOTHING", g)
		a.Int("SELECT points FROM shelters WHERE guild=$1 FOR UPDATE", g)
		n := a.Int("SELECT count(*) FROM rescues WHERE guild=$1 AND slot=$2", g, c.Slot)
		a.Require(n < 3 && a.Exec("INSERT INTO rescues VALUES($1,$2,$3) ON CONFLICT DO NOTHING", g, c.Slot, u) == 1, "repeat")
		if n == 2 {
			a.Exec("UPDATE players SET fish=fish+75 WHERE uid IN (SELECT uid FROM rescues WHERE guild=$1 AND slot=$2)", g, c.Slot)
			a.Exec("UPDATE shelters SET points=points+100 WHERE guild=$1", g)
			a.Feed(4, 100, 3)
		}
		return a.Note("rescuing", n+1)
	case "news":
		for _, r := range a.Rows("SELECT kind,ref,amount,extract(epoch from created)::bigint FROM feed ORDER BY id DESC LIMIT 12") {
			lines = append(lines, fmt.Sprintf(t.At("headlines", int(r[0].(int32))), r[1], r[2])+fmt.Sprintf(" · <t:%d:R>", r[3]))
		}
	case "legends":
		for i := 1; i <= 6; i++ {
			msg := t["free"]
			for _, r := range a.Rows("SELECT holder,extract(epoch from until_at)::bigint FROM legends WHERE num=$1 AND until_at>now()", i) {
				msg = t.F("host", r[0], r[1])
			}
			lines = append(lines, t.At("pick.number", i-1)+" · "+msg)
		}
	case "legend":
		n := a.N("number")
		a.Require(n > 0 && n <= 6, "invalid")
		if a.Exec("INSERT INTO legends VALUES($1,$2,now()+interval '1 day') ON CONFLICT(num) DO UPDATE SET holder=$2,until_at=excluded.until_at WHERE legends.until_at<=now() AND legends.holder<>$2", n, u) > 0 {
			a.Exec("INSERT INTO legend_log(num,uid) VALUES($1,$2)", n, u)
			a.Feed(3, n, 24)
		}
		for _, r := range a.Rows("SELECT uid FROM legend_log WHERE num=$1 ORDER BY id DESC LIMIT 20", n) {
			lines = append(lines, "<@"+r[0].(string)+">")
		}
		cat := game.Cat{ID: -n, Seed: art.Encode(art.DNA{Coat: int(n), Pattern: int(n) % 5, Rank: 5, Eyes: int(n) % 6}), Hat: 2}
		m := cat.Card(t, strings.Join(lines, " ← "))
		m.Embeds[0].Title = t.At("pick.number", int(n)-1)
		return m
	default:
		return explore(a)
	}
	return a.List("cmd."+a.Action, lines)
}
