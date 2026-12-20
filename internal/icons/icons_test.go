package icons

import (
	"os"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	f, err := os.Open("../../emojis.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = parse(f); err != nil {
		t.Fatal(err)
	}
	old := custom
	defer func() { custom = old }()
	custom, err = parse(strings.NewReader("coin = stray_coin:123\nfish = <:stray_fish:456>\ngem =\n"))
	if err != nil {
		t.Fatal(err)
	}
	if Inline(Expand("{coin} {fish} {gem}")) != "<:stray_coin:123> <:stray_fish:456> 💎" {
		t.Fatal("inline rendering")
	}
	label, e := Label(Expand("{fish} Fish"), "")
	if label != "Fish" || e == nil || e.ID != "456" {
		t.Fatal(label, e)
	}
	if _, err = parse(strings.NewReader("coin = invalid")); err == nil {
		t.Fatal("accepted invalid mapping")
	}
}
