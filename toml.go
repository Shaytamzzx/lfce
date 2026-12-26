package main

import (
	"errors"
	"strings"

	"github.com/BurntSushi/toml"
)

// checkTOML uses the BurntSushi TOML parser instead of judging
// TOML grammar ourselves. The parser already rejects duplicate
// keys, duplicate tables, unquoted strings and invalid values.
func checkTOML(data []byte) []Finding {
	lines := strings.Split(string(data), "\n")

	var decoded map[string]any
	if _, err := toml.Decode(string(data), &decoded); err != nil {
		lineNo := 0
		column := 0
		var parseErr toml.ParseError
		if errors.As(err, &parseErr) {
			lineNo = parseErr.Position.Line
			column = parseErr.Position.Col
		}
		text := ""
		if lineNo >= 1 && lineNo <= len(lines) {
			text = strings.TrimSpace(lines[lineNo-1])
		}
		return []Finding{{
			Line:    lineNo,
			Column:  column,
			Text:    text,
			Message: "invalid TOML: " + err.Error(),
		}}
	}
	return nil
}
