package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/alicebob/miniredis/v2"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"image/png"
	"os"
	"stray/cogs/collection"
	"stray/cogs/hunt"
	"stray/cogs/travel"
	"stray/internal/art"
	"stray/internal/game"
	"strings"
	"testing"
	"time"
)

func TestArt(t *testing.T) {
	for i := int64(0); i < 8; i++ {
		b := art.PNG(i, int(i%4))
		if !bytes.Equal(b, art.PNG(i, int(i%4))) {
			t.Fatal("unstable")
		}
		im, e := png.Decode(bytes.NewReader(b))
		if e != nil || im.Bounds().Dx() != 512 {
			t.Fatal(e)
		}
	}
}
func TestLanguages(t *testing.T) {
	ru, e := game.Load("lang/RU-ru.json")
	if e != nil {
		t.Fatal(e)
	}
	en, e := game.Load("lang/EN-en.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(ru) != len(en) {
		t.Fatal("key count")
	}
	for k, v := range ru {
		if en[k] == "" || strings.Count(v, "|") != strings.Count(en[k], "|") || strings.Count(v, "%") != strings.Count(en[k], "%") {
			t.Error(k)
		}
	}
}
func TestGame(t *testing.T) {
	url := os.Getenv("STRAY_TEST_DB")
	if url == "" {
		t.Skip("set STRAY_TEST_DB to a disposable database")
	}
	ctx := context.Background()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, e := pgxpool.New(ctx, url)
	check(e)
	defer db.Close()
	_, e = db.Exec(ctx, game.Schema)
	check(e)
	mr := miniredis.RunT(t)
	r := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer r.Close()
	ru, e := game.Load("lang/RU-ru.json")
	check(e)
	b := &game.Bot{DB: db, R: r, RU: ru}
	origin := fmt.Sprint(time.Now().UnixNano())
	q := game.Request{Context: ctx, Bot: b, T: ru, Guild: origin, User: "42", Action: "scout"}
	m, e := hunt.Handle(q)
	check(e)
	if len(m.Files) != 1 {
		t.Fatal("no portrait")
	}
	m, e = hunt.Handle(q)
	check(e)
	if len(m.Files) != 0 {
		t.Fatal("no cooldown")
	}
	c, e := game.Read(db.QueryRow(ctx, game.SelectCat+"WHERE guild=$1", origin))
	check(e)
	defer db.Exec(ctx, "DELETE FROM cats WHERE guild=$1", origin)
	answer := art.Genes(c.Seed).Mood % 3
	result, e := b.Claim(ctx, c.ID, origin, "bad", (answer+1)%3)
	check(e)
	if result != "miss" {
		t.Fatal(result)
	}
	result, e = b.Claim(ctx, c.ID, origin, "bad", answer)
	check(e)
	if result != "used" {
		t.Fatal(result)
	}
	out := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() { _, e := b.Claim(ctx, c.ID, origin, fmt.Sprint(i), answer); out <- e }()
	}
	wins := 0
	for range 8 {
		e := <-out
		if e == nil {
			wins++
		} else if !errors.Is(e, pgx.ErrNoRows) {
			t.Fatal(e)
		}
	}
	if wins != 1 {
		t.Fatal(wins)
	}
	check(db.QueryRow(ctx, "SELECT owner_id FROM cats WHERE id=$1", c.ID).Scan(&q.User))
	q.ID = c.ID
	for _, a := range []string{"cat", "go", "hat", "hat"} {
		q.Action = a
		_, e = collection.Handle(q)
		check(e)
	}
	q.Guild = origin + "guest"
	q.User = "visitor"
	q.Action = "guest"
	_, e = travel.Handle(q)
	check(e)
	q.Action = "pet"
	q.Event = &d.InteractionCreate{Interaction: &d.Interaction{Message: &d.Message{Timestamp: time.Now().Add(time.Second)}}}
	for range 2 {
		_, e = travel.Handle(q)
		check(e)
	}
	c, e = game.Read(db.QueryRow(ctx, game.SelectCat+"WHERE id=$1", q.ID))
	check(e)
	if c.Pets != 1 || c.Places != 1 || c.Trips != 1 || c.Hat != 2 {
		t.Fatal(c)
	}
	_, e = collection.Top(q)
	check(e)
}
