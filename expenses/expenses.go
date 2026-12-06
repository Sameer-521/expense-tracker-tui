// Package expenses
package expenses

import (
	"fmt"
	"slices"
)

type Entry struct {
	Amount   int `db:"amount"`
	Category string
	Note     string
	Date     string
}

var AllowedCategories []string = []string{"food", "bills", "transport", "other"}

func (e *Entry) String() string {
	return fmt.Sprintf("Amount: %d, Category: %s, Note: '%s', Date: %s", e.Amount, e.Category, e.Note, e.Date)
}

func IsAllowedCategory(category string) bool {
	return slices.Contains(AllowedCategories, category)
}

type CategorySummary struct {
	Category     string
	Total        int
	NumOfEntries int
	Average      float32
}
