package main

import (
	"strings"
	"testing"
)

func TestValidControl(t *testing.T) {
	input := `Source: hello
Maintainer: Jane Doe <jane@example.com>

Package: hello
Architecture: any
Description: greeting tool
 Prints a greeting.
`
	stanzas, err := parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if problems := check(stanzas); len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func TestMissingMaintainer(t *testing.T) {
	input := "Source: hello\n\nPackage: hello\nArchitecture: any\nDescription: x\n"
	stanzas, err := parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	problems := check(stanzas)
	if len(problems) != 1 || problems[0] != "stanza 1: missing Maintainer" {
		t.Fatalf("unexpected problems: %v", problems)
	}
}
