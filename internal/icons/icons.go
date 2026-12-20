// Package icons keeps Discord IDs separate from translations and artwork.
package icons

import (
	"bufio"
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

var Keys = strings.Fields("coin fish gem paw home market compass moon gear hat shades bow wings ocean sofa tank plant tree heart gift box shop book crown fire star search camera mail yes no yarn cup sun hammer swap scroll menu shelter tag")
var fallback = map[string]string{
	"rain":      "🌧",
	"snow":      "❄️",
	"storm":     "⛈",
	"fog":       "🌫",
	"meteor":    "🌠",
	"eclipse":   "🌑",
	"spring":    "🌱",
	"summer":    "🌻",
	"autumn":    "🍁",
	"spark":     "⚡",
	"ghost":     "👻",
	"galaxy":    "🌌",
	"pumpkin":   "🎃",
	"sakura":    "🌸",
	"melon":     "🍉",
	"detective": "🕵",
	"common":    "⚪",
	"uncommon":  "🟢",
	"rare":      "🔵",
	"epic":      "🟣",
	"legendary": "🟠",
	"mythic":    "💫",
	"coin":      "🪙",
	"fish":      "🐟",
	"gem":       "💎",
	"paw":       "🐾",
	"home":      "🏠",
	"market":    "⚖️",
	"compass":   "🧭",
	"moon":      "🌙",
	"gear":      "⚙️",
	"hat":       "🎩",
	"shades":    "🕶",
	"bow":       "🎀",
	"wings":     "👼",
	"ocean":     "🌊",
	"sofa":      "🛋",
	"tank":      "🐠",
	"plant":     "🪴",
	"tree":      "🎄",
	"heart":     "❤️",
	"gift":      "🎁",
	"box":       "📦",
	"shop":      "🛍",
	"book":      "📖",
	"crown":     "👑",
	"fire":      "🔥",
	"star":      "⭐",
	"search":    "🔍",
	"camera":    "📷",
	"mail":      "✉️",
	"yes":       "✅",
	"no":        "❌",
	"yarn":      "🧶",
	"cup":       "🏆",
	"sun":       "☀️",
	"hammer":    "🔨",
	"swap":      "🔄",
	"scroll":    "📜",
	"menu":      "☰",
	"shelter":   "🏡",
	"tag":       "🏷",
}

var custom = map[string]*d.ComponentEmoji{}
var format = regexp.MustCompile(`^([a-zA-Z0-9_]{2,32}):([1-9][0-9]{0,19})$`)

// Load once before starting the gateway.
func Load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	cfg, err := parse(f)
	if err == nil {
		custom = cfg
	}
	return err
}
func parse(r io.Reader) (map[string]*d.ComponentEmoji, error) {
	cfg := map[string]*d.ComponentEmoji{}
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if !ok || !slices.Contains(Keys, key) {
			return nil, fmt.Errorf("emojis.conf line %d: unknown key", n)
		}
		if val == "" {
			continue
		}
		if strings.HasPrefix(val, "<:") && strings.HasSuffix(val, ">") {
			val = val[2 : len(val)-1]
		}
		m := format.FindStringSubmatch(val)
		if m == nil {
			return nil, fmt.Errorf("emojis.conf line %d: expected name:id", n)
		}
		cfg[key] = &d.ComponentEmoji{Name: m[1], ID: m[2]}
	}
	return cfg, scanner.Err()
}

func Component(key string) *d.ComponentEmoji {
	if e := custom[key]; e != nil {
		return e
	}
	if s := fallback[key]; s != "" {
		return &d.ComponentEmoji{Name: s}
	}
	return nil
}
func Text(key string) string {
	if e := custom[key]; e != nil {
		return "<:" + e.Name + ":" + e.ID + ">"
	}
	return fallback[key]
}

// Keep plain Unicode in labels until we know whether Discord expects a
// separate emoji field (buttons/selects) or inline markup (text displays).
var placeholders = func() *strings.Replacer {
	var pairs []string
	for k, value := range fallback {
		pairs = append(pairs, "{"+k+"}", value)
	}
	return strings.NewReplacer(pairs...)
}()

func Expand(s string) string { return placeholders.Replace(s) }
func Inline(s string) string {
	for _, k := range Keys {
		if custom[k] != nil {
			s = strings.ReplaceAll(s, fallback[k], Text(k))
		}
	}
	return s
}
func Label(s, key string) (string, *d.ComponentEmoji) {
	for _, k := range Keys {
		if rest, ok := strings.CutPrefix(s, fallback[k]+" "); ok {
			return strings.TrimSpace(rest), Component(k)
		}
	}
	return s, Component(key)
}
