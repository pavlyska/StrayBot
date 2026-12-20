package main

import (
	"context"
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"stray/cogs/market"
	"stray/cogs/world"
	"stray/internal/art"
	"stray/internal/game"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func texts(t *testing.T) *game.Bot {
	b := new(game.Bot)
	var err error
	b.EN, err = game.Load("lang/EN-en.json")
	if err != nil {
		t.Fatal(err)
	}
	b.RU, err = game.Load("lang/RU-ru.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestCommands(t *testing.T) {
	b := texts(t)
	seen := map[string]bool{}
	for _, cmd := range extra {
		if seen[cmd.Name] {
			t.Error(cmd.Name)
		}
		seen[cmd.Name] = true
		for _, l := range []game.Text{b.EN, b.RU} {
			s := l["cmd."+cmd.Name]
			if s == "" || utf8.RuneCountInString(s) > 100 {
				t.Error(cmd.Name, s)
			}
		}
		optional := false
		for _, f := range cmd.Fields(b) {
			if f.Description == "" || f.Required && optional {
				t.Error(cmd.Name, f.Name)
			}
			optional = !f.Required
		}
	}
}
func TestInheritance(t *testing.T) {
	for i := range 500 {
		x, y := int64(i), int64(i+40)
		d := art.Genes(x)
		if art.Genes(art.Encode(d)) != d {
			t.Fatal("DNA roundtrip")
		}
		kid := art.Genes(art.Child(x, y))
		if kid.Ear != d.Ear || kid.Eyes != art.Genes(y).Eyes {
			t.Fatal("inheritance")
		}
	}
}
func TestScenes(t *testing.T) {
	seen := map[string]bool{}
	for n := 0; n < 8; n++ {
		img := art.Scene(16|64|128|256, n, []art.Sprite{{Seed: 12, Hat: 4}, {Seed: 48, Hat: 6}, {Seed: 327, Hat: 5}})
		if len(img) < 1000 || seen[string(img)] {
			t.Fatal("missing or duplicate scene", n)
		}
		seen[string(img)] = true
		if os.Getenv("STRAY_PREVIEW") == "1" && (n == 0 || n == 7) {
			if err := os.WriteFile([]string{"home.png", "space.png"}[n/7], img, 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
}
func TestSystems(t *testing.T) {
	url := os.Getenv("STRAY_TEST_DB")
	if url == "" {
		t.Skip("STRAY_TEST_DB required")
	}
	ctx := context.Background()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cfg, e := pgxpool.ParseConfig(url)
	check(e)
	schema := fmt.Sprintf("stray_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	check(e)
	defer db.Close()
	exec := func(sql string, p ...any) { t.Helper(); _, e := db.Exec(ctx, sql, p...); check(e) }
	exec("CREATE SCHEMA " + schema)
	defer exec("DROP SCHEMA " + schema + " CASCADE")
	exec(game.Schema)
	exec(game.Schema)
	b := texts(t)
	b.DB = db
	handlers := map[string]game.Command{}
	for _, c := range extra {
		handlers[c.Name] = c
	}
	handlers["settle"] = game.Command{Run: market.Handle}
	guild := "test"
	call := func(u, k string, args ...string) string {
		t.Helper()
		p := map[string]string{}
		for i := 0; i < len(args); i += 2 {
			p[args[i]] = args[i+1]
		}
		m, e := game.Run(game.Request{Context: ctx, Bot: b, T: b.RU, Action: k, Guild: guild, User: u}, p, handlers[k].Run)
		if e != nil {
			t.Fatalf("%s %v: %v", k, p, e)
		}
		s := m.Embeds[0].Description
		if strings.Contains(s, "%!") || s == "" {
			t.Fatal(k, s)
		}
		return s
	}
	ok := func(u, k string, args ...string) {
		t.Helper()
		s := call(u, k, args...)
		for _, key := range []string{"poor", "unavailable", "repeat", "locked", "invalid", "blank", "bargain", "rest", "itemUsed", "noitem"} {
			if s == b.RU[key] {
				t.Fatalf("%s %v: %s", k, args, s)
			}
		}
	}
	num := func(sql string) int64 { var n int64; check(db.QueryRow(ctx, sql).Scan(&n)); return n }
	exec("INSERT INTO cats(seed,guild,owner_id) VALUES (10,'test','1'),(20,'test','1'),(30,'test','2'),(40,'test','1'),(50,'test','1'),(60,'test','1')")
	exec("UPDATE players SET fish=5000,gems=20")
	owner := game.OwnerID
	if call("1", "admin", "grant", "3", "quantity", "1000") != b.RU["ownerOnly"] {
		t.Fatal("non-owner grant")
	}
	if num("SELECT fish FROM players WHERE uid='1'") != 5000 {
		t.Fatal("unauthorized wallet change")
	}
	ok(owner, "admin", "grant", "3", "quantity", "9000")
	ok(owner, "admin", "grant", "4", "quantity", "23")
	if num("SELECT fish FROM players WHERE uid='"+owner+"'") != 9000 || num("SELECT gems FROM players WHERE uid='"+owner+"'") != 23 {
		t.Fatal("wallet")
	}
	for i := 1; i <= 10; i++ {
		ok(owner, "admin", "grant", "1", "item", fmt.Sprint(i), "quantity", "7")
	}
	if num("SELECT sum(qty) FROM inventory WHERE uid='"+owner+"'") != 70 {
		t.Fatal("inventory")
	}
	if call(owner, "admin", "grant", "2", "cat", "1", "rank", "6") != b.RU["unavailable"] {
		t.Fatal("foreign cat")
	}
	if call(owner, "admin", "grant", "1", "item", "11", "quantity", "1") != b.RU["invalid"] {
		t.Fatal("unknown item")
	}
	if call(owner, "admin", "grant", "3", "quantity", "-1") != b.RU["invalid"] {
		t.Fatal("negative quantity")
	}
	interaction := &d.InteractionCreate{Interaction: &d.Interaction{Type: d.InteractionApplicationCommand, Data: d.ApplicationCommandInteractionData{Name: "profile", Options: []*d.ApplicationCommandInteractionDataOption{{Name: "user", Type: d.ApplicationCommandOptionUser, Value: "2"}}}}}
	response, e := handlers["profile"].Handler(game.Request{Context: ctx, Bot: b, T: b.EN, Action: "profile", User: "1", Guild: guild, Event: interaction})
	check(e)
	if !strings.Contains(response.Embeds[0].Description, "<@2>") {
		t.Fatal("user option")
	}
	ok("1", "daily")
	if call("1", "daily") != b.RU["unavailable"] {
		t.Fatal("daily replay")
	}
	for _, k := range []string{"profile", "shop", "dex", "achievements", "quests", "weather", "shelter", "legends"} {
		ok("1", k)
	}
	for _, item := range []string{"1", "5", "7", "8", "9", "10"} {
		ok("1", "buy", "item", item)
		if item != "1" {
			ok("1", "decorate", "item", item)
		}
	}
	ok("1", "equip", "item", "1", "cat", "1")
	ok("1", "inventory")
	ok("2", "home", "user", "1")
	ok("2", "like", "user", "1")
	if call("1", "sell", "price", "100", "item", "1") != b.RU["itemUsed"] {
		t.Fatal("equipped")
	}
	ok("1", "trade", "cat", "1", "other", "3", "user", "2")
	ok("2", "offers")
	if call("3", "accept", "offer", "1") != b.RU["unavailable"] {
		t.Fatal("third party")
	}
	ok("2", "accept", "offer", "1")
	if num("SELECT count(*) FROM cats WHERE owner_id='2' AND id=1") != 1 {
		t.Fatal("swap")
	}
	ok("1", "breed", "cat", "2", "other", "1", "user", "2")
	ok("2", "accept", "offer", "2")
	ok("1", "inspect", "cat", "7")
	if call("1", "breed", "cat", "2", "other", "3") != b.RU["rest"] {
		t.Fatal("cooldown")
	}
	ok("1", "sell", "cat", "3", "price", "100")
	ok("2", "market")
	ok("2", "star", "lot", "1")
	ok("2", "favorites")
	if call("1", "expedition", "zone", "1", "cat", "3") != b.RU["locked"] {
		t.Fatal("locked")
	}
	ok("2", "purchase", "lot", "1")
	ok("1", "history")
	ok("1", "sell", "item", "1", "price", "30", "auction", "1")
	ok("2", "bid", "lot", "2", "price", "40")
	if call("3", "bid", "lot", "2", "price", "50") != b.RU["poor"] {
		t.Fatal("unfunded bid")
	}
	if num("SELECT price FROM lots WHERE id=2") != 40 {
		t.Fatal("failed bid changed the lot")
	}
	ok("3", "daily")
	ok("3", "bid", "lot", "2", "price", "50")
	exec("UPDATE lots SET ends=now() WHERE id=2")
	ok("1", "settle", "lot", "2")
	if num("SELECT qty FROM inventory WHERE uid='3' AND item=1") != 1 {
		t.Fatal("auction")
	}
	ok("1", "sell", "cat", "4", "price", "200")
	ok("1", "cancel", "lot", "3")
	ok("1", "expedition", "zone", "3", "cat", "4", "second", "5", "third", "6")
	ok("1", "return")
	exec("UPDATE trips_out SET ends=now()")
	ok("1", "return")
	ok("1", "album")
	ok("1", "friends", "cat", "4")
	if call("1", "return") != b.RU["blank"] {
		t.Fatal("duplicate return")
	}
	ok("1", "donate", "price", "150")
	ok("1", "vote", "cat", "4")
	ok("1", "king")
	ok("1", "legend", "number", "1")
	ok("1", "news")
	exec("UPDATE cats SET away_until=now()+interval '1 hour',origin='away' WHERE id=4")
	ok("2", "postcard", "cat", "4", "card", "2")
	ok("1", "mail")
	ok("2", "capsule", "card", "1")
	exec("UPDATE mail SET deliver=now() WHERE amount>0")
	ok("1", "mail")
	ok("2", "mail")
	for world.Now(guild, time.Now()).Event != 3 {
		guild += "a"
	}
	for _, uid := range []string{"1", "2", "3"} {
		ok(uid, "rescue")
	}
	if num("SELECT count(*) FROM rescues") != 3 {
		t.Fatal("rescue")
	}
	exec("INSERT INTO cats(seed,guild,owner_id) VALUES(752,'test',$1)", owner)
	id := num("SELECT id FROM cats WHERE owner_id='" + owner + "'")
	want := art.Genes(752)
	for rank := 1; rank <= 6; rank++ {
		ok(owner, "admin", "grant", "2", "cat", fmt.Sprint(id), "rank", fmt.Sprint(rank))
		want.Rank = rank - 1
		if got := art.Genes(num("SELECT seed FROM cats WHERE owner_id='" + owner + "'")); got != want {
			t.Fatal("unexpected genes", got)
		}
	}
}
