package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"stray/cogs/collection"
	"stray/cogs/economy"
	"stray/internal/game"
	"testing"
	"time"
)

func TestWardrobeAndRewards(t *testing.T) {
	url := os.Getenv("STRAY_TEST_DB")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("wardrobe_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.Exec(ctx, game.Schema); err != nil {
		t.Fatal(err)
	}
	b := texts(t)
	b.DB = db
	q := game.Request{Context: ctx, Bot: b, T: b.RU, Action: "hat", User: "42", Guild: "1"}
	if err = db.QueryRow(ctx, "INSERT INTO cats(seed,guild,owner_id,hat,pets) VALUES(1,'1','42',1,3) RETURNING id").Scan(&q.ID); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{3, 0, 1} {
		if _, err = collection.Handle(q); err != nil {
			t.Fatal(err)
		}
		var hat int
		if err = db.QueryRow(ctx, "SELECT hat FROM cats WHERE id=$1", q.ID).Scan(&hat); err != nil || hat != want {
			t.Fatal(err, hat, want)
		}
	}
	for _, action := range []string{"achievements", "quests", "achievements", "quests", "profile", "home"} {
		q.Action = action
		if result, err := game.Run(q, nil, economy.Handle); err != nil || result == nil {
			t.Fatal(action, err)
		}
	}
	var fish, gems int
	if err = db.QueryRow(ctx, "SELECT fish,gems FROM players WHERE uid='42'").Scan(&fish, &gems); err != nil || fish != 105 || gems != 1 {
		t.Fatal("unexpected rewards", fish, gems, err)
	}
}
