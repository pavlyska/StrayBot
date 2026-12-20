package game

import (
	"bytes"
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"stray/assets"
	"stray/internal/icons"
	"strconv"
	"strings"
)

type category struct {
	banner  string
	icon    string
	color   int
	actions string
}

var sections = []category{
	{"rooftop", "paw", 0x6ad4b2, "cats scout guest inspect dex friends breed top"},
	{"house", "home", 0xf4af7e, "home decorate like inventory equip shop buy"},
	{"jewel", "gem", 0x9c92ff, "profile daily quests achievements"},
	{"bazaar", "market", 0xf6c662, "market sell purchase bid cancel star favorites history trade offers accept decline"},
	{"journey", "compass", 0x66bfff, "expedition return album postcard mail capsule"},
	{"town", "moon", 0xcb97ec, "weather news shelter donate rescue vote king legends legend"},
	{"workshop", "gear", 0x96a1b4, "setup stop"},
}

func banner(m Result, name string) {
	if len(m.Embeds) == 0 || m.Embeds[0].Image != nil || len(m.Files) != 0 {
		return
	}
	file := name + ".png"
	data, err := assets.Menus.ReadFile("menus/" + file)
	if err != nil {
		return
	}
	m.Files = []*d.File{{Name: file, ContentType: "image/png", Reader: bytes.NewReader(data)}}
	m.Embeds[0].Image = &d.MessageEmbedImage{URL: "attachment://" + file}
}

func group(action string) int {
	if action == "admin" {
		return 6
	}
	switch action {
	case "cat", "hat", "page", "go", "pet", "try0", "try1", "try2":
		return 0
	}
	for i, s := range sections {
		for _, k := range strings.Fields(s.actions) {
			if action == k {
				return i
			}
		}
	}
	return 0
}
func row(items ...d.MessageComponent) d.ActionsRow { return d.ActionsRow{Components: items} }
func button(id, label string, style d.ButtonStyle) d.Button {
	action, arg, _ := strings.Cut(id, ":")
	if action == "open" {
		action = arg
	}
	label, emoji := icons.Label(label, actionIcons[action])
	return d.Button{CustomID: id, Label: label, Style: style, Emoji: emoji}
}
func opt(value, label string) d.SelectMenuOption {
	label, emoji := icons.Label(label, actionIcons[value])
	return d.SelectMenuOption{Value: value, Label: label, Emoji: emoji}
}
func picker(id, placeholder string, opts []d.SelectMenuOption) d.ActionsRow {
	return row(d.SelectMenu{MenuType: d.StringSelectMenu, CustomID: id, Placeholder: placeholder, Options: opts, MaxValues: 1})
}
func admin(q Request) bool {
	return q.Event != nil && q.Event.Interaction != nil && q.Event.Member != nil && q.Event.Member.Permissions&d.PermissionAdministrator != 0
}
func hub(q Request, index int) Result {
	t := q.T
	if index < 0 || index >= len(sections) || index == 6 && !admin(q) {
		index = 0
	}
	s := sections[index]
	var tabs, items []d.SelectMenuOption
	for i, v := range sections {
		if i == 6 && !admin(q) {
			continue
		}
		o := opt(strconv.Itoa(i), t.At("ui.sections", i))
		o.Emoji = icons.Component(v.icon)
		o.Default = i == index
		tabs = append(tabs, o)
	}
	for _, k := range strings.Fields(s.actions) {
		o := opt(k, t["ui."+k])
		o.Description = t["cmd."+k]
		items = append(items, o)
	}
	m := Msg(icons.Text(s.icon)+"  "+t.At("ui.sections", index), t.At("ui.intros", index))
	m.Embeds[0].Color = s.color
	banner(m, s.banner)
	m.Components = []d.MessageComponent{picker("tab", t["ui.browse"], tabs), picker("open", t["ui.choose"], items),
		row(button("open:cats", t["ui.cats"], d.PrimaryButton), button("open:daily", t["ui.daily"], d.SecondaryButton), button("open:shop", t["ui.shop"], d.SecondaryButton))}
	return m
}
func links(q Request, m Result) {
	t := q.T
	if q.Action == "admin" {
		if q.User == OwnerID {
			m.Components = append(m.Components, row(button("open:admin", t["ui.admin"], d.PrimaryButton), button("open:inventory", t["ui.inventory"], d.SecondaryButton), button("open:profile", t["ui.profile"], d.SecondaryButton)))
		}
		return
	}
	quick := map[string]string{
		"shop": "buy inventory", "inventory": "equip decorate sell", "home": "decorate like", "market": "purchase bid sell star", "offers": "accept decline trade", "profile": "daily quests achievements", "shelter": "donate rescue", "legends": "legend", "mail": "postcard capsule", "king": "vote", "news": "weather", "return": "expedition album", "cats": "breed trade", "favorites": "purchase bid star", "cat": "equip expedition", "go": "album", "buy": "shop inventory", "trade": "offers", "breed": "cats offers", "history": "market", "dex": "cats", "quests": "daily", "equip": "cats", "weather": "rescue", "album": "expedition"}
	var buttons []d.MessageComponent
	for _, k := range strings.Fields(quick[q.Action]) {
		style := d.SecondaryButton
		if len(buttons) == 0 {
			style = d.PrimaryButton
		}
		buttons = append(buttons, button("open:"+k, t["ui."+k], style))
	}
	if q.Action == "home" || q.Action == "profile" {
		buttons = append(buttons, button("visit:"+q.Action, t["ui.visit"], d.SecondaryButton))
	}
	if len(buttons) > 0 {
		m.Components = append(m.Components, row(buttons...))
	}
	var nav []d.MessageComponent
	if q.Action == "market" || q.Action == "album" {
		n, _ := strconv.Atoi(q.Args["page"])
		n = max(1, n)
		if n > 1 {
			nav = append(nav, button(fmt.Sprintf("flip:%s:%d", q.Action, n-1), "◀", d.SecondaryButton))
		}
		if m.Embeds[0].Description != t["blank"] {
			nav = append(nav, button(fmt.Sprintf("flip:%s:%d", q.Action, n+1), "▶", d.SecondaryButton))
		}
	}
	nav = append(nav, button(fmt.Sprintf("tab:%d", group(q.Action)), t["ui.menu"], d.SecondaryButton))
	m.Components = append(m.Components, row(nav...))
}

// Panel converts the game result at the transport boundary. No embeds or content
// may be sent together with the Components V2 flag.
func Panel(t Text, action string, m Result) Result {
	if len(m.Embeds) == 0 {
		return m
	}
	e := m.Embeds[0]
	if len(m.Components) > 0 && action != "help" && action != "menu" && action != "scout" && action != "guest" {
		banner(m, action)
	}
	s := sections[group(action)]
	color := e.Color
	if color == 0x84dbc4 {
		color = s.color
	}
	title := e.Title
	if title == "🐾  Stray" && t["ui."+action] != "" {
		title = t["ui."+action]
	}
	if title == t["ui."+action] && actionIcons[action] != "" {
		if label, emoji := icons.Label(title, ""); emoji == nil {
			title = icons.Text(actionIcons[action]) + "  " + label
		}
	}
	title = icons.Inline(title)
	header := "-# STRAY    /    " + strings.ToUpper(t.At("ui.sections", group(action)))
	if action == "menu" || action == "help" {
		header = "-# STRAY     •     " + icons.Inline(t["ui."+action])
	}
	parts := []d.MessageComponent{d.TextDisplay{Content: header + "\n## " + title}}
	if e.Image != nil {
		parts = append(parts, d.MediaGallery{Items: []d.MediaGalleryItem{{Media: d.UnfurledMediaItem{URL: e.Image.URL}, Description: &title}}})
	}
	if e.Description != "" {
		parts = append(parts, d.TextDisplay{Content: icons.Inline(e.Description)})
	}
	if len(m.Components) > 0 {
		parts = append(parts, d.Separator{})
		parts = append(parts, m.Components...)
	}
	m.Components = []d.MessageComponent{d.Container{AccentColor: &color, Components: parts}}
	m.Embeds = nil
	m.Content = ""
	m.Flags = d.MessageFlagsIsComponentsV2
	return m
}
func Closed(t Text, user string) []d.MessageComponent {
	return Panel(t, "scout", Msg("🏠  "+t["won"], t.F("caught", user))).Components
}
