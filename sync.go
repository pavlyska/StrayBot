package main

import (
	d "github.com/bwmarrin/discordgo"
	"log"
)

// Only bulk-sync a scope that contains no other application commands.
func syncCommands(s *d.Session, app, guild string, want []*d.ApplicationCommand) error {
	known := map[string]bool{}
	for _, c := range want {
		known[c.Name] = true
	}
	existing, err := s.ApplicationCommands(app, guild)
	bulk := err == nil
	for _, c := range existing {
		if !known[c.Name] || c.Type != d.ChatApplicationCommand {
			bulk = false
		}
	}
	if bulk {
		if _, err = s.ApplicationCommandBulkOverwrite(app, guild, want); err == nil {
			log.Printf("Registered %d commands", len(want))
			return nil
		}
	}
	for i, c := range want {
		if _, err = s.ApplicationCommandCreate(app, guild, c); err != nil {
			return err
		}
		if (i+1)%10 == 0 {
			log.Printf("Registered %d/%d commands", i+1, len(want))
		}
	}
	return nil
}
