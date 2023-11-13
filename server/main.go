package main

import (
	"botify/main/db"

	// sman is our script runner
	"botify/main/conman"
	"botify/main/sman"
	"fmt"
)

func main() {
	// create a new database
	var database db.Database
	database.SetPath("db.sqlite")

	go sman.HandleAccounts(&database)
	conman.ManageConnections(&database)
	// print the banner
	fmt.Println("Botify v0.1")
}
