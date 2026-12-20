package main

import (
	"context"
	d "github.com/bwmarrin/discordgo"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"log"
	"os"
	"os/signal"
	"stray/cogs/collection"
	"stray/cogs/hunt"
	"stray/cogs/market"
	"stray/cogs/travel"
	"stray/internal/game"
	"stray/internal/icons"
	"syscall"
	"time"
)

func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func env(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("Missing %s. See .env.example", k)
	}
	return v
}
func main() {
	_ = godotenv.Load()
	must(icons.Load("emojis.conf"))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	token := env("DISCORD_TOKEN")
	b := new(game.Bot)
	var e error
	b.EN, e = game.Load("lang/EN-en.json")
	must(e)
	b.RU, e = game.Load("lang/RU-ru.json")
	must(e)
	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	b.DB, e = pgxpool.New(startup, env("DATABASE_URL"))
	if e != nil {
		log.Fatal("Check DATABASE_URL")
	}
	defer b.DB.Close()
	_, e = b.DB.Exec(startup, game.Schema)
	must(e)
	opts, e := redis.ParseURL(env("REDIS_URL"))
	if e != nil {
		log.Fatal("Check REDIS_URL")
	}
	b.R = redis.NewClient(opts)
	defer b.R.Close()
	must(b.R.Ping(startup).Err())
	b.S, e = d.New("Bot " + token)
	must(e)
	b.S.Identify.Intents = d.IntentsGuilds
	routes := map[string]game.Handler{"setup": hunt.Handle, "stop": hunt.Handle, "scout": hunt.Handle, "try0": hunt.Handle, "try1": hunt.Handle, "try2": hunt.Handle, "help": collection.Handle, "cats": collection.Handle, "cat": collection.Handle, "page": collection.Handle, "hat": collection.Handle, "go": collection.Handle, "top": collection.Top, "guest": travel.Handle, "pet": travel.Handle}
	names := []string{"help", "setup", "stop", "scout", "cats", "guest", "top", "sc"}

	for _, c := range extra {
		routes[c.Name] = c.Handler
		names = append(names, c.Name)
	}
	b.S.AddHandler(b.Router(routes))
	must(b.S.Open())
	defer b.S.Close()
	dm := false
	admin := int64(d.PermissionManageServer)
	administrator := int64(d.PermissionAdministrator)
	var desired []*d.ApplicationCommand
	for _, name := range names {
		cmd := &d.ApplicationCommand{Name: name, Description: b.EN["cmd."+name], DescriptionLocalizations: &map[d.Locale]string{d.Russian: b.RU["cmd."+name]}, DMPermission: &dm}

		if name == "setup" || name == "stop" {
			cmd.DefaultMemberPermissions = &admin
		}
		if name == "sc" {
			cmd.DefaultMemberPermissions = &administrator
		}
		desired = append(desired, cmd)
	}
	must(syncCommands(ctx, b.S, b.R, b.S.State.User.ID, os.Getenv("DISCORD_GUILD_ID"), desired))
	log.Println("Stray online")
	go market.Settle(ctx, b)
	hunt.Run(ctx, b)
}
