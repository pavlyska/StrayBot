package main

import (
	"stray/cogs/admin"
	"stray/cogs/economy"
	"stray/cogs/market"
	"stray/cogs/world"
	"stray/internal/game"
)

var extra = []game.Command{
	{Name: "admin", Run: admin.Handle},
	{Name: "profile", Options: "user?", Run: economy.Handle},
	{Name: "daily", Options: "", Run: economy.Handle},
	{Name: "shop", Options: "", Run: economy.Handle},
	{Name: "buy", Options: "item", Run: economy.Handle},
	{Name: "inventory", Options: "", Run: economy.Handle},
	{Name: "equip", Options: "cat item", Run: economy.Handle},
	{Name: "home", Options: "user?", Run: economy.Handle},
	{Name: "decorate", Options: "item", Run: economy.Handle},
	{Name: "like", Options: "user", Run: economy.Handle},
	{Name: "achievements", Options: "", Run: economy.Handle},
	{Name: "dex", Options: "", Run: economy.Handle},
	{Name: "quests", Options: "", Run: economy.Handle},
	{Name: "sell", Options: "price cat? item? auction?", Run: market.Handle},
	{Name: "market", Options: "page?", Run: market.Handle},
	{Name: "purchase", Options: "lot", Run: market.Handle},
	{Name: "bid", Options: "lot price", Run: market.Handle},
	{Name: "cancel", Options: "lot", Run: market.Handle},
	{Name: "star", Options: "lot", Run: market.Handle},
	{Name: "favorites", Options: "", Run: market.Handle},
	{Name: "history", Options: "", Run: market.Handle},
	{Name: "inspect", Options: "cat", Run: market.Handle},
	{Name: "trade", Options: "user cat other", Run: market.Handle},
	{Name: "breed", Options: "cat other user?", Run: market.Handle},
	{Name: "offers", Options: "", Run: market.Handle},
	{Name: "accept", Options: "offer", Run: market.Handle},
	{Name: "decline", Options: "offer", Run: market.Handle},
	{Name: "weather", Options: "", Run: world.Handle},
	{Name: "shelter", Options: "", Run: world.Handle},
	{Name: "donate", Options: "price", Run: world.Handle},
	{Name: "vote", Options: "cat", Run: world.Handle},
	{Name: "king", Options: "", Run: world.Handle},
	{Name: "rescue", Options: "", Run: world.Handle},
	{Name: "news", Options: "", Run: world.Handle},
	{Name: "legend", Options: "number", Run: world.Handle},
	{Name: "legends", Options: "", Run: world.Handle},
	{Name: "expedition", Options: "zone cat second? third?", Run: world.Handle},
	{Name: "return", Options: "", Run: world.Handle},
	{Name: "album", Options: "page?", Run: world.Handle},
	{Name: "friends", Options: "cat", Run: world.Handle},
	{Name: "postcard", Options: "cat card", Run: world.Handle},
	{Name: "mail", Options: "", Run: world.Handle},
	{Name: "capsule", Options: "card", Run: world.Handle},
}
