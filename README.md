# RSS Feed CLI

>This project is a command-line tool to manage and browse RSS feeds, built in Go. It uses a PostgreSQL database for storage.

## Requirements

- [Go](https://golang.org/dl/) (version 1.20 or higher recommended)
- [PostgreSQL](https://www.postgresql.org/download/)

## Installation

Clone the repository:

```sh
git clone https://github.com/elithsar/rss-feed.git
cd rss-feed
```

Install the `rss-feed` CLI (replace `rss-feed` by your main package name if needed (e.g: `gator`)):

```sh
go install ./...
```

## Configuration

Create a `config.json` file in the root directory with your database connection info:

```json
{
	"db_url": "postgres://user:password@localhost:5432/rss_feed?sslmode=disable",
	"current_user_name": "your_username"
}
```

Make sure your PostgreSQL server is running and the database exists.

## Usage

Build the project:

```sh
go build
```

Run the CLI:

```sh
./rss-feed <command> [arguments]
```

### Complete list of commands

Here are all the available commands in this project:

- `addfeed <feed_url>`: Add a new RSS feed (authentication required)
- `agg`: Aggregate feeds at a regular interval (2h)
- `browse [limit]`: Browse the latest posts (authentication required, optional limit)
- `feeds`: List all available RSS feeds
- `follow <feed_url>`: Follow a feed (authentication required)
- `following`: List feeds followed by the user (authentication required)
- `login <username>`: Log in
- `register <username>`: Register a new user
- `reset`: Reset the database
- `unfollow <feed_url>`: Unfollow a feed (authentication required)
- `users`: List all users


