// Package cli
package cli

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"expense-tracker/database"
	"expense-tracker/expenses"

	"charm.land/huh/v2"
	date "cloud.google.com/go/civil"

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
					if s == "" {
						return errors.New("amount cannot be empty")
					}
					n, err := strconv.Atoi(s)
					if err != nil {
						return err
					}

					if n <= 0 {
						return errors.New("amount must be a non-zero positive value")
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
	).WithTheme(CustomTheme())

	entry.Date = date.DateOf(time.Now()).String()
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
	).WithTheme(CustomTheme())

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

		t := table.New().
			Border(lipgloss.NormalBorder()).
			BorderStyle(boaderStyle).StyleFunc(func(row, col int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return headerStyle
			case col == 0:
				return iDColStyle
			default:
				return lipgloss.NewStyle()
			}
		}).
			Headers("ID", "Amount",
				"Category", "Note", "Date")

		for _, r := range records {
			t.Row(s(fmt.Sprint(r.ID)), amountStyle(fmt.Sprint(r.Amount)),
				categoryStyle(r.Category), noteStyle(r.Note), dateStyle(r.Date))
			// fmt.Printf("%v\n", r)
		}
		lipgloss.Println(t.Render())

		return records, nil
	}

	return nil, errors.New("action aborted by user")
}

func HandleSummary(db *sql.DB) error {
	filter := make([]string, 0, len(categoryOptions))
	confirm := true
	timeFrame := ""

	menu := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Categories to include").
				Options(categoryOptions...).
				Value(&filter),

			huh.NewInput().
				Title("Time-frame").
				Placeholder("[</>/<=/>= / = ] YYYY-MM-DD or '*'").
				Validate(func(s string) error {
					trimmed := strings.Trim(s, "<>= ")
					if trimmed == "" {
						return errors.New("date can not be empty")
					}

					if trimmed == "*" {
						timeFrame = trimmed
						return nil
					}
					_, err := date.ParseDate(trimmed)
					if err != nil {
						return err
					}
					timeFrame = s
					return nil
				}),

			huh.NewConfirm().
				Title("Are you sure?").
				Affirmative("Yes!").
				Negative("No.").
				Value(&confirm),
		),
	).WithTheme(CustomTheme())

	err := menu.Run()
	if err != nil {
		return err
	}

	if !confirm {
		return errors.New("action aborted by user")
	}

	filter = append(filter, timeFrame)
	records, err := database.SelectAllRecords(db, filter, timeFrame)
	if err != nil {
		return err
	}

	if len(records) == 0 {
		return errors.New("no records found")
	}

	SummaryByCategory := make(map[string]expenses.CategorySummary)

	for _, r := range records {
		if _, ok := SummaryByCategory[r.Category]; ok {
			s := SummaryByCategory[r.Category]
			s.Total += r.Amount
			s.NumOfEntries++
			s.Average = float32(s.Total) / float32(s.NumOfEntries)

			SummaryByCategory[r.Category] = s
		} else {
			SummaryByCategory[r.Category] = expenses.CategorySummary{
				Category:     r.Category,
				Total:        r.Amount,
				NumOfEntries: 1,
				Average:      float32(r.Amount),
			}
		}
	}
	fmt.Println(SummaryByCategory)

	return nil
}
