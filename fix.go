package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// applyFixes rewrites unambiguous typo suggestions from findings.
// It only acts on suggestions shaped like: change "old" to "new".
// A backup of the original file is written to path + ".bak" first.
// It returns the findings that could not be fixed automatically.
func applyFixes(path string, data []byte, findings []string) ([]string, int, error) {
	lines := strings.Split(string(data), "\n")
	changed := 0
	var remaining []string

	for _, finding := range findings {
		lineNo, old, replacement, ok := parseSuggestion(finding)
		if !ok || lineNo < 1 || lineNo > len(lines) {
			remaining = append(remaining, finding)
			continue
		}
		before := lines[lineNo-1]
		after := strings.Replace(before, old, replacement, 1)
		if after == before {
			remaining = append(remaining, finding)
			continue
		}
		lines[lineNo-1] = after
		changed++
		fmt.Printf("fixed %d# %s -> %s\n", lineNo, old, replacement)
	}

	if changed == 0 {
		return remaining, 0, nil
	}
	if err := os.WriteFile(path+".bak", data, 0644); err != nil {
		return findings, 0, err
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644); err != nil {
		return findings, 0, err
	}
	fmt.Println("backup written to", path+".bak")
	return remaining, changed, nil
}

func parseSuggestion(finding string) (int, string, string, bool) {
	hash := strings.Index(finding, "#")
	if hash < 1 {
		return 0, "", "", false
	}
	lineNo, err := strconv.Atoi(strings.TrimSpace(finding[:hash]))
	if err != nil {
		return 0, "", "", false
	}
	marker := `suggestion: change "`
	start := strings.Index(finding, marker)
	if start < 0 {
		return 0, "", "", false
	}
	rest := finding[start+len(marker):]
	mid := strings.Index(rest, `" to "`)
	if mid < 0 {
		return 0, "", "", false
	}
	old := rest[:mid]
	rest = rest[mid+len(`" to "`):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		return 0, "", "", false
	}
	return lineNo, old, rest[:end], true
}
