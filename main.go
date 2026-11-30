package main

import (
	"fmt"
	"log"

	"expense-tracker/cli"
	"expense-tracker/database"
)

func main() {
	dbPath := "./store.db"

	err := cli.CreateStore(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.InitDB(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("DB connection made")
	defer db.Close()

	runLoop()
}

func runLoop() {
	for {
		input, err := cli.ReadCommand()
		if err != nil {
			fmt.Println(err)
			break
		}
		cmd, args := cli.ParseInput(input)
		fmt.Printf("cmd: %s, args: %v, argsLen: %d\n", cmd, args, len(args))

	}
}
