package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bencuci/gator/internal/config"
	"github.com/bencuci/gator/internal/database"
	"github.com/bencuci/gator/internal/gatorapi"
	_ "github.com/lib/pq"
)

type state struct {
	db          *database.Queries
	cfg         *config.Config
	gatorClient gatorapi.Client
}

func main() {
	gatorClient := gatorapi.NewClient(20 * time.Second)

	config, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres", config.DBURL)
	if err != nil {
		log.Fatalf("could not connect to db: %v", err)
	}
	defer db.Close()
	dbQueries := database.New(db)

	currentState := state{
		cfg:         &config,
		db:          dbQueries,
		gatorClient: gatorClient,
	}

	currentCommands := commands{
		commands: make(map[string]func(s *state, cmd command) error),
	}
	currentCommands.register("login", handlerLogin)
	currentCommands.register("register", handlerRegister)
	currentCommands.register("reset", handlerResetUsers)
	currentCommands.register("users", handlerGetUsers)
	currentCommands.register("agg", handlerAgg)
	currentCommands.register("feeds", handlerFeeds)
	currentCommands.register("addfeed", middlewareLogin(handlerAddFeed))
	currentCommands.register("follow", middlewareLogin(handlerFollow))
	currentCommands.register("following", middlewareLogin(handlerFollowing))
	currentCommands.register("unfollow", middlewareLogin(handlerUnfollow))
	currentCommands.register("browse", middlewareLogin(handlerBrowse))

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

func middlewareLogin(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("Could not get the current user: %w", err)
		}

		return handler(s, cmd, currentUser)
	}
}
