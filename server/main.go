package main

// TODO: write the service manager
// TODO: rewrite script manager
// TODO: add a service connnection to the connection manager

import (
	"botify/main/db"

	"botify/main/conman"
	"botify/main/sman"
	"fmt"
)

func main() {
	// create a new database
	var database db.Database
	database.SetPath("db.sqlite")

	go sman.HandleAccounts(&database)
	//go handleSerives(&database)
	conman.ManageConnections(&database)
	// print the banner
	fmt.Println("Botify v0.1")
}
