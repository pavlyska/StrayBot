package game

import (
	"context"
	d "github.com/bwmarrin/discordgo"
	"strconv"
	"strings"
	"time"
)

func splitEvent(i *d.InteractionCreate) (op, id, value string) {
	switch i.Type {
	case d.InteractionApplicationCommand:
		return "open", i.ApplicationCommandData().Name, ""
	case d.InteractionMessageComponent:
		data := i.MessageComponentData()
		op, id, _ = strings.Cut(data.CustomID, ":")
		if len(data.Values) > 0 {
			value = data.Values[0]
			if op == "open" || op == "tab" {
				id = value
			}
		}
	case d.InteractionModalSubmit:
		data := i.ModalSubmitData()
		op, id, _ = strings.Cut(data.CustomID, ":")
		value = amount(data)
	}
	return
}
func (q *Request) dispatch(routes map[string]Handler, op, id, value string) (Result, error) {
	switch op {
	case "tab":
		index, _ := strconv.Atoi(id)
		q.Action = "menu"
		return hub(*q, index), nil
	case "visit":
		if id != "home" && id != "profile" {
			return q.Note("invalid"), nil
		}
		q.Action = id
		return q.show(newDraft(id))
	case "flip":
		name, n, _ := strings.Cut(id, ":")
		if name != "album" && name != "market" {
			return q.Note("invalid"), nil
		}
		q.Action = name
		q.Args = map[string]string{"page": n}
	case "open":
		q.Action = id
		if id == "help" {
			return helpPage(*q), nil
		}
		if id == "menu" {
			return hub(*q, 0), nil
		}
		if id == "setup" {
			return q.openSetup()
		}
		if id != "profile" && id != "home" && (steps[id] != "" || confirmation(id)) {
			return q.show(newDraft(id))
		}
	case "setupChannel", "setupLanguage", "setupSave":
		q.Action = "setup"
		return q.updateSetup(op, id, value)
	case "confirm", "pick", "skip", "prev", "more", "amount":
		m, e := q.advance(op, id, value)
		if m != nil || e != nil {
			return m, e
		}
	default:
		q.Action = op
		q.ID, _ = strconv.ParseInt(id, 10, 64)
	}
	h := routes[q.Action]
	if h == nil {
		return q.Note("invalid"), nil
	}
	m, e := h(*q)
	if e == nil && m != nil && q.Action != "guest" && q.Action != "scout" && q.Action != "help" {
		links(*q, m)
	}
	return m, e
}
func edit(m Result) *d.WebhookEdit {
	attachments := []*d.MessageAttachment{}
	for n, f := range m.Files {
		attachments = append(attachments, &d.MessageAttachment{ID: strconv.Itoa(n), Filename: f.Name})
	}
	return &d.WebhookEdit{Flags: d.MessageFlagsIsComponentsV2, Components: &m.Components, Files: m.Files, Attachments: &attachments, AllowedMentions: &d.MessageAllowedMentions{}}
}
func (b *Bot) Router(routes map[string]Handler) func(*d.Session, *d.InteractionCreate) {
	return func(s *d.Session, i *d.InteractionCreate) {
		if i == nil || i.Interaction == nil || i.Member == nil || i.Member.User == nil {
			return
		}
		acked := false
		failed := Guard("interaction "+i.ID, func() {
			op, id, value := splitEvent(i)
			if op == "open" && id == "sc" {
				installEmojis(s, i, b.Lang(string(i.Locale)), &acked)
				return
			}
			if op == "" {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			q := Request{Context: ctx, Bot: b, T: b.Lang(string(i.Locale)), User: i.Member.User.ID, Guild: i.GuildID, Channel: i.ChannelID, Event: i, Args: map[string]string{}}
			if op == "form" || (op == "quantity" && q.User == OwnerID) {
				response := modal(q.T, id)
				if op == "quantity" {
					response = quantityModal(q.T, id)
				}
				if err := s.InteractionRespond(i.Interaction, response); err != nil {
					Report("open form", err)
				}
				return
			}
			public := op == "open" && (id == "scout" || id == "guest")
			ack := &d.InteractionResponse{Type: d.InteractionResponseDeferredChannelMessageWithSource, Data: &d.InteractionResponseData{Flags: d.MessageFlagsEphemeral}}
			if public {
				ack.Data.Flags = 0
			} else if i.Message != nil && i.Message.Flags&d.MessageFlagsEphemeral != 0 && i.Message.Flags&d.MessageFlagsIsComponentsV2 != 0 {
				ack.Type = d.InteractionResponseDeferredMessageUpdate
				ack.Data = nil
			}
			if err := s.InteractionRespond(i.Interaction, ack); err != nil {
				Report("interaction acknowledgement", err)
				return
			}
			acked = true
			if public {
				lang := "en"
				if i.GuildLocale != nil {
					lang = string(*i.GuildLocale)
				}
				_ = b.DB.QueryRow(ctx, "SELECT locale FROM colonies WHERE guild=$1", q.Guild).Scan(&lang)
				q.T = b.Lang(lang)
			}
			m, e := q.dispatch(routes, op, id, value)
			if e != nil || m == nil {
				m = q.failure(e)
			}
			if _, err := s.InteractionResponseEdit(i.Interaction, edit(Panel(q.T, q.Action, m))); err != nil {
				Report("upload "+q.Action, err)
				fallbackReply(s, i.Interaction, q.T, true)
			}
		})
		if failed {
			fallbackReply(s, i.Interaction, b.Lang(string(i.Locale)), acked)
		}
	}
}
