package game

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"

	"fmt"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"os"
	"stray/internal/art"
	"stray/internal/icons"

	"strings"
)

//go:embed schema.sql
var Schema string

type Text map[string]string

func (t Text) F(k string, a ...any) string {
	if len(a) == 0 {
		return t[k]
	}
	return fmt.Sprintf(t[k], a...)
}
func (t Text) At(k string, n int) string { return strings.Split(t[k], "|")[n] }
func Load(path string) (Text, error) {
	var t Text
	b, e := os.ReadFile(path)
	if e == nil {
		e = json.Unmarshal(b, &t)
		for k, v := range t {
			t[k] = icons.Expand(v)
		}
	}
	return t, e
}

type Bot struct {
	DB     *pgxpool.Pool
	R      *redis.Client
	S      *d.Session
	EN, RU Text
}

func (b *Bot) Lang(l string) Text {
	if strings.HasPrefix(strings.ToLower(l), "ru") {
		return b.RU
	}
	return b.EN
}

type Cat struct {
	ID, Seed                 int64
	Hat, Trips, Pets, Places int
	Until                    int64
	Special                  int
}

const SelectCat = "SELECT id,seed,hat,trips,pets,(select count(distinct guild) from visits where cat=cats.id),coalesce(extract(epoch from away_until)::bigint,0),special FROM cats "

func Read(row pgx.Row) (c Cat, e error) {
	e = row.Scan(&c.ID, &c.Seed, &c.Hat, &c.Trips, &c.Pets, &c.Places, &c.Until, &c.Special)
	return
}
func (c Cat) Title(t Text) string {
	return fmt.Sprintf("%s  ·  #%06d", t.At("names", art.Genes(c.Seed).Name), c.ID)
}
func (c Cat) Card(t Text, body string, buttons ...d.MessageComponent) *d.MessageSend {
	if c.Special > 0 {
		body = t.At("special", c.Special) + "\n" + body
	}
	g := art.Genes(c.Seed)
	m := Msg(c.Title(t), t.At("ranks", g.Rank)+"   •   "+t.At("moods", g.Mood)+"\n\n"+body, buttons...)
	m.Embeds[0].Color = []int{0x75ceb2, 0x68bdf5, 0x8990fa, 0xb46aee, 0xff9834, 0xff5480}[g.Rank]
	m.Embeds[0].Image = &d.MessageEmbedImage{URL: "attachment://cat.png"}
	m.Files = []*d.File{{Name: "cat.png", ContentType: "image/png", Reader: bytes.NewReader(art.PNG(c.Seed, c.Hat))}}
	return m
}
func Btn(label, action string, id int64) d.MessageComponent {
	return button(fmt.Sprintf("%s:%d", action, id), label, d.SecondaryButton)
}
func Msg(title, body string, buttons ...d.MessageComponent) *d.MessageSend {
	m := &d.MessageSend{Embeds: []*d.MessageEmbed{{Title: title, Description: body, Color: 0x84dbc4, Footer: &d.MessageEmbedFooter{Text: "STRAY   /   🐾"}}}, AllowedMentions: &d.MessageAllowedMentions{}}
	if len(buttons) > 0 {
		m.Components = []d.MessageComponent{d.ActionsRow{Components: buttons}}
	}
	return m
}

type Request struct {
	context.Context
	*Bot
	T                            Text
	User, Guild, Channel, Action string
	ID                           int64
	Event                        *d.InteractionCreate
	Args                         map[string]string
}

func (q Request) Note(k string, a ...any) *d.MessageSend { return Msg("🐾  Stray", q.T.F(k, a...)) }

type Handler func(Request) (*d.MessageSend, error)

func (b *Bot) Claim(ctx context.Context, id int64, guild, user string, choice int) (string, error) {
	tx, e := b.DB.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer tx.Rollback(context.Background())
	var seed int64
	var event int
	e = tx.QueryRow(ctx, "SELECT seed,event FROM cats WHERE id=$1 AND guild=$2 AND owner_id IS NULL AND expires>now() FOR UPDATE", id, guild).Scan(&seed, &event)
	if e != nil {
		return "", e
	}
	tag, e := tx.Exec(ctx, "INSERT INTO attempts VALUES($1,$2) ON CONFLICT DO NOTHING", id, user)
	if e != nil {
		return "", e
	}
	if tag.RowsAffected() == 0 {
		return "used", nil
	}
	result := "miss"
	if choice == art.Genes(seed).Mood%3 {
		_, e = tx.Exec(ctx, "UPDATE cats SET owner_id=$1 WHERE id=$2", user, id)
		if e != nil {
			return "", e
		}
		_, e = tx.Exec(ctx, `UPDATE players SET fish=fish+coalesce((SELECT least(49,points/100) FROM shelters WHERE guild=$2),0)+CASE WHEN $3::int=1 THEN 20 ELSE 0 END,
		gems=gems+CASE WHEN $3=2 AND random()<0.5 THEN 1 ELSE 0 END WHERE uid=$1`, user, guild, event)
		if e != nil {
			return "", e
		}
		if rank := art.Genes(seed).Rank; rank >= 3 {
			if _, e = tx.Exec(ctx, "INSERT INTO feed(kind,ref,amount) VALUES(5,$1,$2)", id, rank); e != nil {
				return "", e
			}
		}
		result = "won"
	}
	return result, tx.Commit(ctx)
}
