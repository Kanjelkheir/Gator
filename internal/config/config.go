package config

import (
	"context"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kanjelkheir/Gator/internal/database"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl             string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

func (c *Config) SetUser(username string) error {
	c.Current_user_name = username
	err := write(c)
	if err != nil {
		return err
	}
	return nil
}

func Read() (Config, error) {
	// get the config file path
	config_path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	// read the config file
	config_file, err := os.ReadFile(config_path)
	if err != nil {
		return Config{}, err
	}

	// parse config_file json data to Config struct
	var config Config
	if err = json.Unmarshal(config_file, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}

func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return home + "/" + configFileName, nil
}

func write(cfg *Config) error {
	// encode the config file as a json blob buffer
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	config_path, err := getConfigFilePath()
	if err != nil {
		return err
	}
	err = os.WriteFile(config_path, data, 0644)
	if err != nil {
		return err
	}
	return nil
}

type State struct {
	Db  *database.Queries
	Cfg *Config
}

type Command struct {
	Name      string
	Arguments []string
}

type Commands struct {
	Handlers map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	for name, function := range c.Handlers {
		if name == cmd.Name {
			err := function(s, cmd)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Commands) Register(name string, f func(s *State, cmd Command) error) {
	c.Handlers[name] = f
}

func HandlerLogin(s *State, cmd Command, user database.User) error {
	// check if the argument slice is empty
	if len(cmd.Arguments) == 0 {
		return errors.New("error, arguments slice is empty")
	}

	if len(cmd.Arguments) < 2 {
		return errors.New("username required for login")
	}
	// get the username from the arguments
	username := cmd.Arguments[1]
	// check if the username is in the db - done by middleware

	// set the username in the config
	err := s.Cfg.SetUser(username)
	if err != nil {
		return err
	}
	fmt.Println("The user has been set.")
	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("error, Name argument is not specified")
	}
	username := cmd.Arguments[1]
	fmt.Println("username is ", username)
	user_uuid := uuid.New().String()
	created_at := time.Now()
	updated_at := time.Now()
	userParams := database.CreateUserParams{
		ID:        user_uuid,
		CreatedAt: created_at,
		UpdatedAt: updated_at,
		Name:      username,
	}
	user, err := s.Db.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}
	err = s.Cfg.SetUser(username)
	if err != nil {
		return err
	}
	fmt.Println("User was created", user)
	return nil
}

func HandlerReset(s *State, cmd Command) error {
	err := s.Db.Reset(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Users table reset successful!")
	return nil
}

func HandlerUsers(s *State, cmd Command) error {
	current_user := s.Cfg.Current_user_name
	users, err := s.Db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for i := range users {
		if users[i] == current_user {
			fmt.Println("*", users[i], "(current)")
			continue
		}
		fmt.Println("*", users[i])
	}

	return nil
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	// Replace the invalid character entity
	xmlData := strings.ReplaceAll(string(data), "&rsquo;", "'")

	var feed RSSFeed
	if err := xml.Unmarshal([]byte(xmlData), &feed); err != nil {
		return nil, err
	}

	return &feed, nil
}
	


func HandlerFollow(s *State, cmd Command, user database.User) error {
	// parse the arguments and get the url.
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("invalid arguments")
	}
	url := cmd.Arguments[1]

	user_id := user.ID
	// get the feed id
	feeds, err := s.Db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	var feedID int
	for _, feed := range feeds {
		if feed.Url.String == url {
			feedID = int(feed.ID)
			break
		}
	}


	// Check if the feed follow already exists
	_, err = s.Db.GetFeedFollow(context.Background(), database.GetFeedFollowParams{
		UserID: user_id,
		FeedID: int32(feedID),
	})
	if err == nil {
		return fmt.Errorf("already following feed for URL: %s", url)
	}

	// create a new feed follow record for the user
	params := database.CreateFeedFollowParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user_id,
		FeedID:    int32(feedID),
	}
	var feed_follow_data database.CreateFeedFollowRow
	feed_follow_data, err = s.Db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	feeds_data, err := s.Db.GetFeedsByUrl(context.Background(), sql.NullString{String: url, Valid: true})
	if err != nil {
		return err
	}

	fmt.Println(feed_follow_data.FeedName, feed_follow_data.UserName)
	fmt.Println(feeds_data)
	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {
	// run the getFeedFollowsForUser query and store the result
	follows, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Println(follow.Name)
	}

	return nil
}

func HandlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("invalid arguments")
	}

	url := cmd.Arguments[1]

	params := database.DeleteFeedFollowParams {
		Url: sql.NullString{String: url, Valid: true},
		UserID: user.ID,
	}

	err := s.Db.DeleteFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	return nil
}

// middleware to check if the user is logged in
func MiddlewareLoggedIn(handler func(*State, Command, database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.Db.GetUser(context.Background(), s.Cfg.Current_user_name)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}


func scrapeFeeds(s *State, cmd Command) error {
	nextfeed, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}


	err = s.Db.MarkFeedFetched(context.Background(), sql.NullTime{Time: time.Now(), Valid: true})	
	if err != nil {
		return err
	}

	
	
	feed, err := FetchFeed(context.Background(), nextfeed.Url.String);
	if err != nil {
		return err
	}	

	items := feed.Channel.Item;
	for _, item := range items {
		fmt.Println(item.Title)
	}

	return nil

}

func HandlerAgg(s *State, cmd Command) error {
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("invalid arguments")
	}

	time_between_reqs, err := time.ParseDuration(cmd.Arguments[1])
	if err != nil {
		return err
	}

	fmt.Println("Collecting feeds every ", time_between_reqs)

	ticker := time.NewTicker(time_between_reqs)

	for ; ; <-ticker.C {
		scrapeFeeds(s, cmd)
	}
}


func HandlerAddFeed(s *State, cmd Command, user database.User) error {
	// check if the cli arguments take 2 arguments
	if len(cmd.Arguments) != 3 {
		return fmt.Errorf("invalid arguments")
	}

	// take the name and the url
	name := cmd.Arguments[1]
	url := cmd.Arguments[2]

	// get the user data

	user_id := user.ID

	// get the required params to create a new feed
	params := database.CreateFeedParams{
		CreatedAt:  time.Now(),
		UploadedAt: time.Now(),
		Name:       name,
		Url:        sql.NullString{String: url, Valid: true},
		UserID:     user_id,
	}
	// create the feed
	feed, err := s.Db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	// create a feed follow record
	follow_params := database.CreateFeedFollowParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user_id,
		FeedID:    feed.ID,
	}
	_, err = s.Db.CreateFeedFollow(context.Background(), follow_params)
	if err != nil {
		return err
	}

	fmt.Println("feed:", feed)

	return nil
}

func HandlerFeeds(s *State, cmd Command) error {
	// Run the GetFields function to get all the fields including the owners name
	feeds, err := s.Db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	
	for _, feed := range feeds {
		fmt.Println(feed.ID, feed.Name, feed.Name_2, feed.Url)
	}

	return nil
}
