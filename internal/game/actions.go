package game

import (
	"context"
	"errors"
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"strconv"
	"strings"
)

type Action struct {
	Request
	Tx   pgx.Tx
	Args map[string]string
}
type Result = *d.MessageSend
type Command struct {
	Name, Options string
	Run           func(*Action) Result
}
type rejected struct{ msg Result }
type dbFailure struct{ err error }

func check(e error) {
	if e != nil {
		panic(dbFailure{e})
	}
}
func (a *Action) Require(ok bool, key string, x ...any) {
	if !ok {
		panic(rejected{a.Note(key, x...)})
	}
}
func (a *Action) Exec(sql string, p ...any) int64 {
	tag, e := a.Tx.Exec(a, sql, p...)
	check(e)
	return tag.RowsAffected()
}
func (a *Action) One(sql string, params ...any) func(...any) {
	return func(fields ...any) { check(a.Tx.QueryRow(a, sql, params...).Scan(fields...)) }
}
func (a *Action) Int(sql string, p ...any) int64 { var n int64; a.One(sql, p...)(&n); return n }
func (a *Action) Rows(sql string, p ...any) [][]any {
	rows, e := a.Tx.Query(a, sql, p...)
	check(e)
	defer rows.Close()
	var out [][]any
	for rows.Next() {
		v, e := rows.Values()
		check(e)
		out = append(out, v)
	}
	check(rows.Err())
	return out
}
func (a *Action) N(key string) int64 { n, _ := strconv.ParseInt(a.Args[key], 10, 64); return n }
func (a *Action) Player(uid string) {
	a.Exec("INSERT INTO players(uid) VALUES($1) ON CONFLICT DO NOTHING", uid)
}
func (a *Action) Pay(uid string, fish, gems int64) {
	a.Require(a.Exec("UPDATE players SET fish=fish-$2,gems=gems-$3 WHERE uid=$1 AND fish>=$2 AND gems>=$3", uid, fish, gems) == 1, "poor")
}
func (a *Action) Give(uid string, item int64) {
	a.Exec("INSERT INTO inventory VALUES($1,$2,1) ON CONFLICT(uid,item) DO UPDATE SET qty=inventory.qty+1", uid, item)
}
func (a *Action) Take(uid string, item int64) {
	a.Require(a.Exec("UPDATE inventory SET qty=qty-1 WHERE uid=$1 AND item=$2 AND qty>0", uid, item) > 0, "noitem")
}
func (a *Action) LockCat(id int64, owner string) (seed, rev int64) {
	var busy bool
	a.One("SELECT seed,revision,coalesce(away_until>now(),false) FROM cats WHERE id=$1 AND owner_id=$2 FOR UPDATE", id, owner)(&seed, &rev, &busy)
	a.Require(!busy && a.Int("SELECT count(*) FROM lots WHERE cat=$1 AND NOT closed", id) == 0 && a.Int("SELECT count(*) FROM trips_out WHERE $1=ANY(team) AND NOT claimed", id) == 0, "locked")
	return
}
func (a *Action) Transfer(cat int64, owner string) {
	a.Exec("UPDATE cats SET owner_id=$2,revision=revision+1,hat=0 WHERE id=$1", cat, owner)
	a.Exec("DELETE FROM offers WHERE a=$1 OR b=$1", cat)
}
func (a *Action) List(key string, lines []string) Result {
	if len(lines) == 0 {
		return a.Note("blank")
	}
	return Msg(a.T[key], strings.Join(lines, "\n"))
}
func (a *Action) Feed(kind int, ref, amount int64) {
	a.Exec("INSERT INTO feed(kind,ref,amount) VALUES($1,$2,$3)", kind, ref, amount)
}

// Each action is one transaction. A failed requirement or SQL operation aborts all writes.
func Run(q Request, args map[string]string, fn func(*Action) Result) (m Result, err error) {
	tx, e := q.DB.Begin(q)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(context.Background())
	defer func() {
		switch v := recover().(type) {
		case nil:
		case rejected:
			m = v.msg
			err = nil
		case dbFailure:
			err = v.err
			if errors.Is(err, pgx.ErrNoRows) {
				m = q.Note("unavailable")
				err = nil
			}
		default:
			panic(v)
		}
	}()
	a := &Action{q, tx, args}
	a.Player(q.User)
	m = fn(a)
	return m, tx.Commit(q)
}
func (c Command) Handler(q Request) (Result, error) {
	if q.Args != nil {
		return Run(q, q.Args, c.Run)
	}
	args := map[string]string{}
	if q.Event.Type == d.InteractionApplicationCommand {
		for _, op := range q.Event.ApplicationCommandData().Options {
			switch op.Type {
			case d.ApplicationCommandOptionInteger:
				args[op.Name] = fmt.Sprint(op.IntValue())
			case d.ApplicationCommandOptionUser, d.ApplicationCommandOptionString:
				value, ok := op.Value.(string)
				if !ok || value == "" {
					return q.Note("invalid"), nil
				}
				args[op.Name] = value
			default:
				return q.Note("invalid"), nil
			}
		}
	}
	return Run(q, args, c.Run)
}
func (c Command) Fields(b *Bot) []*d.ApplicationCommandOption {
	var out []*d.ApplicationCommandOption
	for _, s := range strings.Fields(c.Options) {
		k := strings.TrimSuffix(s, "?")
		typ := d.ApplicationCommandOptionInteger
		if k == "user" {
			typ = d.ApplicationCommandOptionUser
		}
		op := &d.ApplicationCommandOption{Name: k, Description: b.EN["arg."+k], DescriptionLocalizations: map[d.Locale]string{d.Russian: b.RU["arg."+k]}, Type: typ, Required: s == k}
		if typ == d.ApplicationCommandOptionInteger {
			minVal := 1.0
			op.MinValue = &minVal
			op.MaxValue = 1e12
			if choices := b.EN["pick."+k]; choices != "" {
				op.MinValue = nil
				op.MaxValue = 0
				for i, label := range strings.Split(choices, "|") {
					op.Choices = append(op.Choices, &d.ApplicationCommandOptionChoice{Name: label, Value: i + 1, NameLocalizations: map[d.Locale]string{d.Russian: b.RU.At("pick."+k, i)}})
				}
			}
		}
		out = append(out, op)
	}
	return out
}
