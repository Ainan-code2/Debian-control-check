package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func parse(r io.Reader) ([]map[string]bool, error) {
	var stanzas []map[string]bool
	var current map[string]bool
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.TrimSpace(line) == "":
			current = nil
		case strings.HasPrefix(line, "#"), line[0] == ' ', line[0] == '\t':
			continue
		default:
			name, _, found := strings.Cut(line, ":")
			if !found {
				return nil, fmt.Errorf("invalid line: %q", line)
			}
			if current == nil {
				current = map[string]bool{}
				stanzas = append(stanzas, current)
			}
			current[strings.ToLower(name)] = true
		}
	}
	return stanzas, scanner.Err()
}

func check(stanzas []map[string]bool) []string {
	if len(stanzas) < 2 {
		return []string{"need a source stanza and at least one package stanza"}
	}
	var problems []string
	for i, s := range stanzas {
		required := []string{"Package", "Architecture", "Description"}
		if i == 0 {
			required = []string{"Source", "Maintainer"}
		}
		for _, field := range required {
			if !s[strings.ToLower(field)] {
				problems = append(problems, fmt.Sprintf("stanza %d: missing %s", i+1, field))
			}
		}
	}
	return problems
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: control-check <path>")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	stanzas, err := parse(file)
	if err != nil {
		log.Fatal(err)
	}
	problems := check(stanzas)
	for _, p := range problems {
		fmt.Println(p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Println("No missing fields found.")
}
