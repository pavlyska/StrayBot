package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	d "github.com/bwmarrin/discordgo"
	"github.com/redis/go-redis/v9"
)

type fakeCommands struct {
	existing map[string][]*d.ApplicationCommand
	writes   []string
	fail     bool
}

func (f *fakeCommands) ApplicationCommands(app, guild string, _ ...d.RequestOption) ([]*d.ApplicationCommand, error) {
	return f.existing[guild], nil
}
func (f *fakeCommands) ApplicationCommandBulkOverwrite(app, guild string, cmds []*d.ApplicationCommand, _ ...d.RequestOption) ([]*d.ApplicationCommand, error) {
	if f.fail {
		return nil, errors.New("unavailable")
	}
	for _, c := range cmds {
		f.writes = append(f.writes, guild+":"+c.Name)
	}
	return cmds, nil
}
func (f *fakeCommands) ApplicationCommandCreate(app, guild string, c *d.ApplicationCommand, _ ...d.RequestOption) (*d.ApplicationCommand, error) {
	f.writes = append(f.writes, "single:"+guild+":"+c.Name)
	return c, nil
}
func TestGlobalRegistration(t *testing.T) {
	server := miniredis.RunT(t)
	r := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer r.Close()
	want := []*d.ApplicationCommand{{Name: "help"}, {Name: "sc"}}
	f := &fakeCommands{existing: map[string][]*d.ApplicationCommand{
		"old": {{Name: "help", Type: d.ChatApplicationCommand}, {Name: "other", Type: d.UserApplicationCommand}},
	}}
	run := func() error { return syncCommands(context.Background(), f, r, "app", "old", want) }
	f.fail = true
	if run() == nil {
		t.Fatal("failed global sync should be retried")
	}
	f.fail = false
	for i := 0; i < 2; i++ {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.writes) != 3 || f.writes[0] != ":help" || f.writes[1] != ":sc" || f.writes[2] != "single:old:help" {
		t.Fatal(f.writes)
	}
	want[0].Description = "updated"
	if err := run(); err != nil || len(f.writes) != 6 {
		t.Fatal(f.writes, err)
	}
	server.FastForward(25 * time.Hour)
	if err := run(); err != nil || len(f.writes) != 9 {
		t.Fatal(f.writes, err)
	}
	if err := syncCommands(context.Background(), f, r, "another", "new", want); err != nil || len(f.writes) != 11 {
		t.Fatal(f.writes, err)
	}
}
