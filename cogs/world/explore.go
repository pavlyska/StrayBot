package world

import (
	"fmt"
	"slices"
	"stray/cogs/economy"
	"stray/internal/art"
	"stray/internal/game"
)

func explore(a *game.Action) game.Result {
	u, t := a.User, a.T
	var lines []string
	switch a.Action {
	case "expedition":
		z := a.N("zone")
		a.Require(z >= 1 && z <= 6, "invalid")
		team := []int64{a.N("cat")}
		for _, k := range []string{"second", "third"} {
			if id := a.N(k); id > 0 {
				team = append(team, id)
			}
		}
		slices.Sort(team)
		for i, id := range team {
			a.Require(i == 0 || team[i-1] != id, "invalid")
			a.LockCat(id, u)
		}
		var trip, end int64
		a.One("INSERT INTO trips_out(uid,team,zone,ends) VALUES($1,$2,$3,now()+interval '1 minute'*$4) RETURNING id,extract(epoch from ends)::bigint", u, team, z, []int{0, 10, 30, 60, 180, 480, 1440}[z])(&trip, &end)
		return a.Note("depart", trip, end)
	case "return":
		king := a.Int(winner, a.Guild)
		for _, r := range a.Rows("SELECT id,team,zone,ends<=now(),extract(epoch from ends)::bigint FROM trips_out WHERE uid=$1 AND NOT claimed ORDER BY ends LIMIT 10 FOR UPDATE", u) {
			id := r[0].(int64)
			if !r[3].(bool) {
				lines = append(lines, t.F("depart", id, r[4]))
				continue
			}
			team := r[1].([]any)
			z := int64(r[2].(int32))
			fish, gems := z*15*int64(len(team)), z/3
			var sprites []art.Sprite
			for i, n := range team {
				var s art.Sprite
				a.One("SELECT seed,hat FROM cats WHERE id=$1", n)(&s.Seed, &s.Hat)
				sprites = append(sprites, s)
				if n == king {
					gems++
				}
				switch art.Genes(s.Seed).Mood {
				case 0:
					fish += 5
				case 1:
					if z >= 4 {
						gems++
					}
				case 2:
					fish += z * 2
				case 3:
					fish += 3
				}
				for _, b := range team[i+1:] {
					a.Exec("INSERT INTO friendships(a,b) VALUES($1,$2) ON CONFLICT(a,b) DO UPDATE SET score=friendships.score+1", n, b)
				}
			}
			var buddy any
			if len(team) > 1 {
				buddy = sprites[1].Seed
			}
			a.Exec("INSERT INTO photos(uid,seed,hat,scene,buddy) VALUES($1,$2,$3,$4,$5)", u, sprites[0].Seed, sprites[0].Hat, z, buddy)
			a.Pay(u, -fish, -gems)
			a.Exec("UPDATE trips_out SET claimed=true WHERE id=$1", id)
			lines = append(lines, fmt.Sprintf("№%d · +%d 🐟 +%d 💎 · /album", id, fish, gems))
		}
	case "friends":
		for _, r := range a.Rows("SELECT CASE WHEN a=$1 THEN b ELSE a END,score FROM friendships WHERE a=$1 OR b=$1 ORDER BY score DESC LIMIT 15", a.N("cat")) {
			lines = append(lines, fmt.Sprintf("#%d · ❤️ %d", r[0], r[1]))
		}
	case "album":
		page := max(int64(1), a.N("page"))
		count := a.Int("SELECT count(*) FROM photos WHERE uid=$1", u)
		a.Require(count >= page, "blank")
		var s art.Sprite
		var b *int64
		var scene int
		a.One("SELECT seed,hat,scene,buddy FROM photos WHERE uid=$1 ORDER BY id DESC LIMIT 1 OFFSET $2", u, page-1)(&s.Seed, &s.Hat, &scene, &b)
		cats := []art.Sprite{s}
		if b != nil {
			cats = append(cats, art.Sprite{Seed: *b})
		}
		name := t["walkPhoto"]
		if scene > 0 {
			name = t.At("pick.zone", scene-1)
		}
		return economy.Scene(a.Note("photo", page, count, name), art.Scene(0, scene+1, cats))
	case "postcard":
		var owner string
		a.One("SELECT owner_id FROM cats WHERE id=$1 AND away_until>now() AND origin<>$2 AND owner_id<>$3", a.N("cat"), a.Guild, u)(&owner)
		a.Int("SELECT fish FROM players WHERE uid=$1 FOR UPDATE", u)
		a.Require(a.Int("SELECT count(*) FROM mail WHERE sender=$1 AND recipient=$2 AND deliver>=current_date AND amount=0", u, owner) == 0, "repeat")
		a.Exec("INSERT INTO mail(sender,recipient,card) VALUES($1,$2,$3)", u, owner, a.N("card"))
		return a.Note("sent")
	case "capsule":
		a.Pay(u, 50, 0)
		a.Exec("INSERT INTO mail(sender,card,amount,deliver) VALUES($1,$2,50,now()+interval '1 day')", u, a.N("card"))
		return a.Note("buried")
	case "mail":
		for _, r := range a.Rows("SELECT id,sender,amount FROM mail WHERE recipient IS NULL AND sender<>$1 AND deliver<=now() ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED", u) {
			a.Exec("UPDATE mail SET recipient=$2 WHERE id=$1", r[0], u)
			a.Pay(u, -int64(r[2].(int32)), 0)
			a.Exec("INSERT INTO mail(sender,recipient,card,amount) VALUES($1,$2,0,-1)", u, r[1])
		}
		for _, r := range a.Rows("SELECT id,sender,card,amount,opened FROM mail WHERE recipient=$1 AND deliver<=now() ORDER BY opened,id DESC LIMIT 12", u) {
			card := r[2].(int32)
			s := t["found"]
			if card > 0 {
				s = t.At("pick.card", int(card)-1)
			}
			if r[3].(int32) > 0 {
				s += " +50 🐟"
			}
			if !r[4].(bool) {
				s = "💌 " + s
				a.Exec("UPDATE mail SET opened=true WHERE id=$1", r[0])
			}
			lines = append(lines, fmt.Sprintf("<@%s> · %s", r[1], s))
		}
	}
	return a.List("cmd."+a.Action, lines)
}
