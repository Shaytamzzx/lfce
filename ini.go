package main

import (
	"fmt"
	"strings"
)

// checkINI validates INI syntax: [sections], key = value lines,
// duplicate keys inside a section.
func checkINI(lines []string) []Finding {
	var findings []Finding
	section := ""
	seenKeys := map[string]int{}
	seenSections := map[string]int{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ";") ||
			strings.HasPrefix(trimmed, "#") {
			continue
		}

		if strings.HasPrefix(trimmed, "[") {
			if !strings.HasSuffix(trimmed, "]") || len(trimmed) < 3 {
				findings = append(findings, Finding{
					Line: i + 1, Text: trimmed,
					Message: "malformed section header, expected [name]",
				})
				continue
			}
			section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if section == "" {
				findings = append(findings, Finding{
					Line: i + 1, Text: trimmed,
					Message: "empty section name",
				})
				continue
			}
			if first, dup := seenSections[section]; dup {
				findings = append(findings, Finding{
					Line: i + 1, Text: trimmed,
					Message: fmt.Sprintf("duplicate section [%s] (first defined on line %d)", section, first),
				})
			} else {
				seenSections[section] = i + 1
			}
			continue
		}

		key, _, ok := splitKeyValue(trimmed)
		if !ok {
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message: "line is not in key = value format",
			})
			continue
		}
		if key == "" {
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message: "empty key",
			})
			continue
		}

		id := section + "\x00" + key
		if first, dup := seenKeys[id]; dup {
			where := "at the top level"
			if section != "" {
				where = fmt.Sprintf("in section [%s]", section)
			}
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message:    fmt.Sprintf("duplicate key %q %s (first defined on line %d)", key, where, first),
				Suggestion: "remove one of them; the later value usually wins",
			})
		} else {
			seenKeys[id] = i + 1
		}
	}

	return findings
}

// checkEnv validates .env syntax: KEY=value lines, legal variable
// names, duplicate keys, unquoted values containing spaces.
func checkEnv(lines []string) []Finding {
	var findings []Finding
	seen := map[string]int{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "export ")

		key, value, ok := splitKeyValue(trimmed)
		if !ok {
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message: "line is not in KEY=value format",
			})
			continue
		}
		if !validEnvName(key) {
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message: fmt.Sprintf("invalid variable name %q: use letters, digits and underscores, and do not start with a digit", key),
			})
			continue
		}
		if first, dup := seen[key]; dup {
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message:    fmt.Sprintf("duplicate variable %q (first defined on line %d)", key, first),
				Suggestion: "remove one of them; the later value usually wins",
			})
		} else {
			seen[key] = i + 1
		}

		v := strings.TrimSpace(value)
		quoted := len(v) >= 2 &&
			((v[0] == '"' && v[len(v)-1] == '"') ||
				(v[0] == '\'' && v[len(v)-1] == '\''))
		if !quoted && strings.Contains(v, " ") {
			findings = append(findings, Finding{
				Line: i + 1, Text: trimmed,
				Message:    "value contains spaces but is not quoted",
				Suggestion: fmt.Sprintf("wrap it in quotes, e.g. %s=%q", key, v),
			})
		}
	}

	return findings
}

func splitKeyValue(line string) (key, value string, ok bool) {
	idx := strings.IndexAny(line, "=:")
	if idx < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:idx]),
		strings.TrimSpace(line[idx+1:]), true
}

func validEnvName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		isLetter := r == '_' ||
			(r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
		isDigit := r >= '0' && r <= '9'
		if isLetter || (isDigit && i > 0) {
			continue
		}
		return false
	}
	return true
}
