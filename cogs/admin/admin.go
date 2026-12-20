package admin

import (
	"stray/internal/art"
	"stray/internal/game"
	"strings"
)

// All targets are derived from the verified interaction author, never from a menu value.
func Handle(a *game.Action) game.Result {
	a.Require(a.User == game.OwnerID, "ownerOnly")
	kind := a.Args["grant"]
	n := a.N("quantity")
	if kind == "2" {
		id, rank := a.N("cat"), a.N("rank")
		a.Require(rank >= 1 && rank <= 6 && id > 0, "invalid")
		seed, _ := a.LockCat(id, a.User)
		genes := art.Genes(seed)
		genes.Rank = int(rank) - 1
		a.Exec("UPDATE cats SET seed=$1 WHERE id=$2 AND owner_id=$3", art.Encode(genes), id, a.User)
		c, e := game.Read(a.Tx.QueryRow(a, game.SelectCat+"WHERE id=$1 AND owner_id=$2", id, a.User))
		a.Require(e == nil, "unavailable")
		return c.Card(a.T, a.T["rankDone"])
	}
	a.Require(n > 0 && n <= game.GrantLimit(kind), "invalid")
	var total int64
	var name string
	switch kind {
	case "1":
		item := a.N("item")
		a.Require(item >= 1 && item <= 10, "invalid")
		name = strings.Split(a.T.At("pick.item", int(item)-1), " · ")[0]
		a.One(`INSERT INTO inventory(uid,item,qty) VALUES($1,$2,$3)
 ON CONFLICT(uid,item) DO UPDATE SET qty=inventory.qty+excluded.qty
 WHERE inventory.qty<=2147483647-excluded.qty RETURNING qty`, a.User, item, n)(&total)
	case "3":
		name = a.T.At("pick.grant", 2)
		a.One("UPDATE players SET fish=fish+$2 WHERE uid=$1 AND fish<=9223372036854775807-$2::bigint RETURNING fish", a.User, n)(&total)
	case "4":
		name = a.T.At("pick.grant", 3)
		a.One("UPDATE players SET gems=gems+$2 WHERE uid=$1 AND gems<=9223372036854775807-$2::bigint RETURNING gems", a.User, n)(&total)
	default:
		return a.Note("invalid")
	}
	return a.Note("grantDone", name, n, total)
}
