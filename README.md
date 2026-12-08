# Gator — CLI Blog Aggregator

A command-line RSS feed aggregator built in Go and PostgreSQL. Follow RSS feeds, scrape posts continuously in the background, and browse the latest articles in your terminal.

## Setup

1. **Install Go (1.21+), PostgreSQL, and [Goose](https://github.com/pressly/goose).**
2. **Create the database and run migrations:**
   ```bash
   createdb gator
   goose -dir sql/schema postgres "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable" up
   ```
3. **Create `~/.gatorconfig.json`:**
   ```json
   {
     "db_url": "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable"
   }
   ```
4. **Install the CLI:**
   ```bash
   go install .
   ```

## Commands

- `gator register <name>` — Create a new user and log in
- `gator login <name>` — Switch active user
- `gator users` — List all users
- `gator reset` — Reset the database
- `gator addfeed <name> <url>` — Add and follow a new RSS feed
- `gator feeds` — List all feeds
- `gator follow <url>` — Follow an existing feed
- `gator following` — List feeds you follow
- `gator unfollow <url>` — Unfollow a feed
- `gator agg <duration>` — Scrape feeds continuously (e.g., `gator agg 1m`)
- `gator browse [limit]` — View recent posts from followed feeds (defaults to `2`)
