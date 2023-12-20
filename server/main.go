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
	//var database db.Database
	db.SharedDatabase.CreateDatabase("db.sqlite")
	defer db.SharedDatabase.Close()

	go scripts_manager.RunScripts()
	go service_connection_manager.ManageConnections()
	go user_connection_manager.ManageConnections()

	servercontrol.RunUserCommands()
}
