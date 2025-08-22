package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
)

func LoginCommand(state *State, cmd Command) error {
	if len(cmd.Arguments) < 1 {
		fmt.Println("username is required")
		os.Exit(1)
	}

	user, err := state.Db.GetUserByName(context.Background(), cmd.Arguments[0])
	if err != nil {
		fmt.Printf("could not check if user exists: %v\n", err)
		os.Exit(1)
	} else if user.ID == uuid.Nil {
		fmt.Printf("User %s does not exist\n", cmd.Arguments[0])
		os.Exit(1)
	}

	err = state.Cfg.SetUser(cmd.Arguments[0])

	if err != nil {
		fmt.Printf("could not set user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("User set to %s\n", cmd.Arguments[0])

	return nil
}
