package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/kanjelkheir/Gator/internal/database"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl string `json:"db_url"`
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
	Db *database.Queries
	Cfg *Config
}

type Command struct {
	Name string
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

func HandlerLogin(s *State, cmd Command) error {
	// check if the argument slice is empty
	if len(cmd.Arguments) == 0 {
		return errors.New("error, arguments slice is empty")
	}

	if len(cmd.Arguments) < 2 {
		return errors.New("username required for login")
	}
	// get the username from the arguments
	username := cmd.Arguments[1]
	// check if the username is in the db
	_, err := s.Db.GetUser(context.Background(),username)
	if err != nil {
		os.Exit(1)
		return fmt.Errorf("You can't login to an account that doesn't exist")
	}
	// set the username in the config
	err = s.Cfg.SetUser(username)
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
		ID: user_uuid,
		CreatedAt: created_at,
		UpdatedAt: updated_at,
		Name: username,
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
