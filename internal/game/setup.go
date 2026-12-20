package game

import (
	"errors"
	"strings"

	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

const encounterPermissions = d.PermissionViewChannel | d.PermissionSendMessages | d.PermissionEmbedLinks | d.PermissionAttachFiles

func (q Request) openSetup() (Result, error) {
	if !admin(q) {
		return q.Note("denied"), nil
	}
	var channel, locale string
	err := q.DB.QueryRow(q, "SELECT channel,locale FROM colonies WHERE guild=$1", q.Guild).Scan(&channel, &locale)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	f := newDraft("setup")
	if channel != "" && q.S != nil && q.S.State != nil {
		if c, e := q.S.State.Channel(channel); e == nil && validChannel(c, q.Guild) {
			f.Args["channel"] = channel
		}
	}
	if locale != "" {
		if strings.HasPrefix(locale, "ru") {
			locale = "ru"
		} else {
			locale = "en"
		}
		f.Args["language"] = locale
	}
	return q.setupPanel(f, "")
}

func validChannel(c *d.Channel, guild string) bool {
	return c != nil && c.ID != "" && c.GuildID == guild && c.Type == d.ChannelTypeGuildText
}

func (q Request) setupPanel(f *draft, warning string) (Result, error) {
	t := q.T
	id, err := q.save(f)
	if err != nil {
		return nil, err
	}
	ch, lang := f.Args["channel"], f.Args["language"]
	channels := d.SelectMenu{MenuType: d.ChannelSelectMenu, CustomID: "setupChannel:" + id, Placeholder: t["field.channel"], ChannelTypes: []d.ChannelType{d.ChannelTypeGuildText}, MaxValues: 1}
	channelLabel := t["setup.none"]
	if ch != "" {
		channels.DefaultValues = []d.SelectMenuDefaultValue{{ID: ch, Type: d.SelectMenuDefaultValueChannel}}
		channelLabel = "<#" + ch + ">"
	}
	options := []d.SelectMenuOption{opt("ru", "Русский"), opt("en", "English")}
	languageLabel := t["setup.none"]
	for i := range options {
		options[i].Default = options[i].Value == lang
		if options[i].Default {
			languageLabel = options[i].Label
		}
	}
	body := t.F("setup.info", channelLabel, languageLabel)
	if warning != "" {
		body += "\n\n" + warning
	}
	m := Msg(t["ui.setup"], body)
	save := button("setupSave:"+id, t["setup.save"], d.SuccessButton)
	save.Disabled = ch == "" || (lang != "en" && lang != "ru")
	m.Components = []d.MessageComponent{row(channels), picker("setupLanguage:"+id, t["field.language"], options),
		row(save, button("tab:6", t["ui.menu"], d.SecondaryButton))}
	return m, nil
}

func (q Request) updateSetup(op, id, value string) (Result, error) {
	if !admin(q) {
		return q.Note("denied"), nil
	}
	f, err := q.take(id)
	if errors.Is(err, redis.Nil) {
		return q.Note("ui.stale"), nil
	}
	if err != nil {
		return nil, err
	}
	if f.Action != "setup" {
		return q.Note("invalid"), nil
	}
	switch op {
	case "setupChannel":
		data := q.Event.MessageComponentData()
		c := data.Resolved.Channels[value]
		// Discord may omit guild_id from a resolved channel. Recheck it on save.
		if c == nil || c.ID != value || value == "" || c.Type != d.ChannelTypeGuildText || (c.GuildID != "" && c.GuildID != q.Guild) {
			return q.setupPanel(f, q.T["setup.channelError"])
		}
		f.Args["channel"] = value
	case "setupLanguage":
		if value != "ru" && value != "en" {
			return q.setupPanel(f, q.T["invalid"])
		}
		f.Args["language"] = value
	case "setupSave":
		ch, lang := f.Args["channel"], f.Args["language"]
		if ch == "" || (lang != "en" && lang != "ru") {
			return q.setupPanel(f, q.T["setup.choose"])
		}
		c, err := q.S.Channel(ch, d.WithContext(q))
		if err != nil || !validChannel(c, q.Guild) {
			delete(f.Args, "channel")
			return q.setupPanel(f, q.T["setup.channelError"])
		}
		perms, err := q.S.UserChannelPermissions(q.S.State.User.ID, ch, d.WithContext(q))
		if err != nil || perms&encounterPermissions != encounterPermissions {
			return q.setupPanel(f, q.T["setup.permissions"])
		}
		_, err = q.DB.Exec(q, `INSERT INTO colonies(guild,channel,locale) VALUES($1,$2,$3)
    ON CONFLICT(guild) DO UPDATE SET channel=excluded.channel,locale=excluded.locale,next_spawn=now()`, q.Guild, ch, lang)
		if err != nil {
			return nil, err
		}
		m := q.Note("ready", ch, map[string]string{"ru": "Русский", "en": "English"}[lang])
		m.Components = []d.MessageComponent{row(button("open:setup", q.T["setup.edit"], d.PrimaryButton), button("open:stop", q.T["ui.stop"], d.DangerButton), button("open:menu", q.T["ui.menu"], d.SecondaryButton))}
		return m, nil
	default:
		return q.Note("invalid"), nil
	}
	return q.setupPanel(f, "")
}
