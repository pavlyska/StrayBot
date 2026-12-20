package game

import (
	"fmt"
	d "github.com/bwmarrin/discordgo"
	"strings"
)

const projectURL = "https://github.com/pavlyska/StrayBot"

func helpPage(q Request) Result {
	t := q.T
	lang := "en"
	if q.Event != nil && q.Event.Interaction != nil && strings.HasPrefix(string(q.Event.Locale), "ru") {
		lang = "ru"
	}
	docs := projectURL + "/blob/main/docs/" + lang + "/"
	link := func(label, url string) d.Button { return d.Button{Style: d.LinkButton, Label: label, URL: url} }
	m := Msg("Stray", t["guide"])
	banner(m, "town")
	controls := []d.MessageComponent{button("open:menu", t["ui.menu"], d.PrimaryButton)}
	if admin(q) {
		controls = append(controls, button("open:setup", t["ui.setup"], d.SecondaryButton))
	}
	if q.User == OwnerID {
		controls = append(controls, button("open:admin", t["ui.admin"], d.SecondaryButton))
		controls = append(controls, button("open:sc", t["ui.sc"], d.SecondaryButton))
	}
	if q.Event != nil && q.Event.Interaction != nil && q.Event.AppID != "" {
		invite := fmt.Sprintf("https://discord.com/oauth2/authorize?client_id=%s&scope=bot%%20applications.commands&permissions=%d", q.Event.AppID, encounterPermissions)
		controls = append(controls, link(t["help.invite"], invite))
	}
	m.Components = []d.MessageComponent{row(controls...),
		row(link(t["help.docs"], docs+"README.md"), link(t["help.play"], docs+"playing.md"), link(t["help.commands"], docs+"commands.md")),
		row(link("GitHub", projectURL), link(t["help.issues"], projectURL+"/issues"), link(t["help.license"], projectURL+"/blob/main/LICENSE"))}
	return m
}
