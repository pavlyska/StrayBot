package hunt

import (
	"context"
	d "github.com/bwmarrin/discordgo"
	"log"
	"stray/cogs/world"
	"stray/internal/art"
	"stray/internal/game"
	"strconv"
	"strings"
	"time"
)

func Spawn(ctx context.Context, b *game.Bot, guild string, t game.Text) (*d.MessageSend, error) {
	at := time.Now()
	climate := world.Now(guild, at)
	c := game.Cat{}
	c.Seed, c.Special = climate.Wild(at)
	var end int64
	e := b.DB.QueryRow(ctx, "INSERT INTO cats(seed,guild,special,event) VALUES($1,$2,$3,$4) RETURNING id,extract(epoch from expires)::bigint", c.Seed, guild, c.Special, climate.Event).Scan(&c.ID, &end)
	if e != nil {
		return nil, e
	}
	hint := t.At("hints", art.Genes(c.Seed).Mood)
	return c.Card(t, climate.Label(t)+"\n\n"+t.F("wild", hint, end), game.Btn(t["food"], "try0", c.ID), game.Btn(t["box"], "try1", c.ID), game.Btn(t["play"], "try2", c.ID)), nil
}
func Handle(q game.Request) (*d.MessageSend, error) {
	switch q.Action {
	case "setup", "stop":
		if q.Event.Member.Permissions&(d.PermissionManageServer|d.PermissionAdministrator) == 0 {
			return q.Note("denied"), nil
		}
		if q.Action == "stop" {
			_, e := q.DB.Exec(q, "DELETE FROM colonies WHERE guild=$1", q.Guild)
			return q.Note("stopped"), e
		}
		l := "en"
		if q.Event.GuildLocale != nil {
			l = string(*q.Event.GuildLocale)
		}
		if selected := q.Args["language"]; selected == "en" || selected == "ru" {
			l = selected
		}
		_, e := q.DB.Exec(q, "INSERT INTO colonies(guild,channel,locale) VALUES($1,$2,$3) ON CONFLICT(guild) DO UPDATE SET channel=$2,locale=$3,next_spawn=now()", q.Guild, q.Channel, l)
		return q.Note("ready"), e
	case "scout":
		key := "stray:scout:" + q.Guild
		ok, e := q.R.SetNX(q, key, q.User, 5*time.Minute).Result()
		if e != nil {
			return nil, e
		}
		if !ok {
			ttl, e := q.R.TTL(q, key).Result()
			return q.Note("cool", time.Now().Add(ttl).Unix()), e
		}
		m, e := Spawn(q, q.Bot, q.Guild, q.T)
		if e != nil {
			q.R.Del(q, key)
		}
		return m, e
	default:
		n, _ := strconv.Atoi(strings.TrimPrefix(q.Action, "try"))
		result, e := q.Claim(q, q.ID, q.Guild, q.User, n)
		if e != nil {
			return nil, e
		}
		if result == "won" {
			lang := "en"
			if q.Event.GuildLocale != nil {
				lang = string(*q.Event.GuildLocale)
			}
			_ = q.DB.QueryRow(q, "SELECT locale FROM colonies WHERE guild=$1", q.Guild).Scan(&lang)
			closed := game.Closed(q.Lang(lang), q.User)
			if _, err := q.S.ChannelMessageEditComplex(&d.MessageEdit{ID: q.Event.Message.ID, Channel: q.Channel, Components: &closed, Flags: d.MessageFlagsIsComponentsV2, Embeds: &[]*d.MessageEmbed{}, Attachments: &[]*d.MessageAttachment{}, AllowedMentions: &d.MessageAllowedMentions{}}); err != nil {
				log.Print("could not close encounter")
			}
			return game.Msg("🎉  "+q.T["won"], q.T["new"], game.Btn(q.T["passport"], "cat", q.ID)), nil
		}
		return q.Note(result), nil
	}
}
func Run(ctx context.Context, b *game.Bot) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, err := b.DB.Exec(ctx, "DELETE FROM cats WHERE owner_id IS NULL AND expires<now()")
			if err != nil {
				game.Report("expire encounters", err)
				continue
			}
			rows, err := b.DB.Query(ctx, "UPDATE colonies SET next_spawn=now()+interval '1 minute'*(30+floor(random()*31)) WHERE next_spawn<=now() RETURNING guild,channel,locale")
			if err != nil {
				game.Report("schedule encounters", err)
				continue
			}
			var batch [][3]string
			for rows.Next() {
				var a [3]string
				if e := rows.Scan(&a[0], &a[1], &a[2]); e == nil {
					batch = append(batch, a)
				}
			}
			if rows.Err() != nil {
				game.Report("encounter rows", rows.Err())
			}
			rows.Close()
			for _, a := range batch {
				if ctx.Err() != nil {
					return
				}
				game.Guard("spawn "+a[0], func() {
					job, cancel := context.WithTimeout(ctx, 20*time.Second)
					defer cancel()
					m, e := Spawn(job, b, a[0], b.Lang(a[2]))
					if e == nil {
						_, e = b.S.ChannelMessageSendComplex(a[1], game.Panel(b.Lang(a[2]), "scout", m), d.WithContext(job))
					}
					if e != nil {
						game.Report("spawn "+a[0], e)
					}
				})
			}
		}
	}
}
