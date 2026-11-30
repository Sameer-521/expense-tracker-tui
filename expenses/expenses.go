// Package expenses
package expenses

import (
	"fmt"
)

type Entry struct {
	Amount   int
	Category string
	Note     string
	Date     string
}

func (e *Entry) String() string {
	return fmt.Sprintf("Amount: %d, Category: %s, Note: '%s', Date: %s", e.Amount, e.Category, e.Note, e.Date)
}
