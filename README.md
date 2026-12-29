# Stray 🐾
[![GitWalls community votes](https://gitwalls.com/badge/pavlyska/StrayBot.svg)](https://gitwalls.com/pavlyska/StrayBot)

[![Rate this repo](https://gitwalls.com/s/banner/)](https://gitwalls.com/pavlyska/straybot)

[**English documentation**](docs/en/README.md) · [**Документация на русском**](docs/ru/README.md)

Stray is a self-hosted Discord game built with Go, PostgreSQL, and Redis. Follow a clue to adopt a pixel cat, furnish a room, trade with other players, and send your cats to visit other servers.

Stray — игра для Discord, которую можно запустить на своём сервере. Разгадывай подсказки, приручай пиксельных котов, обустраивай дом, торгуй и отправляй питомцев в гости на другие серверы.

![Stray pixel cats · Пиксельные коты Stray](gallery.png)

| English | Русский |
| --- | --- |
| [Start playing](docs/en/playing.md) | [Как играть](docs/ru/playing.md) |
| [All 52 commands](docs/en/commands.md) | [Все 52 команды](docs/ru/commands.md) |
| [Traits, rarity, and events](docs/en/mechanics.md) | [Характеры, редкость и события](docs/ru/mechanics.md) |
| [Install and troubleshoot](docs/en/hosting.md) | [Установка и диагностика](docs/ru/hosting.md) |
| [Deploy with Dokploy](docs/en/dokploy.md) | [Развёртывание в Dokploy](docs/ru/dokploy.md) |
| [Data and recovery](docs/en/data.md) | [Данные и восстановление](docs/ru/data.md) |
| [Architecture and development](docs/en/development.md) | [Архитектура и разработка](docs/ru/development.md) |
| [Testing and release checks](docs/en/testing.md) | [Тестирование и выпуск](docs/ru/testing.md) |

> Before running a fork, set your Discord user ID in [owner.go](internal/game/owner.go). This controls access to `/admin`.
>
> Перед запуском форка укажи свой Discord ID в [owner.go](internal/game/owner.go). От этого зависит доступ к `/admin`.

## License · Лицензия

[Stray Noncommercial License 1.0](LICENSE) permits free noncommercial use and modification. Monetization is prohibited. Listing any Stray-based bot on public bot monitoring sites, directories, rankings, or voting platforms requires prior written permission from the original copyright holder(s), including for free and renamed forks.

Можно бесплатно использовать и изменять Stray в некоммерческих целях. Монетизация запрещена. Любые версии бота, включая бесплатные и переименованные форки, можно размещать на публичных мониторингах, в каталогах, рейтингах и на площадках для голосования только с предварительного письменного разрешения правообладателя оригинала.
