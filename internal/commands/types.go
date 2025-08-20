package commands

import (
	"github.com/elithsar/rss-feed/internal/config"
	"github.com/elithsar/rss-feed/internal/database"
)

type State struct {
	Cfg *config.Config
	Db  *database.Queries
}

type Command struct {
	Name      string
	Arguments []string
}
