package game

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/alicebob/miniredis/v2"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func uiFixture(t *testing.T) Request {
	r := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: r.Addr()})
	t.Cleanup(func() { client.Close() })
	b := &Bot{R: client}
	var e error
	b.RU, e = Load("../../lang/RU-ru.json")
	if e != nil {
		t.Fatal(e)
	}
	b.EN, e = Load("../../lang/EN-en.json")
	if e != nil {
		t.Fatal(e)
	}
	return Request{Context: context.Background(), Bot: b, T: b.RU, User: "42", Guild: "123", Event: &d.InteractionCreate{Interaction: &d.Interaction{Member: &d.Member{Permissions: d.PermissionAdministrator}}}}
}
func TestPanels(t *testing.T) {
	q := uiFixture(t)
	for _, lang := range []Text{q.RU, q.EN} {
		q.T = lang
		all := map[string]bool{}
		for i, s := range sections {
			for _, k := range strings.Fields(s.actions) {
				if lang["ui."+k] == "" || lang["cmd."+k] == "" || all[k] {
					t.Error(k)
				}
				all[k] = true
			}
			m := Panel(lang, "help", hub(q, i))
			b, e := json.Marshal(edit(m))
			if e != nil || strings.Contains(string(b), "\"embeds\"") || !strings.Contains(string(b), "\"flags\":32768") {
				t.Fatal(e, string(b))
			}
			var msg d.Message
			if e = json.Unmarshal(b, &msg); e != nil {
				t.Fatal(e)
			}
			c := msg.Components[0].(*d.Container)
			if len(c.Components) < 6 {
				t.Fatal(i)
			}
		}
		if len(all) != 48 {
			t.Fatal(len(all))
		}
	}
}
func TestMenuBanners(t *testing.T) {
	q := uiFixture(t)
	check := func(m Result, name string) {
		t.Helper()
		if len(m.Files) != 1 || m.Files[0].Name != name+".png" {
			t.Fatalf("missing banner for %s", name)
		}
		gallery := m.Components[0].(d.Container).Components[1].(d.MediaGallery)
		if gallery.Items[0].Media.URL != "attachment://"+m.Files[0].Name {
			t.Fatal(name)
		}
		cfg, err := png.DecodeConfig(m.Files[0].Reader)
		if err != nil || cfg.Width != 840 || cfg.Height != 460 {
			t.Fatalf("%s: %v %v", name, cfg, err)
		}
	}
	for i, s := range sections {
		check(Panel(q.T, "help", hub(q, i)), s.banner)
		for _, action := range strings.Fields(s.actions) {
			switch action {
			case "scout", "guest":
				continue // Public encounters have their own artwork.
			}
			check(Panel(q.T, action, Msg("title", "body", button("id", "ok", d.PrimaryButton))), action)
		}
	}
	card := Cat{Seed: 12}.Card(q.T, "body", button("id", "ok", d.PrimaryButton))
	if Panel(q.T, "inspect", card).Files[0].Name != "cat.png" {
		t.Fatal("replaced a player's cat")
	}
}

func TestModal(t *testing.T) {
	q := uiFixture(t)
	data, e := json.Marshal(modal(q.T, "abc"))
	if e != nil || !strings.Contains(string(data), "\"type\":18") {
		t.Fatal(string(data))
	}
	var i d.Interaction
	e = json.Unmarshal([]byte(`{"type":5,"data":{"custom_id":"amount:abc","components":[{"type":18,"component":{"type":4,"custom_id":"fish","value":"320"}}]}}`), &i)
	if e != nil {
		t.Fatal(e)
	}
	op, id, v := splitEvent(&d.InteractionCreate{Interaction: &i})
	if op != "amount" || id != "abc" || v != "320" {
		t.Fatal(op, id, v)
	}
}
func key(m Result) string {
	c := m.Components[0].(d.ActionsRow).Components[0]
	var id string
	switch x := c.(type) {
	case d.SelectMenu:
		id = x.CustomID
	case d.Button:
		id = x.CustomID
	}
	return strings.Split(id, ":")[1]
}
func TestDrafts(t *testing.T) {
	q := uiFixture(t)
	blocked, e := q.show(newDraft("admin"))
	if e != nil || blocked.Embeds[0].Description != q.T["ownerOnly"] {
		t.Fatal("server admin must not gain owner access")
	}
	owner := q
	owner.User = OwnerID
	panel, e := owner.show(newDraft("admin"))
	if e != nil {
		t.Fatal(e)
	}
	panel, e = owner.advance("pick", key(panel), "1")
	if e != nil {
		t.Fatal(e)
	}
	panel, e = owner.advance("pick", key(panel), "10")
	if e != nil {
		t.Fatal(e)
	}
	panel, e = owner.advance("amount", key(panel), "20")
	if e != nil {
		t.Fatal(e)
	}
	confirmID := key(panel)
	if _, e = q.take(confirmID); e == nil {
		t.Fatal("owner draft exposed")
	}
	panel, e = owner.advance("confirm", confirmID, "")
	if e != nil || panel != nil || owner.Args["item"] != "10" || owner.Args["quantity"] != "20" {
		t.Fatal(e, owner.Args)
	}
	if _, e = owner.take(confirmID); e == nil {
		t.Fatal("owner action replay")
	}
	m, e := q.show(newDraft("buy"))
	if e != nil {
		t.Fatal(e)
	}
	id := key(m)
	other := q
	other.User = "43"
	if _, e = other.take(id); e == nil {
		t.Fatal("draft exposed")
	}
	m, e = q.advance("pick", id, "3")
	if e != nil {
		t.Fatal(e)
	}
	id = key(m)
	m, e = q.advance("confirm", id, "")
	if e != nil || m != nil || q.Args["item"] != "3" {
		t.Fatal(e)
	}
	if _, e = q.take(id); e == nil {
		t.Fatal("replay")
	}
	m, e = q.show(newDraft("donate"))
	if e != nil {
		t.Fatal(e)
	}
	m, e = q.advance("amount", key(m), "500")
	if e != nil {
		t.Fatal(e)
	}
	m, e = q.advance("confirm", key(m), "")
	if e != nil || m != nil || q.Args["price"] != "500" {
		t.Fatal(e)
	}
}
func TestMenusDB(t *testing.T) {
	url := os.Getenv("STRAY_TEST_DB")
	if url == "" {
		t.Skip("test DB required")
	}
	q := uiFixture(t)
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		t.Fatal(e)
	}
	schema := fmt.Sprintf("ui_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, e := pgxpool.NewWithConfig(q, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	q.DB = db
	exec := func(sql string) {
		t.Helper()
		if _, e = db.Exec(q, sql); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE SCHEMA " + schema)
	defer exec("DROP SCHEMA " + schema + " CASCADE")
	exec(Schema)
	exec(`INSERT INTO cats(seed,guild,owner_id) SELECT n,'123','42' FROM generate_series(1,29)n;
 INSERT INTO cats(seed,guild,owner_id,origin,away_until) VALUES(50,'333','43','333',now()+interval '1 hour');
 INSERT INTO inventory VALUES('42',1,1),('42',6,1);
 INSERT INTO lots(seller,cat,price,auction,ends) VALUES('43',30,250,false,now()+interval '1 hour'),('43',29,50,true,now()+interval '1 hour'),('42',28,20,false,now()+interval '1 hour');
 INSERT INTO offers(kind,sender,recipient,a,b,ra,rb,guild) VALUES('trade','43','42',30,1,0,0,'123')`)
	for command := range steps {
		f := newDraft(command)
		for k := f.next(); k != ""; k = f.next() {
			opts, e := q.choices(f, k)
			if e != nil {
				t.Fatal(command, k, e)
			}
			if k == "user" {
				f.Args[k] = "43"
			} else if k == "price" || k == "quantity" {
				f.Args[k] = "200"
			} else {
				if len(opts) == 0 {
					t.Fatal(command, k)
				}
				f.Args[k] = opts[0].Value
			}
		}
	}
	m, e := q.show(newDraft("equip"))
	if e != nil {
		t.Fatal(e)
	}
	m, e = q.advance("more", key(m), "")
	if e != nil {
		t.Fatal(e)
	}
	if len(m.Components[0].(d.ActionsRow).Components[0].(d.SelectMenu).Options) != 4 {
		t.Fatal("pagination")
	}
}
