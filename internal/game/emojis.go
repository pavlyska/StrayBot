package game

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	d "github.com/bwmarrin/discordgo"
	"stray/assets"
	"stray/internal/icons"
)

var installations sync.Map

type emojiAPI interface {
	GuildEmojis(string, ...d.RequestOption) ([]*d.Emoji, error)
	GuildEmojiCreate(string, *d.EmojiParams, ...d.RequestOption) (*d.Emoji, error)
}
type installReport struct {
	created, reused int
	config          strings.Builder
}

func (r *installReport) run(ctx context.Context, s emojiAPI, guild string) error {
	existing, err := s.GuildEmojis(guild, d.WithContext(ctx))
	if err != nil {
		return err
	}
	known := map[string]*d.Emoji{}
	for _, e := range existing {
		if !e.Animated {
			known[e.Name] = e
		}
	}
	var firstErr error
	for _, key := range icons.Keys {
		name := "stray_" + key
		e := known[name]
		if e != nil {
			r.reused++
		} else {
			// Keep collecting existing IDs even if Discord has no slots left.
			if firstErr != nil {
				continue
			}
			data, err := assets.Emojis.ReadFile("emojis/" + key + ".png")
			if err != nil {
				return err
			}
			p := &d.EmojiParams{Name: name, Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)}
			e, err = s.GuildEmojiCreate(guild, p, d.WithContext(ctx))
			if err != nil {
				firstErr = err
				continue
			}
			r.created++
		}
		fmt.Fprintf(&r.config, "%s = %s:%s\n", key, e.Name, e.ID)
	}
	return firstErr
}
func installEmojis(s *d.Session, i *d.InteractionCreate, t Text, acked *bool) {
	respond := func(msg string) {
		if err := s.InteractionRespond(i.Interaction, &d.InteractionResponse{Type: d.InteractionResponseChannelMessageWithSource, Data: &d.InteractionResponseData{Content: msg, Flags: d.MessageFlagsEphemeral}}); err != nil {
			log.Print("sc: response failed")
		}
	}
	if i.GuildID == "" || i.Member == nil || i.Member.User == nil || i.Member.User.ID != OwnerID {
		respond(t["sc.denied"])
		return
	}
	if _, busy := installations.LoadOrStore(i.GuildID, true); busy {
		respond(t["sc.busy"])
		return
	}
	defer installations.Delete(i.GuildID)
	if err := s.InteractionRespond(i.Interaction, &d.InteractionResponse{Type: d.InteractionResponseDeferredChannelMessageWithSource, Data: &d.InteractionResponseData{Flags: d.MessageFlagsEphemeral}}); err != nil {
		log.Print("sc: acknowledgment failed")
		return
	}
	*acked = true
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	var report installReport
	err := report.run(ctx, s, i.GuildID)
	msg := t.F("sc.result", report.created, report.reused, len(icons.Keys))
	reply := &d.WebhookEdit{Content: &msg}
	if report.config.Len() > 0 {
		reply.Files = []*d.File{{Name: "emojis.conf", ContentType: "text/plain", Reader: strings.NewReader(report.config.String())}}
	} else {
		msg = ""
	}
	if err != nil {
		Report("sc guild "+i.GuildID, err)
		msg = strings.TrimSpace(msg + "\n" + t["sc.failed"])
	}
	if _, err = s.InteractionResponseEdit(i.Interaction, reply); err != nil {
		log.Print("sc: could not deliver config")
	}
}

var actionIcons = map[string]string{
	"cats": "paw", "scout": "search", "guest": "compass", "inspect": "search", "dex": "book", "friends": "heart", "breed": "heart", "top": "cup",
	"home": "home", "decorate": "sofa", "like": "heart", "inventory": "box", "equip": "hat", "shop": "shop", "buy": "coin",
	"profile": "gem", "daily": "gift", "quests": "scroll", "achievements": "cup",
	"market": "market", "sell": "tag", "purchase": "coin", "bid": "hammer", "cancel": "no", "star": "star", "favorites": "star", "history": "scroll", "trade": "swap", "offers": "mail", "accept": "yes", "decline": "no",
	"expedition": "compass", "return": "box", "album": "camera", "postcard": "mail", "mail": "mail", "capsule": "box",
	"weather": "sun", "news": "scroll", "shelter": "shelter", "donate": "gift", "rescue": "heart", "vote": "yes", "king": "crown", "legends": "book", "legend": "star",
	"setup": "gear", "admin": "gear", "stop": "no", "tab": "menu", "confirm": "yes", "visit": "search", "form": "coin", "quantity": "box", "pet": "heart", "cat": "paw", "item": "box",
}
