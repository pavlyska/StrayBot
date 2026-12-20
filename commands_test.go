package main

import (
	d "github.com/bwmarrin/discordgo"
	"testing"
	"unicode/utf8"
)

func TestCommandDescriptionsAndRoles(t *testing.T) {
	b := texts(t)
	names := []string{"help", "menu", "setup", "stop", "sc", "scout", "cats", "guest", "top"}
	for _, c := range extra {
		names = append(names, c.Name)
	}
	for _, cmd := range commandDefinitions(b, names) {
		ru := (*cmd.DescriptionLocalizations)[d.Russian]
		if cmd.Description == "" || ru == "" || utf8.RuneCountInString(cmd.Description) > 100 || utf8.RuneCountInString(ru) > 100 {
			t.Error(cmd.Name, "bad description")
		}
		switch cmd.Name {
		case "admin", "setup", "stop", "sc":
			if cmd.DefaultMemberPermissions == nil || *cmd.DefaultMemberPermissions != d.PermissionAdministrator {
				t.Error(cmd.Name, "should be administrator-only")
			}
		default:
			if cmd.DefaultMemberPermissions != nil {
				t.Error(cmd.Name, "unexpected restriction")
			}
		}
	}
}
