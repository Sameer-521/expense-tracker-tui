// Package cli
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"expense-tracker/expenses"
)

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

func ParseInput(input string) (string, []string) {
	if input == "" {
		return "", nil
	}

	words := strings.Split(input, " ")
	if len(words) == 0 {
		return "", nil
	}

	cmd := strings.ToLower(words[0])
	args := make([]string, len(words[1:]))

	i := 0
	for _, word := range words[1:] {
		trimmed := strings.TrimSpace(word)
		if trimmed == "" {
			continue
		}
		args[i] = strings.ToLower(trimmed)
		i++
	}

	return cmd, args
}

func ReadInput(prompt string) (string, error) {
	s := bufio.NewScanner(os.Stdin)

	fmt.Printf("%s ", prompt)
	if !s.Scan() {
		if err := s.Err(); err != nil {
			return "", err
		} else {
			// EOF
			return "", io.EOF
		}
	}

	input := strings.TrimSpace(s.Text())

	return input, nil
}

func HandleAdd(args []string) (*expenses.Entry, error) {
	entry := &expenses.Entry{}

	if len(args) < 2 {
		return nil, errors.New("add: too few arguments, atleast 2 args expected")
	}

	if !strings.HasPrefix(args[0], "--") {
		return nil, errors.New("add: first arguement must be [--category]")
	}

	entry.Category = strings.TrimLeft(args[0], "-")
	if entry.Category == "" {
		return nil, errors.New("add: --category cannot be empty string")
	}

	for _, arg := range args[1:] {
		val, err := strconv.Atoi(arg)
		if err != nil {
			return nil, err
		}

		entry.Amount += val
	}

	note, err := ReadInput("add note? [leave blank if no]:")
	if err != nil {
		if !errors.Is(err, io.EOF) {
			return nil, err
		}
	}
	entry.Note = note

	entry.Date = time.Now().Format(time.DateOnly)

	return entry, nil
}
