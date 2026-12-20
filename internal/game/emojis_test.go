package game

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"strings"
	"testing"

	d "github.com/bwmarrin/discordgo"
	"stray/internal/icons"
)

type fakeGuild struct {
	emojis []*d.Emoji
	limit  int
}

func (g *fakeGuild) GuildEmojis(id string, _ ...d.RequestOption) ([]*d.Emoji, error) {
	if id != "target" {
		return nil, errors.New("wrong guild")
	}
	return g.emojis, nil
}
func (g *fakeGuild) GuildEmojiCreate(id string, p *d.EmojiParams, _ ...d.RequestOption) (*d.Emoji, error) {
	if id != "target" || len(g.emojis) >= g.limit {
		return nil, errors.New("full")
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(p.Image, "data:image/png;base64,"))
	if err != nil {
		return nil, err
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil || im.Bounds().Dx() != 128 || im.Bounds().Dy() != 128 || len(data) > 256*1024 {
		return nil, errors.New("invalid sprite")
	}
	e := &d.Emoji{Name: p.Name, ID: fmt.Sprint(100000000000000000 + len(g.emojis))}
	g.emojis = append(g.emojis, e)
	return e, nil
}

func TestEmojiInstall(t *testing.T) {
	if len(icons.Keys) > 50 {
		t.Fatal("too many sprites")
	}
	g := &fakeGuild{limit: 3, emojis: []*d.Emoji{{Name: "stray_tree", ID: "123"}}}
	var partial, full, retry installReport
	if err := partial.run(context.Background(), g, "target"); err == nil || partial.created != 2 || !strings.Contains(partial.config.String(), "tree = stray_tree:123") {
		t.Fatal("lost partial installation")
	}
	g.limit = 50
	if err := full.run(context.Background(), g, "target"); err != nil || full.reused != 3 || len(g.emojis) != len(icons.Keys) {
		t.Fatal(err)
	}
	if err := retry.run(context.Background(), g, "target"); err != nil || retry.created != 0 || retry.config.String() != full.config.String() {
		t.Fatal("non-idempotent install", err)
	}
}
func TestMenuEmojiFields(t *testing.T) {
	q := uiFixture(t)
	for _, s := range sections {
		for _, action := range strings.Fields(s.actions) {
			if icons.Component(actionIcons[action]) == nil {
				t.Error(action)
			}
		}
	}
	opts, err := q.choices(newDraft("buy"), "item")
	if err != nil || len(opts) != 10 {
		t.Fatal(err)
	}
	for _, o := range opts {
		if o.Emoji == nil || strings.Contains(o.Label, "<:") || strings.Contains(o.Label, "{") {
			t.Error(o)
		}
	}
}
