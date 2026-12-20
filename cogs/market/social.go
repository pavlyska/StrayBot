package market

import (
	"fmt"
	"stray/internal/art"
	"stray/internal/game"
	"strings"
)

func social(a *game.Action) game.Result {
	t, u := a.T, a.User
	x, y, offer := a.N("cat"), a.N("other"), a.N("offer")
	v := a.Args["user"]
	if v == "" {
		v = u
	}
	kind := a.Action
	switch kind {
	case "inspect":
		c, e := game.Read(a.Tx.QueryRow(a, game.SelectCat+"WHERE id=$1 AND owner_id IS NOT NULL", x))
		a.Require(e == nil, "unavailable")
		var family, owners []string
		for _, r := range a.Rows(`WITH RECURSIVE tree(id,n) AS (SELECT $1::bigint,0 UNION ALL SELECT unnest(array[mother,father]),n+1 FROM tree JOIN cats ON cats.id=tree.id WHERE n<3 AND mother IS NOT NULL) SELECT id,n FROM tree ORDER BY n`, x) {
			family = append(family, fmt.Sprintf("%d› #%d", r[1], r[0]))
		}
		for _, r := range a.Rows("SELECT uid FROM ownership WHERE cat=$1 ORDER BY id LIMIT 30", x) {
			owners = append(owners, "<@"+r[0].(string)+">")
		}
		return c.Card(t, t.F("family", a.Int("SELECT extract(epoch from born)::bigint FROM cats WHERE id=$1", x), strings.Join(family, " · "), strings.Join(owners, " → ")))
	case "offers":
		var lines []string
		for _, r := range a.Rows("SELECT id,kind,sender,recipient,a,b FROM offers WHERE (sender=$1 OR recipient=$1) AND ends>now() ORDER BY id DESC LIMIT 15", u) {
			k := 0
			if r[1] == "breed" {
				k = 1
			}
			lines = append(lines, fmt.Sprintf("**№%d** · %s\n<@%s> #%d ⇄ #%d <@%s>", r[0], t.At("offerInfo", k), r[2], r[4], r[5], r[3]))
		}
		return a.List("cmd.offers", lines)
	case "decline":
		a.Require(a.Exec("DELETE FROM offers WHERE id=$1 AND (sender=$2 OR recipient=$2)", offer, u) == 1, "unavailable")
		return a.Note("done")
	}
	var rx, ry int64
	if kind == "accept" {
		v = u
		a.One("SELECT kind,sender,a,b,ra,rb FROM offers WHERE id=$1 AND recipient=$2 AND ends>now() FOR UPDATE", offer, v)(&kind, &u, &x, &y, &rx, &ry)
	}
	a.Require(x != y && (kind == "breed" || u != v), "invalid")
	var s1, s2, r1, r2 int64
	if x < y {
		s1, r1 = a.LockCat(x, u)
		s2, r2 = a.LockCat(y, v)
	} else {
		s2, r2 = a.LockCat(y, v)
		s1, r1 = a.LockCat(x, u)
	}
	if a.Action != "accept" && u != v {
		a.Require(a.Int("SELECT count(*) FROM offers WHERE sender=$1 AND ends>now()", u) < 10, "repeat")
		id := a.Int("INSERT INTO offers(kind,sender,recipient,a,b,ra,rb,guild) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id", kind, u, v, x, y, r1, r2, a.Guild)
		return a.Note("offerMade", id)
	}
	if a.Action == "accept" {
		a.Require(rx == r1 && ry == r2, "rest")
		a.Exec("DELETE FROM offers WHERE id=$1", offer)
	}
	if kind == "trade" {
		a.Transfer(x, v)
		a.Transfer(y, u)
		a.Feed(2, x, y)
		return a.Note("done")
	}
	a.Require(a.Int(`WITH RECURSIVE roots(node,root,n) AS (
 SELECT id,id,0 FROM cats WHERE id IN ($1,$2) UNION ALL
 SELECT unnest(array[mother,father]),root,n+1 FROM roots JOIN cats ON cats.id=node WHERE mother IS NOT NULL AND n<3)
 SELECT count(*) FROM (SELECT node FROM roots GROUP BY node HAVING count(distinct root)>1) relatives`, x, y) == 0, "rest")
	a.Require(a.Exec("UPDATE cats SET breed_after=now()+interval '24 hours' WHERE id IN ($1,$2) AND (breed_after IS NULL OR breed_after<=now())", x, y) == 2, "rest")
	a.Pay(u, 80, 0)
	c := game.Cat{Seed: art.Child(s1, s2)}
	c.ID = a.Int("INSERT INTO cats(seed,guild,owner_id,mother,father,breed_after) VALUES($1,$2,$3,$4,$5,now()+interval '24 hours') RETURNING id", c.Seed, a.Guild, u, x, y)
	a.Feed(0, c.ID, 0)
	return c.Card(t, t.F("kitten", x, y))
}
