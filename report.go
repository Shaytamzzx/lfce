package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func printReport(path, format string, findings []string) {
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
			lines := strings.Split(finding, "\n")
			head := strings.TrimSpace(lines[0])
			lineNo, command, found := strings.Cut(head, "#")
			if found {
				fmt.Printf("(%d) Line %s: %s\n",
					i+1, strings.TrimSpace(lineNo), strings.TrimSpace(command))
			} else {
				fmt.Printf("(%d) %s\n", i+1, head)
			}
			if len(lines) > 1 {
				details := make([]string, 0, len(lines)-1)
				for _, detail := range lines[1:] {
					detail = strings.TrimSpace(detail)
					if detail != "" {
						details = append(details, detail)
					}
				}
				if len(details) > 0 {
					fmt.Printf("    [%s]\n", strings.Join(details, " "))
				}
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
