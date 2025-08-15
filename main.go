package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/kanjelkheir/Gator/internal/config"
	"github.com/kanjelkheir/Gator/internal/database"
	_ "github.com/lib/pq"
)


func main() {
	// Read the content of the config file
	configuration, err := config.Read()
	dbURL := configuration.DBUrl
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

	// open the database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Println("Error", err)
		os.Exit(1)
	}
	dbQueries := database.New(db)

	stateData := config.State{
		Db: dbQueries,
		Cfg: &configuration,
	}	


	commands := config.Commands{
		Handlers: make(map[string]func(*config.State, config.Command) error),	
	}
	commands.Register("login", config.MiddlewareLoggedIn(config.HandlerLogin))
	commands.Register("register", config.HandlerRegister)
	commands.Register("reset", config.HandlerReset)
	commands.Register("users", config.HandlerUsers)
	commands.Register("addfeed", config.MiddlewareLoggedIn(config.HandlerAddFeed))
	commands.Register("feeds", config.HandlerFeeds)
	commands.Register("follow", config.MiddlewareLoggedIn(config.HandlerFollow))
	commands.Register("following", config.MiddlewareLoggedIn(config.HandlerFollowing))
	commands.Register("unfollow", config.MiddlewareLoggedIn(config.HandlerUnfollow))
	commands.Register("agg", config.HandlerAgg)



	// initialize and run the command
	if len(arguments) == 0 {
		fmt.Println("No command provided.")
		os.Exit(1)
	}

	command := config.Command{
		Name: arguments[0],
		Arguments: arguments,
	}

	err = commands.Run(&stateData, command)
	if err != nil {
		fmt.Println(err)
	}


	fmt.Println(configuration.DBUrl, configuration.Current_user_name)
}
