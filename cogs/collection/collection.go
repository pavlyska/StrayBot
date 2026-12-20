package collection

import (
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"stray/internal/game"
	"time"
)

func Handle(q game.Request) (*d.MessageSend, error) {
	t := q.T
	if q.Action == "help" {
		return game.Msg("🐾 Stray", t["guide"]+"\n\n🐟 /profile • /daily • /quests • /achievements • /dex\n🛍 /shop • /buy • /inventory • /equip • /home • /decorate • /like\n🔄 /trade • /breed • /offers • /accept • /decline • /inspect\n🏷 /market • /sell • /purchase • /bid • /cancel • /star • /favorites • /history\n🧭 /expedition • /return • /album • /friends • /postcard • /mail • /capsule\n🌍 /weather • /shelter • /donate • /vote • /king • /rescue • /news • /legends • /legend"), nil
	}
	if q.Action == "cats" || q.Action == "page" {
		var total int
		if e := q.DB.QueryRow(q, "SELECT count(*) FROM cats WHERE owner_id=$1", q.User).Scan(&total); e != nil {
			return nil, e
		}
		if total == 0 {
			return q.Note("empty"), nil
		}
		page := min(max(0, int(q.ID)), (total-1)/3)
		rows, e := q.DB.Query(q, game.SelectCat+"WHERE owner_id=$1 ORDER BY id DESC LIMIT 3 OFFSET $2", q.User, page*3)
		if e != nil {
			return nil, e
		}
		defer rows.Close()
		var buttons []d.MessageComponent
		if page > 0 {
			buttons = append(buttons, game.Btn("◀", "page", int64(page-1)))
		}
		for rows.Next() {
			c, e := game.Read(rows)
			if e != nil {
				return nil, e
			}
			buttons = append(buttons, game.Btn(c.Title(t), "cat", c.ID))
		}
		if (page+1)*3 < total {
			buttons = append(buttons, game.Btn("▶", "page", int64(page+1)))
		}
		return game.Msg(t.F("shelf", total), t.F("pages", page+1, (total+2)/3), buttons...), rows.Err()
	}
	if q.Action == "hat" {
		_, e := q.DB.Exec(q, `UPDATE cats SET hat=CASE
		 WHEN hat=0 THEN 1
		 WHEN hat=1 AND trips>=1 THEN 2
		 WHEN hat IN (1,2) AND pets>=3 THEN 3
		 ELSE 0 END WHERE id=$1 AND owner_id=$2`, q.ID, q.User)
		if e != nil {
			return nil, e
		}
	}
	if q.Action == "go" {
		m, e := game.Run(q, nil, func(a *game.Action) game.Result {
			a.LockCat(q.ID, q.User)
			a.Exec("UPDATE cats SET trips=trips+1,origin=$3,away_until=now()+interval '1 hour' WHERE id=$1 AND owner_id=$2", q.ID, q.User, q.Guild)
			a.Exec("INSERT INTO photos(uid,seed,hat,scene) SELECT owner_id,seed,hat,0 FROM cats WHERE id=$1", q.ID)
			a.Pay(q.User, -10, 0)
			return nil
		})
		if m != nil || e != nil {
			return m, e
		}
	}
	c, e := game.Read(q.DB.QueryRow(q, game.SelectCat+"WHERE id=$1 AND owner_id=$2", q.ID, q.User))
	if e != nil {
		return nil, e
	}
	body := t.F("stats", c.Trips, c.Places, c.Pets, t.At("hats", c.Hat))
	buttons := []d.MessageComponent{game.Btn(t["dress"], "hat", c.ID)}
	if c.Until > time.Now().Unix() {
		body += t.F("away", c.Until)
	} else {
		buttons = append(buttons, game.Btn(t["walk"], "go", c.ID))
	}
	return c.Card(t, body, buttons...), nil
}
func Top(q game.Request) (*d.MessageSend, error) {
	rows, e := q.DB.Query(q, game.SelectCat+"WHERE pets>0 ORDER BY pets DESC,id LIMIT 10")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	body := ""
	for i := 1; rows.Next(); i++ {
		c, e := game.Read(rows)
		if e != nil {
			return nil, e
		}
		body += fmt.Sprintf("**%d**   %s   ·   ❤️ %d\n", i, c.Title(q.T), c.Pets)
	}
	if body == "" {
		body = q.T["none"]
	}
	return game.Msg(q.T["leaders"], body), rows.Err()
}
