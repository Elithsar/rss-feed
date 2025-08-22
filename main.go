package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/elithsar/rss-feed/internal/commands"
	"github.com/elithsar/rss-feed/internal/config"
	"github.com/elithsar/rss-feed/internal/database"
	"github.com/elithsar/rss-feed/internal/middlewares"

	_ "github.com/lib/pq"
)

func main() {

	cfg, err := config.Read()
	if err != nil {
		fmt.Errorf("could not read config: %v", err)
		os.Exit(1)
	}

	state := &commands.State{
		Cfg: &cfg,
	}
	db, err := sql.Open("postgres", cfg.DbURL)

	if err != nil {
		fmt.Println("Failed to connect to the database:", err)
		os.Exit(1)
	}
	state.Db = database.New(db)
	interval, err := time.ParseDuration("2h")

	if err != nil {
		fmt.Printf("could not parse duration: %v\n", err)
		os.Exit(1)
	}

	cmds := commands.Commands{
		Commands: make(map[string]func(*commands.State, commands.Command) error),
	}
	cmds.Register("addfeed", middlewares.MiddlewareLoggedIn(commands.AddFeedCommand))
	cmds.Register("agg", middlewares.MiddlewareIntervalRepeat(commands.AggCommand, interval))
	cmds.Register("browse", middlewares.MiddlewareLoggedIn(commands.BrowseCommand))
	cmds.Register("feeds", commands.FeedsCommand)
	cmds.Register("follow", middlewares.MiddlewareLoggedIn(commands.FollowCommand))
	cmds.Register("following", middlewares.MiddlewareLoggedIn(commands.FollowingCommand))
	cmds.Register("login", commands.LoginCommand)
	cmds.Register("register", commands.RegisterCommand)
	cmds.Register("reset", commands.ResetCommand)
	cmds.Register("unfollow", middlewares.MiddlewareLoggedIn(commands.UnfollowCommand))
	cmds.Register("users", commands.UsersCommand)
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage: rss-feed <command> [arguments]")
		os.Exit(1)
	}
	cmd := commands.Command{
		Name:      args[1],
		Arguments: args[2:],
	}
	err = cmds.Run(state, cmd)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
}
