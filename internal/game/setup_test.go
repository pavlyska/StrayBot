package game

import (
	"encoding/json"
	"strings"
	"testing"

	d "github.com/bwmarrin/discordgo"
)

func TestSetupPanel(t *testing.T) {
	q := uiFixture(t)
	q.Event.Type = d.InteractionMessageComponent
	q.Event.Data = d.MessageComponentInteractionData{Resolved: d.ComponentInteractionDataResolved{Channels: map[string]*d.Channel{
		"84": {ID: "84", Type: d.ChannelTypeGuildText, GuildID: q.Guild},
		"85": {ID: "85", Type: d.ChannelTypeGuildVoice, GuildID: q.Guild},
		"86": {ID: "86", Type: d.ChannelTypeGuildText, GuildID: "999"},
	}}}
	m, err := q.setupPanel(newDraft("setup"), "")
	if err != nil {
		t.Fatal(err)
	}
	getSave := func(m Result) d.Button { return m.Components[2].(d.ActionsRow).Components[0].(d.Button) }
	if !getSave(m).Disabled {
		t.Fatal("save enabled before selecting channel and language")
	}
	change := func(op, value string) {
		t.Helper()
		m, err = q.dispatch(nil, op, key(m), value)
		if err != nil || m == nil || len(m.Components) != 3 {
			t.Fatal(op, err)
		}
	}
	change("setupLanguage", "ru")
	change("setupChannel", "85")
	change("setupChannel", "86")
	if !getSave(m).Disabled {
		t.Fatal("invalid channel accepted")
	}
	change("setupChannel", "84")
	if getSave(m).Disabled || !strings.Contains(m.Embeds[0].Description, "<#84>") || !strings.Contains(m.Embeds[0].Description, "Русский") {
		t.Fatal("selection lost")
	}
	id := key(m)
	q.Event.Member.Permissions = d.PermissionManageServer | d.PermissionManageRoles
	denied, err := q.dispatch(nil, "setupSave", id, "")
	if err != nil || denied.Embeds[0].Description != q.T["denied"] {
		t.Fatal("permission downgrade was ignored")
	}
	for _, cmd := range []string{"setup", "stop"} {
		denied, err = q.dispatch(nil, "open", cmd, "")
		if err != nil || denied.Embeds[0].Description != q.T["denied"] {
			t.Fatal(cmd)
		}
	}
}

func TestHelpAndMenu(t *testing.T) {
	for _, locale := range []d.Locale{d.Russian, d.EnglishUS} {
		q := uiFixture(t)
		q.Event.AppID = "1234"
		q.Event.Locale = locale
		q.T = q.Lang(string(locale))
		q.Event.Member.Permissions = 0
		h, err := q.dispatch(nil, "open", "help", "")
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(Panel(q.T, q.Action, h))
		if err != nil {
			t.Fatal(err)
		}
		path := "/docs/en/"
		if locale == d.Russian {
			path = "/docs/ru/"
		}
		for _, expected := range []string{"open:menu", path + "commands.md", "github.com/pavlyska/StrayBot", "client_id=1234", "/issues", "/LICENSE"} {
			if !strings.Contains(string(raw), expected) {
				t.Error("missing", expected)
			}
		}
		if strings.Contains(string(raw), "open:setup") || strings.Contains(string(raw), "open:admin") {
			t.Error("unexpected admin controls")
		}
		menu, err := q.dispatch(nil, "open", "menu", "")
		if err != nil || q.Action != "menu" {
			t.Fatal(err)
		}
		tabs := menu.Components[0].(d.ActionsRow).Components[0].(d.SelectMenu)
		if len(tabs.Options) != 6 {
			t.Fatal("admin tab visible")
		}
		q.Event.Member.Permissions = d.PermissionAdministrator
		q.User = OwnerID
		raw, _ = json.Marshal(helpPage(q).Components)
		if !strings.Contains(string(raw), "open:setup") || !strings.Contains(string(raw), "open:admin") {
			t.Fatal("missing privileged buttons")
		}
	}
}
