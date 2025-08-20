package commands

import (
	"context"
	"fmt"
	"os"
)

func ResetCommand(state *State, cmd Command) error {
	err := state.Db.ClearUsersTable(context.Background())
	if err != nil {
		fmt.Printf("could not clear users table: %v", err)
		os.Exit(1)
	}
	fmt.Printf("Users table cleared\n")

	return nil
}
