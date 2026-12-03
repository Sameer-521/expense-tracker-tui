// Package cli
package cli

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"expense-tracker/database"
	"expense-tracker/expenses"

	"charm.land/huh/v2"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

func populateCategories() []huh.Option[string] {
	categoryOptions := make([]huh.Option[string], 0, len(expenses.AllowedCategories))
	for _, ct := range expenses.AllowedCategories {
		categoryOptions = append(categoryOptions, huh.NewOption(ct, ct))
	}

	return categoryOptions
}

var categoryOptions = populateCategories()

func CreateStore(name string) error {
	_, err := os.Stat(name)

	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// does not exist, create it now
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	fmt.Printf("store: %s created\n", name)
	defer f.Close()

	return nil
}

func HandleAdd(db *sql.DB) (int64, error) {
	entry := &expenses.Entry{}
	dummyAmount := ""
	confirm := true

	menu := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().Title("Category").Options(
				categoryOptions...).
				Value(&entry.Category),

			huh.NewInput().
				Title("Amount").
				Prompt("₦ ").
				Value(&dummyAmount).
				Validate(func(s string) error {
					s = strings.ReplaceAll(s, ",", "")
					n, err := strconv.Atoi(s)
					if err != nil {
						return err
					}

					entry.Amount = n
					return nil
				}),

			huh.NewText().
				CharLimit(200).
				Title("Note").
				Value(&entry.Note),

			huh.NewConfirm().
				Title("Are you sure?").
				Affirmative("Yes!").
				Negative("No.").
				Value(&confirm),
		),
	)

	err := menu.Run()
	if err != nil {
		return 0, err
	}

	if confirm {
		id, err := database.AddEntry(db, entry)
		if err != nil {
			return 0, err
		}
		return id, nil
	}

	return 0, errors.New("action aborted by user")
}

func HandleViewExpenses(db *sql.DB) ([]database.Record, error) {
	filter := make([]string, 0, len(categoryOptions))
	confirm := true

	menu := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Categories to filter by").
				Options(categoryOptions...).
				Value(&filter),

			huh.NewConfirm().
				Title("Are you sure?").
				Affirmative("Yes!").
				Negative("No.").
				Value(&confirm),
		),
	)

	err := menu.Run()
	if err != nil {
		return nil, err
	}

	if confirm {
		records, err := database.SelectAllFilterByCategory(db, filter)
		if err != nil {
			return nil, err
		}

		if len(records) == 0 {
			return nil, errors.New("no records found")
		}

		s := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render

		t := table.New().Headers("ID", "Amount", "Category", "Note", "Date")

		for _, r := range records {
			t.Row(s(fmt.Sprint(r.ID)), s(fmt.Sprint(r.Amount)), s(r.Category), s(r.Note), s(r.Date))
			// fmt.Printf("%v\n", r)
		}
		lipgloss.Println(t.Render())

		return records, nil
	}

	return nil, errors.New("action aborted by user")
}
