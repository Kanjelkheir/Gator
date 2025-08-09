package main

import (
	"fmt"
	"os"

	"github.com/kanjelkheir/Gator/internal/config"
)

func main() {
	// Read the content of the config file
	configuration, err := config.Read()
	if err != nil {
		fmt.Println("error: ", err)
	}

	// get the command line arguments
	arguments := os.Args
	if len(arguments) < 2 {
		fmt.Println("No enough arguments provided.")
		os.Exit(1)
	}
	arguments = arguments[1:]
	fmt.Println(arguments)
	
	state := config.State{
		Config: &configuration,
	}

	commands := config.Commands{
		Handlers: make(map[string]func(*config.State, config.Command) error),	
	}
	commands.Register("login", config.HandlerLogin)

	// initialize and run the command
	if len(arguments) == 0 {
		fmt.Println("No command provided.")
		os.Exit(1)
	}

	command := config.Command{
		Name: arguments[0],
		Arguments: arguments,
	}

	err = commands.Run(&state, command)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(configuration.DBUrl, configuration.Current_user_name)
}
