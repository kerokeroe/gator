# Gator
![CI](https://github.com/kerokeroe/gator/actions/workflows/ci.yml/badge.svg)

Gator is an RSS feed aggregator CLI. It fetches RSS feeds from the internet and stores the posts in a Postgres database, so you can read all your favourite blogs from the terminal.

## Requirements

- [Go](https://go.dev/doc/install) 1.27+
- [Docker](https://docs.docker.com/get-docker/), to run Postgres
- [Goose](https://github.com/pressly/goose), for the database migrations

## Installation

To install this wonderful program, run:

```
go install github.com/kerokeroe/gator@latest
```

## Setup

1. Clone the repo and start Postgres in Docker:

```
git clone https://github.com/kerokeroe/gator.git
cd gator
docker compose up -d
```

This starts Postgres on port 5433 (so it doesn't clash with a Postgres you might already have on 5432), with user, password and database all set to `gator`.

2. Create the tables:

```
cd sql/schema
goose postgres "postgres://gator:gator@localhost:5433/gator?sslmode=disable" up
```

3. Create `~/.gatorconfig.json` (note the dot, it's a hidden file):

```json
{
  "db_url": "postgres://gator:gator@localhost:5433/gator?sslmode=disable"
}
```

Already have your own Postgres? Skip `docker compose` and use your own login, port and database in both URLs instead.

## Usage

A typical first run:

```
gator register kero
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator agg 1m        # fetches posts every minute; leave it running, Ctrl+C to stop
gator browse 5      # shows the 5 newest posts (default 2)
```

### Commands

| Command | What it does |
|---|---|
| `register <name>` | Create a user and log in as them |
| `login <name>` | Switch to an existing user |
| `users` | List users; the current one is marked `(current)` |
| `addfeed <name> <url>` | Add a feed and follow it |
| `feeds` | List all feeds and who added them |
| `follow <url>` | Follow a feed someone else added |
| `following` | List the feeds you follow |
| `unfollow <url>` | Unfollow a feed |
| `agg <interval>` | Fetch feeds in a loop, e.g. `30s`, `1m`, `1h`. Please be nice to the servers |
| `browse [limit]` | Show the newest posts from feeds you follow |
| `serve` | Start the HTTP API on port 8080 |
| `reset` | Deletes **all** users and everything they own. For development only. Do not run this for fun |

## HTTP API

Gator can also serve your data over HTTP, so other programs (a website, a script) can use it:

```
gator serve
```

The server runs on port 8080 until you stop it with Ctrl+C.

### `GET /feeds`

Returns all feeds and the user who added each one.

```
curl localhost:8080/feeds
```

```json
[
  {
    "feed_name": "Hacker News",
    "url": "https://news.ycombinator.com/rss",
    "username": "kero"
  }
]
```

If the database can't be reached, the server answers with `500 Internal Server Error`.

### Run the API with Docker

You can run the database and the API together, without installing Go:

```
docker compose up -d --build
```

This starts Postgres and `gator serve` in two containers. The first time, create the tables (see Setup step 2), then:

```
curl localhost:8080/feeds
```

The API container gets its database address from the `DB_URL` environment variable (set in `docker-compose.yml`), so it doesn't need a config file.

![gator browse showing the newest posts](docs/browse.png)