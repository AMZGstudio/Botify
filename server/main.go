package main

// TODO: write the service manager
// TODO: rewrite script manager
// TODO: add a service connnection to the connection manager

import (
	"botify/main/db"
	"botify/main/scripts_manager"
	servercontrol "botify/main/server_control"
	"botify/main/service_connection_manager"
	"botify/main/user_connection_manager"
	"fmt"
)

// this will have two open ports to listen on.
// Users port: 8080, this is the port that users can connect to.
// Service port: 9090, this is the port that services can connect to.

func main() {
	// print the banner
	fmt.Println("Welcome to Botify v0.1")

	// create a new database
	var database db.Database
	database.CreateDatabase("db.sqlite")
	defer database.Close()

	go scripts_manager.RunScripts(&database)
	go service_connection_manager.ManageConnections(&database)
	go user_connection_manager.ManageConnections(&database)

	servercontrol.RunUserCommands(&database)
}
