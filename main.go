package main

import (
	"github.com/bencuci/gator/internal/config"
	"log"
	"os"
)

type state struct {
	cfg *config.Config
}

func main() {
	config, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	currentState := state{
		cfg: &config,
	}

	currentCommands := commands{
		commands: make(map[string]func(s *state, cmd command) error),
	}
	currentCommands.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}
	commandName := os.Args[1]
	commandArguments := os.Args[2:]

	command := command{
		Name:      commandName,
		Arguments: commandArguments,
	}

	err = currentCommands.run(&currentState, command)
	if err != nil {
		log.Fatal(err)
	}
}
