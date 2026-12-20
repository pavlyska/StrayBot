package game

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"time"

	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Never log request bodies, webhook URLs or database connection strings.
func Report(action string, err error) {
	var rest *d.RESTError
	var db *pgconn.PgError
	switch {
	case errors.As(err, &rest) && rest.Message != nil:
		log.Printf("%s: Discord code=%d", action, rest.Message.Code)
	case errors.As(err, &db):
		log.Printf("%s: PostgreSQL code=%s", action, db.Code)
	case errors.Is(err, context.DeadlineExceeded):
		log.Printf("%s: timeout", action)
	case errors.Is(err, context.Canceled):
		log.Printf("%s: canceled", action)
	default:
		log.Printf("%s: unexpected error (%T)", action, err)
	}
}

// Guard isolates one interaction or one scheduled job. The transaction's
// deferred rollback runs before this boundary catches unexpected panics.
func Guard(action string, fn func()) (failed bool) {
	defer func() {
		if v := recover(); v != nil {
			log.Printf("%s: panic (%T)\n%s", action, v, debug.Stack())
			failed = true
		}
	}()
	fn()
	return false
}

func (q Request) failure(err error) Result {
	if errors.Is(err, pgx.ErrNoRows) {
		return q.Note("missing")
	}
	Report("action "+q.Action, err)
	if errors.Is(err, context.DeadlineExceeded) {
		return q.Note("timeout")
	}
	return q.Note("error")
}

// A failed upload must not cause a purchase or reward to run twice.
func fallbackReply(s *d.Session, i *d.Interaction, t Text, acked bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var err error
	if acked {
		parts := []d.MessageComponent{d.TextDisplay{Content: t["replyFailed"]}}
		_, err = s.InteractionResponseEdit(i, &d.WebhookEdit{Flags: d.MessageFlagsIsComponentsV2, Components: &parts, Attachments: &[]*d.MessageAttachment{}}, d.WithContext(ctx))
	} else {
		err = s.InteractionRespond(i, &d.InteractionResponse{Type: d.InteractionResponseChannelMessageWithSource, Data: &d.InteractionResponseData{Content: t["error"], Flags: d.MessageFlagsEphemeral}}, d.WithContext(ctx))
	}
	if err != nil {
		Report(fmt.Sprintf("fallback %s", i.ID), err)
	}
}
