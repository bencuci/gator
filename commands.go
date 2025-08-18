package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/bencuci/gator/internal/database"
	"github.com/google/uuid"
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

	userName := cmd.Arguments[0]

	user, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return fmt.Errorf("Error when getting user from database: %w", err)
	}
	if user.Name != userName {
		return fmt.Errorf("No such user, register first")
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		return fmt.Errorf("Error when setting user: %w", err)
	}

	fmt.Printf("The user %s has been set\n", userName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if cmd.Arguments == nil {
		return fmt.Errorf("Please pass an username")
	}

	userName := cmd.Arguments[0]

	_, err := s.db.CreateUser(context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      userName,
		})
	if err != nil {
		return fmt.Errorf("Error when creating the user in database: %w", err)
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		return fmt.Errorf("Error when setting user: %w", err)
	}

	fmt.Println("User created")

	return nil
}

func handlerResetUsers(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not reset users: %w", err)
	}

	fmt.Println("Users successfully got reset")

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not get users: %w", err)
	}

	for _, userName := range users {
		fmt.Print("* " + userName)
		if s.cfg.CurrentUserName == userName {
			fmt.Print(" (current)")
		}
		fmt.Println()
	}

	return nil
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Could not get next feed to fetch: %w", err)
	}

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return fmt.Errorf("Could not mark the feed: %w", err)
	}

	fetchedFeed, err := s.gatorClient.FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("Could not fetch the feed: %w", err)
	}

	for _, item := range fetchedFeed.Channel.Item {
		pubDate, _ := time.Parse(time.RFC1123Z, item.PubDate)
		s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     item.Title,
			Url:       item.Link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			PublishedAt: sql.NullTime{
				Time:  pubDate,
				Valid: true,
			},
			FeedID: feed.ID,
		})
		fmt.Printf("Scraped this: %v\n", item.Title)
	}

	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Arguments) < 1 || len(cmd.Arguments) > 2 {
		return fmt.Errorf("usage: %v <time_between_reqs>", cmd.Name)
	}

	interval, err := time.ParseDuration(cmd.Arguments[0])
	if err != nil {
		return fmt.Errorf("Could not parse the time betweeen requests: %w", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	fmt.Println("Collecting feeds every ", interval)

	for range ticker.C {
		scrapeFeeds(s)
	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Arguments) > 0 {
		var err error
		limit, err = strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			return fmt.Errorf("Please give a whole number")
		}
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		ID:    user.ID,
		Limit: int32(limit),
	})
	if err != nil {
		return fmt.Errorf("Could not get posts for the user: %w", err)
	}
	for _, post := range posts {
		fmt.Printf("%s from %s\n", post.PublishedAt.Time.Format("Mon Jan 2"), post.FeedName)
		fmt.Printf("--- %s ---\n", post.Title)
		fmt.Printf("    %v\n", post.Description.String)
		fmt.Printf("Link: %s\n", post.Url)
		fmt.Println("=====================================")
	}

	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) < 2 {
		return fmt.Errorf("Usage: addfeed <feed name> <feed url>")
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
		Url:       cmd.Arguments[1],
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("could not create feed for %v: %w", user.Name, err)
	}

	cmd.Arguments = cmd.Arguments[1:]
	err = handlerFollow(s, cmd, user)
	if err != nil {
		return err
	}

	fmt.Printf("%+v\n", feed)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("could not get feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds found")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("%v: ", feed.UserName)
		fmt.Printf("%v | ", feed.Name)
		fmt.Printf("%v\n", feed.Url)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.Arguments[0])
	if err != nil {
		return fmt.Errorf("Could not find the feed, add it with 'addfeed' command first.")
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Could not create feed follow: %w", err)
	}

	fmt.Printf("Successfully created feed follow for %s: %v", user.Name, feed.Name)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	following_feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Could not get following feeds of %s: %w", user.Name, err)
	}

	for _, feed := range following_feeds {
		fmt.Println(feed.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	return s.db.Unfollow(context.Background(), database.UnfollowParams{
		Url: cmd.Arguments[0],
		ID:  user.ID,
	})
}
