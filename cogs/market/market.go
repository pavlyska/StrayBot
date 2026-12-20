package market

import (
	"context"
	"fmt"
	"stray/internal/game"
	"time"
)

func Handle(a *game.Action) game.Result {
	u, t := a.User, a.T
	id, item, price, lot := a.N("cat"), a.N("item"), a.N("price"), a.N("lot")
	switch a.Action {
	case "sell":
		a.Require((id > 0) != (item > 0) && price > 0 && price <= 1e12, "invalid")
		if id > 0 {
			a.LockCat(id, u)
		} else {
			a.Require(item <= 10, "invalid")
			a.Take(u, item)
			qty := a.Int("SELECT qty FROM inventory WHERE uid=$1 AND item=$2", u, item)
			if item <= 4 {
				a.Require(qty >= a.Int("SELECT count(*) FROM cats WHERE owner_id=$1 AND hat=$2", u, item+3), "itemUsed")
			} else {
				a.Require(qty > 0 || a.Int("SELECT room FROM players WHERE uid=$1", u)&(1<<(item-1)) == 0, "itemUsed")
			}
		}
		lot = a.Int(`INSERT INTO lots(seller,cat,item,price,auction,ends) VALUES($1,nullif($2::bigint,0),nullif($3::int,0),$4,$5,now()+CASE WHEN $5 THEN interval '1 hour' ELSE interval '7 days' END) RETURNING id`, u, id, item, price, a.N("auction") == 1)
		return a.Note("listed", lot)
	case "market", "favorites", "history":
		var lines []string
		rows := a.Rows(`SELECT l.id,coalesce(l.cat,0),coalesce(l.item,0),l.price,l.auction,extract(epoch from l.ends)::bigint,l.seller,
 EXISTS(SELECT 1 FROM stars WHERE uid=$1 AND lot=l.id)
 FROM lots l WHERE CASE WHEN $2='history' THEN closed AND bidder IS NOT NULL ELSE NOT closed AND ends>now() END
 AND ($2<>'favorites' OR EXISTS(SELECT 1 FROM stars WHERE uid=$1 AND lot=l.id))
 ORDER BY l.id DESC LIMIT 10 OFFSET $3`, u, a.Action, max(0, a.N("page")-1)*10)
		for _, r := range rows {
			name := fmt.Sprintf("🐈 #%d", r[1])
			if n := r[2].(int32); n > 0 {
				name = t.At("pick.item", int(n)-1)
			}
			icon := "🏷"
			if r[4].(bool) {
				icon = "🔨"
			}
			if r[7].(bool) {
				icon += "⭐"
			}
			lines = append(lines, fmt.Sprintf("**№%d** %s %s → **%d 🐟** · <@%s> · <t:%d:R>", r[0], icon, name, r[3], r[6], r[5]))
		}
		if len(lines) > 0 {
			lines = append(lines, t["marketHint"])
		}
		return a.List("cmd."+a.Action, lines)
	case "star":
		if a.Exec("DELETE FROM stars WHERE uid=$1 AND lot=$2", u, lot) == 0 {
			a.Require(a.Exec("INSERT INTO stars SELECT $1,id FROM lots WHERE id=$2 AND NOT closed", u, lot) == 1, "unavailable")
		}
	case "purchase", "bid", "cancel", "settle":
		var seller, bidder string
		var cat, obj, cost int64
		var auction bool
		a.One("SELECT seller,coalesce(bidder,''),coalesce(cat,0),coalesce(item,0),price,auction FROM lots WHERE id=$1 AND NOT closed AND (ends<=now())=$2 FOR UPDATE", lot, a.Action == "settle")(&seller, &bidder, &cat, &obj, &cost, &auction)
		switch a.Action {
		case "bid":
			a.Require(auction && seller != u && price >= cost && (bidder == "" || price > cost) && price <= 1e12, "bargain")
			if bidder != "" {
				a.Pay(bidder, -cost, 0)
			}
			a.Pay(u, price, 0)
			a.Exec("UPDATE lots SET bidder=$2,price=$3 WHERE id=$1", lot, u, price)
			return a.Note("done")
		case "purchase":
			a.Require(!auction && seller != u, "bargain")
			a.Pay(u, cost, 0)
			bidder = u
		case "cancel":
			a.Require(seller == u && bidder == "", "bargain")
		}
		if bidder != "" {
			a.Pay(seller, -cost, 0)
			if cat > 0 {
				a.Require(a.Int("SELECT count(*) FROM cats WHERE id=$1 AND owner_id=$2", cat, seller) == 1, "unavailable")
				a.Transfer(cat, bidder)
			} else {
				a.Give(bidder, obj)
			}
			a.Feed(1, lot, cost)
		} else if obj > 0 {
			a.Give(seller, obj)
		}
		a.Exec("UPDATE lots SET closed=true,ends=now(),bidder=nullif($2,'') WHERE id=$1", lot, bidder)
	default:
		return social(a)
	}
	return a.Note("done")
}

// Expired lots are settled even if their seller stays offline.
func Settle(ctx context.Context, b *game.Bot) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		rows, e := b.DB.Query(ctx, "SELECT id,seller FROM lots WHERE NOT closed AND ends<=now() ORDER BY ends LIMIT 100")
		if e == nil {
			type due struct {
				id int64
				u  string
			}
			var batch []due
			for rows.Next() {
				var l due
				if err := rows.Scan(&l.id, &l.u); err != nil {
					break
				}
				batch = append(batch, l)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				game.Report("settlement rows", err)
			}
			for _, l := range batch {
				if ctx.Err() != nil {
					return
				}
				game.Guard("settle lot "+fmt.Sprint(l.id), func() {
					job, cancel := context.WithTimeout(ctx, 20*time.Second)
					defer cancel()
					_, err := game.Run(game.Request{Context: job, Bot: b, T: b.EN, Action: "settle", User: l.u}, map[string]string{"lot": fmt.Sprint(l.id)}, Handle)
					if err != nil {
						game.Report("settle lot "+fmt.Sprint(l.id), err)
					}
				})
			}
		} else if ctx.Err() == nil {
			game.Report("list due lots", e)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
