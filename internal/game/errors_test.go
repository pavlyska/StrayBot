package game

import (
	"context"
	"errors"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestFailureBoundary(t *testing.T) {
	q := uiFixture(t)
	rolledBack := false
	if !Guard("test", func() { defer func() { rolledBack = true }(); panic("test") }) || !rolledBack {
		t.Fatal("panic escaped or skipped cleanup")
	}
	if Guard("next", func() {}) {
		t.Fatal("healthy action failed")
	}
	for err, key := range map[error]string{context.DeadlineExceeded: "timeout", pgx.ErrNoRows: "missing", errors.New("private detail"): "error"} {
		if got := q.failure(err).Embeds[0].Description; got == "" || got != q.T[key] {
			t.Errorf("want %s, got %q", key, got)
		}
	}
}

type replyTransport func(*http.Request) (*http.Response, error)

func (f replyTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestRouterFallback(t *testing.T) {
	for _, crash := range []bool{false, true} {
		q := uiFixture(t)
		s, err := d.New("Bot test")
		if err != nil {
			t.Fatal(err)
		}
		calls, edits := 0, 0
		var last string
		s.Client = &http.Client{Transport: replyTransport(func(r *http.Request) (*http.Response, error) {
			status, body := 204, ""
			if r.Method == http.MethodPatch {
				edits++
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				last = string(data)
				status, body = 200, "{}"
				if !crash && edits == 1 {
					status, body = 400, `{"code":50035,"message":"invalid"}`
				}
			}
			return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})}
		q.Event.Type = d.InteractionApplicationCommand
		q.Event.Data = d.ApplicationCommandInteractionData{Name: "daily"}
		q.Event.Member.User = &d.User{ID: "42"}
		q.Event.Locale = d.Russian
		q.Bot.Router(map[string]Handler{"daily": func(q Request) (Result, error) {
			calls++
			if crash {
				panic("unexpected")
			}
			return q.Note("done"), nil
		}})(s, q.Event)
		if calls != 1 || !strings.Contains(last, q.RU["replyFailed"]) {
			t.Fatalf("crash=%v, runs=%d, reply=%s", crash, calls, last)
		}
	}
}
