// Package database
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"expense-tracker/expenses"

	_ "modernc.org/sqlite"
)

type Record struct {
	ID        int
	Amount    int
	Category  string
	Note      string
	Date      string
	CreatedAt string
}

func (r *Record) CoolString() string {
	return fmt.Sprintf("ID: %d | Amount: %d | Category: %s | Note: '%s' | Date: %s",
		r.ID, r.Amount, r.Category, r.Note, r.Date)
}

func (r *Record) String() string {
	return fmt.Sprintf("%d %d %s '%s' %s",
		r.ID, r.Amount, r.Category, r.Note, r.Date)
}

type DBRecord struct {
	ID        int `db:"id"`
	Amount    int `db:"amount"`
	Category  sql.NullString
	Note      sql.NullString
	Date      sql.NullString
	CreatedAt sql.NullString
}

func (r *DBRecord) Convert() Record {
	record := Record{
		r.ID,
		r.Amount,
		r.Category.String,
		r.Note.String,
		r.Date.String,
		r.CreatedAt.String,
	}

	return record
}

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func AddEntry(db *sql.DB, entry *expenses.Entry) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `INSERT INTO expenses (amount, category, note, date) VALUES (?, ?, ?, ?)`
	result, err := db.ExecContext(ctx, query, entry.Amount, entry.Category, entry.Note, entry.Date)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func SelectTotal(db *sql.DB) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
	SELECT SUM(amount)
	FROM expenses`

	row := db.QueryRowContext(ctx, query)

	var total int
	err := row.Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}

func SelectAllFilterByCategory(db *sql.DB, filters []string) ([]Record, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var (
		conditions []string
		args       []any
	)

	filterMap := make(map[string]bool, len(filters))
	for _, f := range filters {
		filterMap[f] = true
	}

	for _, ct := range expenses.AllowedCategories {
		if _, ok := filterMap[ct]; ok {
			args = append(args, ct)
			conditions = append(conditions, fmt.Sprintf("category = ?%d", len(args)))
		}
	}

	query := `SELECT * FROM expenses`

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " OR ") + " ORDER BY id"
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]Record, 0, 10)

	record := DBRecord{}

	for rows.Next() {
		err := rows.Scan(&record.ID, &record.Amount, &record.Category,
			&record.Note, &record.Date, &record.CreatedAt)
		if err != nil {
			return nil, err
		}

		records = append(records, record.Convert())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

func SelectAllRecords(db *sql.DB, filters []string, timeFrame string) ([]Record, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var (
		conditions []string
		args       []any
	)

	filterMap := make(map[string]bool, len(filters))
	for _, f := range filters {
		filterMap[f] = true
	}

	for _, ct := range expenses.AllowedCategories {
		if _, ok := filterMap[ct]; ok {
			args = append(args, ct)
			conditions = append(conditions, fmt.Sprintf("category = ?%d", len(args)))
		}
	}

	query := `SELECT * FROM expenses`
	if len(conditions) > 0 {
		query += " WHERE " + "(" + strings.Join(conditions, " OR ") + ")"
	}

	opAndDate := strings.Split(timeFrame, " ")
	op := ""
	if len(opAndDate) > 1 {
		op = opAndDate[0]
		timeFrame = opAndDate[1]
	} else {
		op = opAndDate[0]
	}

	dateConditon := ""

	switch op[0] {
	case '*':
		// do nothing
	case '<':
		if op == "<=" {
			args = append(args, timeFrame)
			dateConditon = fmt.Sprintf("date <= ?%d", len(args))
		} else {
			args = append(args, timeFrame)
			dateConditon = fmt.Sprintf("date < ?%d", len(args))
		}

	case '>':
		if op == ">=" {
			args = append(args, timeFrame)
			dateConditon = fmt.Sprintf("(date >= ?%d)", len(args))
		} else {
			args = append(args, timeFrame)
			dateConditon = fmt.Sprintf("(date > ?%d)", len(args))
		}

	case '=':
		args = append(args, timeFrame)
		dateConditon = fmt.Sprintf("(date = ?%d)", len(args))

	default:
		return nil, errors.New("invalid comparison operation")
	}

	if dateConditon != "" {
		query += " AND " + dateConditon
	}

	query += " ORDER BY date"
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]Record, 0, 10)

	record := DBRecord{}

	for rows.Next() {
		err := rows.Scan(&record.ID, &record.Amount, &record.Category,
			&record.Note, &record.Date, &record.CreatedAt)
		if err != nil {
			return nil, err
		}

		records = append(records, record.Convert())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}
