package main

import (
	"fmt"
	"strings"
)

// checkINI validates INI syntax: [sections], key = value lines,
// duplicate keys inside a section.
func checkINI(lines []string) []string {
	var findings []string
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
				findings = append(findings, fmt.Sprintf(
					"%d# %s\n   malformed section header, expected [name]",
					i+1, trimmed))
				continue
			}
			section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if section == "" {
				findings = append(findings, fmt.Sprintf(
					"%d# %s\n   empty section name", i+1, trimmed))
				continue
			}
			if first, dup := seenSections[section]; dup {
				findings = append(findings, fmt.Sprintf(
					"%d# %s\n   duplicate section [%s] (first defined on line %d)",
					i+1, trimmed, section, first))
			} else {
				seenSections[section] = i + 1
			}
			continue
		}

		key, _, ok := splitKeyValue(trimmed)
		if !ok {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   line is not in key = value format", i+1, trimmed))
			continue
		}
		if key == "" {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   empty key", i+1, trimmed))
			continue
		}

		id := section + "\x00" + key
		if first, dup := seenKeys[id]; dup {
			where := "at the top level"
			if section != "" {
				where = fmt.Sprintf("in section [%s]", section)
			}
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   duplicate key %q %s (first defined on line %d)\n   suggestion: remove one of them; the later value usually wins",
				i+1, trimmed, key, where, first))
		} else {
			seenKeys[id] = i + 1
		}
	}

	return findings
}

// checkEnv validates .env syntax: KEY=value lines, legal variable
// names, duplicate keys, unquoted values containing spaces.
func checkEnv(lines []string) []string {
	var findings []string
	seen := map[string]int{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "export ")

		key, value, ok := splitKeyValue(trimmed)
		if !ok {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   line is not in KEY=value format", i+1, trimmed))
			continue
		}
		if !validEnvName(key) {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   invalid variable name %q: use letters, digits and underscores, and do not start with a digit",
				i+1, trimmed, key))
			continue
		}
		if first, dup := seen[key]; dup {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   duplicate variable %q (first defined on line %d)\n   suggestion: remove one of them; the later value usually wins",
				i+1, trimmed, key, first))
		} else {
			seen[key] = i + 1
		}

		v := strings.TrimSpace(value)
		quoted := len(v) >= 2 &&
			((v[0] == '"' && v[len(v)-1] == '"') ||
				(v[0] == '\'' && v[len(v)-1] == '\''))
		if !quoted && strings.Contains(v, " ") {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   value contains spaces but is not quoted\n   suggestion: wrap it in quotes, e.g. %s=\"%s\"",
				i+1, trimmed, key, v))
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
