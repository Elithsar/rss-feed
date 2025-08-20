package commands

import (
	"context"
	"fmt"
	"os"
)

func UsersCommand(state *State, cmd Command) error {
	users, err := state.Db.GetUsers(context.Background())

	if err != nil && err.Error() != "sql: no rows in result set" {
		fmt.Println("No users found")
		return nil
	} else if err != nil {
		fmt.Printf("could not retrieve users: %v", err)
		os.Exit(1)
	}

	for _, user := range users {
		if state.Cfg.CurrentUsername == user.Name {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}
