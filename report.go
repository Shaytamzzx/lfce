package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func printReport(path, format string, findings []Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Line == 0 {
			return false
		}
		if findings[j].Line == 0 {
			return true
		}
		return findings[i].Line < findings[j].Line
	})
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}

	fmt.Printf("Location: %s\n", absPath)
	fmt.Printf("Format: %s\n", format)
	fmt.Printf("Opening and checking > %s\n\n", absPath)

	if len(findings) == 0 {
		fmt.Println(colorText("# No errors found #", "32"))
	} else {
		fmt.Println(colorText("# Errors found! #", "31"))
		fmt.Println("-")
		for i, finding := range findings {
			if finding.Line > 0 {
				fmt.Printf("(%d) Line %d: %s\n", i+1, finding.Line, finding.Text)
			} else {
				fmt.Printf("(%d) %s\n", i+1, finding.Text)
			}
			var details []string
			if finding.Column > 0 {
				details = append(details, fmt.Sprintf("column %d", finding.Column))
			}
			if finding.Message != "" {
				details = append(details, finding.Message)
			}
			if finding.Suggestion != "" {
				details = append(details, "suggestion: "+finding.Suggestion)
			}
			if len(details) > 0 {
				fmt.Printf("    [%s]\n", strings.Join(details, "; "))
			}
		}
	}

	fmt.Println()
	fmt.Println("Disclaimer: This result is not guaranteed to be 100% correct.")
	fmt.Println("Please verify it with official documentation, a trusted forum,")
	fmt.Println("or a qualified professional before applying any changes.")
}

func colorText(text, code string) string {
	if os.Getenv("NO_COLOR") != "" {
		return text
	}
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
