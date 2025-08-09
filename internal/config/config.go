package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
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
	Config *Config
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
	// set the username in the config
	err := s.Config.SetUser(username)
	if err != nil {
		return err
	}
	fmt.Println("The user has been set.")
	return nil
}
