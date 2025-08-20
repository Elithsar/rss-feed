package commands

import (
	"fmt"
)

type Commands struct {
	Commands map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	if handler, ok := c.Commands[cmd.Name]; ok {
		return handler(s, cmd)
	}
	return fmt.Errorf("command %s not found", cmd.Name)
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.Commands[name] = f
}
