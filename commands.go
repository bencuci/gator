package main

import (
	"fmt"
)

// STRUCTURE
type command struct {
	Name      string
	Arguments []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	return c.commands[cmd.Name](s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
}

// COMMANDS
func handlerLogin(s *state, cmd command) error {
	if cmd.Arguments == nil {
		return fmt.Errorf("No arguments provided")
	}

	err := s.cfg.SetUser(cmd.Arguments[0])
	if err != nil {
		return fmt.Errorf("Could not set user: %w", err)
	}

	fmt.Printf("The user %s has been set\n", cmd.Arguments[0])
	return nil
}
