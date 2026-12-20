package travel

import (
	"errors"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5"
	"stray/internal/game"
)

func Handle(q game.Request) (*d.MessageSend, error) {
	if q.Action == "guest" {
		c, e := game.Read(q.DB.QueryRow(q, game.SelectCat+"WHERE away_until>now() AND origin<>$1 AND owner_id<>$2 ORDER BY random() LIMIT 1", q.Guild, q.User))
		if errors.Is(e, pgx.ErrNoRows) {
			return q.Note("noguest"), nil
		}
		if e != nil {
			return nil, e
		}
		return c.Card(q.T, q.T.F("visitor", c.Pets, c.Until), game.Btn(q.T["pet"], "pet", c.ID)), nil
	}
	tag, e := q.DB.Exec(q, `WITH liked AS (
 INSERT INTO visits(cat,trip,guild,player)
 SELECT id,trips,$2,$3 FROM cats WHERE id=$1 AND away_until>now() AND origin<>$2 AND owner_id<>$3
 AND away_until-interval '1 hour'<=$4 ON CONFLICT DO NOTHING RETURNING cat)
 UPDATE cats SET pets=pets+1 FROM liked WHERE cats.id=liked.cat`, q.ID, q.Guild, q.User, q.Event.Message.Timestamp)
	if e != nil {
		return nil, e
	}
	if tag.RowsAffected() == 0 {
		return q.Note("already"), nil
	}
	return q.Note("thanks"), nil
}
