package commands

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/elithsar/rss-feed/internal/database"
	"github.com/google/uuid"
)

func RegisterCommand(state *State, cmd Command) error {
	if len(cmd.Arguments) < 1 {
		fmt.Println("username is required")
		os.Exit(1)
	}

	user, err := state.Db.GetUserByName(context.Background(), cmd.Arguments[0])

	if err != nil && err.Error() != "sql: no rows in result set" {
		return fmt.Errorf("could not check if user exists: %v", err)
	} else if user.ID != uuid.Nil {
		fmt.Printf("User %s already exists\n", cmd.Arguments[0])
		os.Exit(1)
	}

	user, err = state.Db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      cmd.Arguments[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	if err != nil {
		return fmt.Errorf("could not register user: %v", err)
	}

	err = state.Cfg.SetUser(user.Name)

	if err != nil {
		return fmt.Errorf("could not set config user: %v", err)
	}

	fmt.Printf("User set to %s\n", user.Name)
	log.Printf("User %s registered successfully with ID %s", user.Name, user.ID)

	return nil
}
