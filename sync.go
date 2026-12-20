package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"time"

	d "github.com/bwmarrin/discordgo"
	"github.com/redis/go-redis/v9"
)

type commandAPI interface {
	ApplicationCommands(string, string, ...d.RequestOption) ([]*d.ApplicationCommand, error)
	ApplicationCommandBulkOverwrite(string, string, []*d.ApplicationCommand, ...d.RequestOption) ([]*d.ApplicationCommand, error)
	ApplicationCommandCreate(string, string, *d.ApplicationCommand, ...d.RequestOption) (*d.ApplicationCommand, error)
}

func syncCommands(ctx context.Context, s commandAPI, r *redis.Client, app, guild string, want []*d.ApplicationCommand) error {
	if err := syncScope(ctx, s, r, app, "", want); err != nil {
		return fmt.Errorf("global command sync: %w", err)
	}
	if guild != "" {
		if err := syncScope(ctx, s, r, app, guild, want); err != nil {
			log.Printf("Legacy guild %s command sync failed: %v", guild, err)
		}
	}
	return nil
}

func syncScope(ctx context.Context, s commandAPI, r *redis.Client, app, guild string, want []*d.ApplicationCommand) error {
	payload, err := json.Marshal(want)
	if err != nil {
		return err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	scope := "global"
	if guild != "" {
		scope = "guild:" + guild
	}
	key := "stray:commands:" + app + ":" + scope
	lock, token := key+":lock", rand.Text()
	ok, err := r.SetNX(ctx, lock, token, 5*time.Minute).Result()
	if err != nil {
		return err
	}
	if !ok {
		log.Printf("Command sync already running for %s", scope)
		return nil
	}
	defer func() {
		release, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := r.Eval(release, "if redis.call('get',KEYS[1]) == ARGV[1] then return redis.call('del',KEYS[1]) end return 0", []string{lock}, token).Err(); err != nil {
			log.Printf("Command sync unlock: %v", err)
		}
	}()
	if cached, err := r.Get(ctx, key).Result(); err == nil && cached == hash {
		log.Printf("Commands unchanged for %s", scope)
		return nil
	}
	request, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	if err := registerCommands(request, s, app, guild, want); err != nil {
		return err
	}
	log.Printf("Command sync complete for %s", scope)
	return r.Set(ctx, key, hash, 24*time.Hour).Err()
}

// Register globally. Only refresh existing local overrides from older releases.
func registerCommands(ctx context.Context, s commandAPI, app, guild string, want []*d.ApplicationCommand) error {
	known := map[string]bool{}
	for _, c := range want {
		known[c.Name] = true
	}
	existing, err := s.ApplicationCommands(app, guild, d.WithContext(ctx))
	if err != nil {
		return err
	}
	bulk := true
	local := map[string]bool{}
	for _, c := range existing {
		if !known[c.Name] || c.Type != d.ChatApplicationCommand {
			bulk = false
		} else {
			local[c.Name] = true
		}
	}
	if guild != "" {
		var overrides []*d.ApplicationCommand
		for _, c := range want {
			if local[c.Name] {
				overrides = append(overrides, c)
			}
		}
		if len(overrides) == 0 {
			return nil
		}
		want = overrides
	}
	if bulk {
		_, err = s.ApplicationCommandBulkOverwrite(app, guild, want, d.WithContext(ctx))
		return err
	}
	for _, c := range want {
		if _, err = s.ApplicationCommandCreate(app, guild, c, d.WithContext(ctx)); err != nil {
			return err
		}
	}
	return nil
}
