// Package cli
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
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

	cmd := words[0]
	args := make([]string, len(words[1:]))

	i := 0
	for _, word := range words[1:] {
		trimmed := strings.TrimSpace(word)
		if trimmed == "" {
			continue
		}
		args[i] = trimmed
		i++
	}

	return cmd, args
}

func ReadCommand() (string, error) {
	s := bufio.NewScanner(os.Stdin)

	fmt.Print("> ")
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
