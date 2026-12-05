package main

import (
	"database/sql"
	"fmt"
	"log"

	"expense-tracker/cli"
	"expense-tracker/database"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2/spinner"
)

var (
	styleSuccess   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Green)
	mainTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Cyan).Underline(true)
)

func main() {
	dbPath := "./store.db"
	var db *sql.DB

	actionInit := func() {
		err := cli.CreateStore(dbPath)
		if err != nil {
			log.Fatal(err)
		}

		dbInitialized, err := database.InitDB(dbPath)
		db = dbInitialized

		if err != nil {
			log.Fatal(err)
		}
	}

	if err := spinner.New().
		Title("Initializing app...").
		Action(actionInit).WithViewHook(func(v tea.View) tea.View {
		v.ProgressBar = tea.NewProgressBar(tea.ProgressBarIndeterminate, 1)
		return v
	}).Run(); err != nil {
		fmt.Println(err)
	}

	fmt.Println(styleSuccess.Render("DB connection made"))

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
						huh.NewOption("Add New Expense", "add"),
						huh.NewOption("View Expenses", "view_expenses"),
						huh.NewOption("View Spending Summary", "summary"),
						huh.NewOption("Delete Expense", "delete"),
						huh.NewOption("Clear Screen", "clear"),
						huh.NewOption("Exit", "exit"),
					).Value(&action),
			),
		).WithTheme(cli.CustomTheme())

		fmt.Println(mainTitleStyle.Render("Expense Tracker"))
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
			err := cli.HandleSummary(db)
			if err != nil {
				fmt.Println(err)
			}

		case "clear":
			fmt.Print("\033[H\033[2J")

		case "delete":
		case "exit":
			running = false
		}
	}
}
