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

var (
	headerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7AA2F7")).Bold(true).Align(lipgloss.Center)
	iDColStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#565F89"))
	boaderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#565F89"))

	amountStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9ECE6A")).Render
	noteStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#C0CAF5")).Render
	dateStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#737AA2")).Render
)

func categoryStyle(ct string) string {
	switch ct {
	case "food":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#E0AF68")).Render(ct)
	case "bills":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#BB9AF7")).Render(ct)
	case "transport":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#7DCFFF")).Render(ct)
	case "other":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9E64")).Render(ct)
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Render(ct)
	}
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

	if confirm {
		filter = append(filter, timeFrame)
		records, err := database.SelectAllRecords(db, filter, timeFrame)
		if err != nil {
			return err
		}

		if len(records) == 0 {
			return errors.New("no records found")
		}

		// TODO: change this later!
		for _, r := range records {
			fmt.Println(r.CoolString())
		}
	}
	fmt.Println(timeFrame)
	fmt.Println(filter)
	return nil
}

func CustomTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		t := huh.ThemeCharm(false)

		t.Focused.Base = t.Focused.Base.
			Border(lipgloss.ThickBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#9ECE6A"))

		t.Blurred.Base = t.Blurred.Base.
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#3B4261"))
		return t
	})
}
