package game

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"github.com/redis/go-redis/v9"
	"stray/internal/art"
	"stray/internal/icons"
	"strconv"
	"strings"
	"time"
)

// A draft belongs to one player in one guild. Each rendered step is single-use.
type draft struct {
	Action  string
	Args    map[string]string
	Labels  map[string]string
	Page    int
	Allowed map[string]string
}

var steps = map[string]string{
	"admin": "grant item cat rank quantity",
	"buy":   "item", "equip": "cat item", "decorate": "item", "like": "user",
	"sell": "asset cat item auction price", "purchase": "lot", "bid": "lot price", "cancel": "lot", "star": "lot",
	"inspect": "cat", "trade": "user cat other", "breed": "user cat other", "accept": "offer", "decline": "offer",
	"donate": "price", "vote": "cat", "legend": "number", "expedition": "zone cat second third", "friends": "cat",
	"postcard": "cat card", "capsule": "card", "home": "user", "profile": "user",
}

func confirmation(k string) bool {
	if k == "admin" {
		return true
	}
	return strings.Contains(" stop buy equip decorate sell purchase bid cancel trade breed accept decline donate expedition capsule legend postcard ", " "+k+" ")
}
func newDraft(k string) *draft {
	return &draft{Action: k, Args: map[string]string{}, Labels: map[string]string{}}
}
func (f *draft) next() string {
	for _, k := range strings.Fields(steps[f.Action]) {
		if _, ok := f.Args[k]; ok {
			continue
		}
		if f.Action == "admin" {
			kind := f.Args["grant"]
			if (k == "item" && kind != "1") || ((k == "cat" || k == "rank") && kind != "2") || (k == "quantity" && kind == "2") {
				continue
			}
		}
		if f.Action == "sell" && (k == "cat" && f.Args["asset"] == "item" || k == "item" && f.Args["asset"] == "cat") {
			continue
		}
		if k == "third" && f.Args["second"] == "" {
			continue
		}
		return k
	}
	return ""
}
func (f *draft) summary(t Text) string {
	var lines []string
	for _, k := range strings.Fields(steps[f.Action]) {
		if label := f.Labels[k]; label != "" {
			lines = append(lines, t["field."+k]+"   **"+label+"**")
		}
	}
	return strings.Join(lines, "\n")
}
func (q Request) draftKey(id string) string { return "stray:ui:" + q.Guild + ":" + q.User + ":" + id }
func (q Request) save(f *draft) (string, error) {
	id := rand.Text()
	data, e := json.Marshal(f)
	if e != nil {
		return "", e
	}
	return id, q.R.Set(q, q.draftKey(id), data, 15*time.Minute).Err()
}
func (q Request) take(id string) (*draft, error) {
	data, e := q.R.GetDel(q, q.draftKey(id)).Bytes()
	if e != nil {
		return nil, e
	}
	f := new(draft)
	return f, json.Unmarshal(data, f)
}
func modal(t Text, id string) *d.InteractionResponse {
	required := true
	return &d.InteractionResponse{Type: d.InteractionResponseModal, Data: &d.InteractionResponseData{
		CustomID: "amount:" + id, Title: t["ui.amount"], Components: []d.MessageComponent{d.Label{Label: t["field.price"], Description: t["ui.number"], Component: d.TextInput{Style: d.TextInputShort, CustomID: "fish", Placeholder: "150", Required: &required, MinLength: 1, MaxLength: 13}}}}}
}
func amount(data d.ModalSubmitInteractionData) string {
	for _, c := range data.Components {
		if l, ok := c.(*d.Label); ok {
			if x, ok := l.Component.(*d.TextInput); ok && x.CustomID == "fish" {
				return strings.TrimSpace(x.Value)
			}
		}
	}
	return ""
}
func (q Request) choices(f *draft, k string) ([]d.SelectMenuOption, error) {
	var out []d.SelectMenuOption
	t := q.T
	if k == "asset" {
		return []d.SelectMenuOption{opt("cat", t["field.cat"]), opt("item", t["field.item"])}, nil
	}
	if k == "user" || k == "price" || k == "quantity" || k == "" {
		return nil, nil
	}
	if k == "item" && f.Action != "buy" && f.Action != "admin" {
		rows, e := q.DB.Query(q, "SELECT item,qty FROM inventory WHERE uid=$1 AND qty>0 ORDER BY item", q.User)
		if e != nil {
			return nil, e
		}
		defer rows.Close()
		for rows.Next() {
			var n, qty int
			if e = rows.Scan(&n, &qty); e != nil {
				return nil, e
			}
			if f.Action == "equip" && n > 4 || f.Action == "decorate" && n <= 4 {
				continue
			}
			o := opt(strconv.Itoa(n), strings.Split(t.At("pick.item", n-1), " · ")[0])
			o.Description = fmt.Sprintf("× %d", qty)
			out = append(out, o)
		}
		return out, rows.Err()
	}
	list := t["pick."+k]
	if k == "rank" {
		list = t["ranks"]
	}
	if list != "" {
		for i, label := range strings.Split(list, "|") {
			if k == "item" && f.Action == "admin" {
				label = strings.Split(label, " · ")[0]
			}
			out = append(out, opt(strconv.Itoa(i+1), label))
		}
		return out, nil
	}
	if k == "lot" || k == "offer" {
		sql := `SELECT id,kind,a,b,sender,recipient FROM offers WHERE ends>now() AND (recipient=$1 OR (sender=$1 AND $2='decline')) ORDER BY id DESC LIMIT 26 OFFSET $3`
		if k == "lot" {
			sql = `SELECT id,CASE WHEN auction THEN 'bid' ELSE 'purchase' END,coalesce(cat,0),price,seller,coalesce(item,0)::text FROM lots WHERE NOT closed AND ends>now() AND
 ($2='star' OR ($2='cancel' AND seller=$1 AND bidder IS NULL) OR ($2='purchase' AND NOT auction AND seller<>$1) OR ($2='bid' AND auction AND seller<>$1)) ORDER BY id DESC LIMIT 26 OFFSET $3`
		}
		rows, e := q.DB.Query(q, sql, q.User, f.Action, f.Page*25)
		if e != nil {
			return nil, e
		}
		defer rows.Close()
		for rows.Next() {
			var id, x, y int64
			var kind, from, to string
			if e = rows.Scan(&id, &kind, &x, &y, &from, &to); e != nil {
				return nil, e
			}
			label := fmt.Sprintf("№%d · %s · #%d ⇄ #%d", id, t["ui."+kind], x, y)
			emoji := icons.Component(actionIcons[kind])
			if k == "lot" {
				asset := fmt.Sprintf("#%d", x)
				emoji = icons.Component("paw")
				if x == 0 {
					n, _ := strconv.Atoi(to)
					asset, emoji = icons.Label(strings.Split(t.At("pick.item", n-1), " · ")[0], "box")
				}
				label = fmt.Sprintf("№%d · %s · %d 🐟", id, asset, y)
			}
			o := opt(fmt.Sprint(id), label)
			o.Emoji = emoji
			o.Description = t["ui.from"] + " " + from
			out = append(out, o)
		}
		return out, rows.Err()
	}
	owner := q.User
	if k == "other" && f.Args["user"] != "" {
		owner = f.Args["user"]
	}
	excluded := []int64{0}
	for _, key := range []string{"cat", "second"} {
		if n, e := strconv.ParseInt(f.Args[key], 10, 64); e == nil {
			excluded = append(excluded, n)
		}
	}
	rows, e := q.DB.Query(q, SelectCat+`WHERE owner_id IS NOT NULL AND NOT(id=ANY($1)) AND
 CASE WHEN $2='postcard' THEN origin<>$3 AND away_until>now() AND owner_id<>$4
 WHEN $2='vote' THEN guild=$3 WHEN $2='inspect' THEN true ELSE owner_id=$4 END
 ORDER BY id DESC LIMIT 26 OFFSET $5`, excluded, f.Action, q.Guild, owner, f.Page*25)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		c, e := Read(rows)
		if e != nil {
			return nil, e
		}
		o := opt(fmt.Sprint(c.ID), c.Title(t))
		o.Emoji = icons.Component("paw")
		o.Description = t.At("ranks", art.Genes(c.Seed).Rank) + fmt.Sprintf("    ♥ %d", c.Pets)
		out = append(out, o)
	}
	return out, rows.Err()
}
func (q Request) show(f *draft) (Result, error) {
	if f.Action == "stop" && !admin(q) {
		return q.Note("denied"), nil
	}
	if f.Action == "admin" && q.User != OwnerID {
		return q.Note("ownerOnly"), nil
	}
	t := q.T
	k := f.next()
	opts, e := q.choices(f, k)
	if e != nil {
		return nil, e
	}
	more := len(opts) > 25
	if more {
		opts = opts[:25]
	}
	f.Allowed = map[string]string{}
	for _, o := range opts {
		f.Allowed[o.Value] = o.Label
	}
	id, e := q.save(f)
	if e != nil {
		return nil, e
	}
	body := t["cmd."+f.Action]
	if s := f.summary(t); s != "" {
		body += "\n\n" + s
	}
	var controls []d.MessageComponent
	m := Msg(t["ui."+f.Action], body)
	switch k {
	case "":
		body += "\n\n" + t["ui.review"]
		style := d.SuccessButton
		if f.Action == "decline" || f.Action == "stop" || f.Action == "cancel" {
			style = d.DangerButton
		}
		controls = append(controls, button("confirm:"+id, t["ui.confirm"], style))
	case "price":
		controls = append(controls, button("form:"+id, t["ui.amount"], d.PrimaryButton))
	case "quantity":
		controls = append(controls, button("quantity:"+id, t["ui.quantity"], d.PrimaryButton))
	case "user":
		m.Components = append(m.Components, row(d.SelectMenu{MenuType: d.UserSelectMenu, Placeholder: t["field.user"], CustomID: "pick:" + id, MaxValues: 1}))
		if f.Action == "breed" {
			controls = append(controls, button("skip:"+id, t["ui.mine"], d.PrimaryButton))
		}
	default:
		if len(opts) > 0 {
			m.Components = append(m.Components, picker("pick:"+id, t["field."+k], opts))
		} else {
			body += "\n\n" + t["ui.empty"]
		}
		if f.Page > 0 {
			controls = append(controls, button("prev:"+id, "◀", d.SecondaryButton))
		}
		if more {
			controls = append(controls, button("more:"+id, "▶", d.SecondaryButton))
		}
		if k == "second" || k == "third" || k == "auction" {
			label := t["ui.skip"]
			if k == "auction" {
				label = t["ui.fixed"]
			}
			controls = append(controls, button("skip:"+id, label, d.PrimaryButton))
		}
	}
	m.Embeds[0].Description = body
	if len(f.Args) > 0 {
		controls = append(controls, button("open:"+f.Action, t["ui.reset"], d.SecondaryButton))
	}
	if f.Action == "admin" {
		controls = append(controls, button("open:menu", t["ui.menu"], d.SecondaryButton))
	} else {
		controls = append(controls, button(fmt.Sprintf("tab:%d", group(f.Action)), t["ui.menu"], d.SecondaryButton))
	}
	m.Components = append(m.Components, row(controls...))
	return m, nil
}
func (q *Request) advance(op, id, value string) (Result, error) {
	f, e := q.take(id)
	if errors.Is(e, redis.Nil) {
		return q.Note("ui.stale"), nil
	}
	if e != nil {
		return nil, e
	}
	q.Action = f.Action
	if f.Action == "setup" {
		return q.Note("ui.stale"), nil
	}
	if f.Action == "stop" && !admin(*q) {
		return q.Note("denied"), nil
	}
	if f.Action == "admin" && q.User != OwnerID {
		return q.Note("ownerOnly"), nil
	}
	k := f.next()
	switch op {
	case "prev", "more":
		if op == "prev" {
			f.Page = max(0, f.Page-1)
		} else {
			f.Page++
		}
		return q.show(f)
	case "confirm":
		if k != "" || !confirmation(q.Action) {
			return q.Note("invalid"), nil
		}
	case "amount":
		n, err := strconv.ParseInt(value, 10, 64)
		if k == "quantity" && f.Action == "admin" {
			if err != nil || n < 1 || n > GrantLimit(f.Args["grant"]) {
				m, e := q.show(f)
				if e == nil {
					m.Embeds[0].Description += "\n\n" + q.T.F("grantRange", GrantLimit(f.Args["grant"]))
				}
				return m, e
			}
			f.Args[k] = fmt.Sprint(n)
			f.Labels[k] = fmt.Sprint(n)
			break
		}
		if k != "price" || err != nil || n < 1 || n > 1e12 || f.Action == "donate" && n > 100000 {
			return q.show(f)
		}
		f.Args[k] = fmt.Sprint(n)
		f.Labels[k] = fmt.Sprint(n) + " 🐟"
	case "skip":
		if k != "auction" && k != "second" && k != "third" && !(k == "user" && q.Action == "breed") {
			return q.Note("invalid"), nil
		}
		f.Args[k] = ""
		if k == "auction" {
			f.Labels[k] = q.T["ui.fixed"]
		}
	case "pick":
		if k == "user" {
			if _, e := strconv.ParseUint(value, 10, 64); e != nil {
				return q.Note("invalid"), nil
			}
			f.Labels[k] = "<@" + value + ">"
		} else {
			label, ok := f.Allowed[value]
			if !ok {
				return q.Note("invalid"), nil
			}
			f.Labels[k] = label
		}
		f.Args[k] = value
	default:
		return q.Note("invalid"), nil
	}
	f.Page = 0
	if f.next() != "" || confirmation(f.Action) && op != "confirm" {
		return q.show(f)
	}
	q.Args = f.Args
	return nil, nil
}
