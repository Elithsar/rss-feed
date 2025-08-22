package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/elithsar/rss-feed/internal/commands"
	"github.com/elithsar/rss-feed/internal/config"
	"github.com/elithsar/rss-feed/internal/database"

	_ "github.com/lib/pq"
)

func main() {

	cfg, err := config.Read()
	if err != nil {
		fmt.Errorf("could not read config: %v", err)
		return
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

	cmds := commands.Commands{
		Commands: make(map[string]func(*commands.State, commands.Command) error),
	}
	cmds.Register("addfeed", commands.MiddlewareLoggedIn(commands.AddFeedCommand))
	cmds.Register("agg", commands.AggCommand)
	cmds.Register("feeds", commands.FeedsCommand)
	cmds.Register("follow", commands.MiddlewareLoggedIn(commands.FollowCommand))
	cmds.Register("following", commands.MiddlewareLoggedIn(commands.FollowingCommand))
	cmds.Register("login", commands.LoginCommand)
	cmds.Register("register", commands.RegisterCommand)
	cmds.Register("reset", commands.ResetCommand)
	cmds.Register("unfollow", commands.MiddlewareLoggedIn(commands.UnfollowCommand))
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
