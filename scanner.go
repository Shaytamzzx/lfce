package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func scanCharacters(data []byte) []Finding {
	var findings []Finding
	lines := strings.Split(string(data), "\n")

	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		findings = append(findings, Finding{Line: 1, Text: "<BOM>", Message: "invisible byte order mark at the start of the file", Suggestion: "save the file as UTF-8 without BOM"})
	}

	for i, line := range lines {
		lineNo := i + 1
		column := 0
		for _, r := range line {
			column++
			var problem, suggestion string

			switch {
			case r == utf8.RuneError:
				problem = "invalid UTF-8 character"
				suggestion = "replace it with a valid UTF-8 character"
			case r == '\uFEFF':
				problem = "invisible byte order mark"
				suggestion = "remove the invisible character"
			case r == '\u200B' || r == '\u200C' || r == '\u200D' || r == '\u2060':
				problem = "invisible zero-width character"
				suggestion = "remove the invisible character"
			case r == '\u00A0':
				problem = "non-breaking space"
				suggestion = "replace it with a regular space"
			case r == '“' || r == '”':
				problem = "curly double quote"
				suggestion = "replace it with a straight double quote: \""
			case r == '‘' || r == '’':
				problem = "curly single quote"
				suggestion = "replace it with a straight single quote: '"
			case r == '–' || r == '—':
				problem = "Unicode dash"
				suggestion = "replace it with a regular hyphen: -"
			case unicode.IsControl(r) && r != '\t' && r != '\r':
				problem = fmt.Sprintf("control character U+%04X", r)
				suggestion = "remove the control character"
			}

			if problem != "" {
				findings = append(findings, Finding{
					Line: lineNo, Column: column,
					Text:    strings.TrimSpace(line),
					Message: problem, Suggestion: suggestion,
				})
			}
		}
	}
	return findings
}
