package main

import (
	"database/sql"
	"fmt"
	"log"

	"expense-tracker/cli"
	"expense-tracker/database"

	"charm.land/huh/v2"
)

var action string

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

	runLoop(db)
}

func runLoop(db *sql.DB) {
	var action string
	running := true

	for running {
		mainMenu := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().Title("Choose action").
					Options(
						huh.NewOption("Add", "add"),
						huh.NewOption("View Expenses", "view_expenses"),
						huh.NewOption("View Spending Summary", "summary"),
						huh.NewOption("Delete Expense", "delete"),
						huh.NewOption("Exit", "exit"),
					).Value(&action),
			),
		)
		err := mainMenu.Run()
		if err != nil {
			log.Fatal(err)
		}

		switch action {
		case "add":
			id, err := cli.HandleAdd(db)
			if err != nil {
				fmt.Println(err)
				continue
			}

			fmt.Printf("entry added successfully: id (%d)\n", id)
		case "view_expenses":
			_, err := cli.HandleViewExpenses(db)
			if err != nil {
				fmt.Println(err)
				continue
			}
		case "summary":
		case "delete":
		case "exit":
			running = false
		}
	}
}
