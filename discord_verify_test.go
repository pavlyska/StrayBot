package main

import (
	d "github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"os"
	"testing"
)

func TestVerifyLiveCommands(t *testing.T) {
	if os.Getenv("STRAY_VERIFY_COMMANDS") != "1" {
		t.Skip("explicit check only")
	}
	_ = godotenv.Load()
	s, e := d.New("Bot " + env("DISCORD_TOKEN"))
	if e != nil {
		t.Fatal("client unavailable")
	}
	me, e := s.User("@me")
	if e != nil {
		t.Fatal("Discord user lookup failed")
	}
	live, e := s.ApplicationCommands(me.ID, os.Getenv("DISCORD_GUILD_ID"))
	if e != nil {
		t.Fatal("Discord command lookup failed")
	}
	got := map[string]bool{}
	for _, c := range live {
		got[c.Name] = len(c.Options) == 0
	}
	names := []string{"help", "setup", "stop", "cats", "scout", "top", "guest"}
	for _, c := range extra {
		names = append(names, c.Name)
	}
	for _, name := range names {
		if !got[name] {
			t.Errorf("missing or has options: %s", name)
		}
	}
	t.Logf("Discord returned %d commands", len(live))
}
