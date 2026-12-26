package main

import (
	"strconv"
	"strings"
)

type Finding struct {
	Line       int
	Column     int
	Text       string
	Message    string
	Suggestion string
}

func legacyFindings(old []string) []Finding {
	findings := make([]Finding, 0, len(old))
	for _, item := range old {
		lines := strings.Split(item, "\n")
		head := strings.TrimSpace(lines[0])
		finding := Finding{Text: head}

		if lineText, command, found := strings.Cut(head, "#"); found {
			if lineNo, err := strconv.Atoi(strings.TrimSpace(lineText)); err == nil {
				finding.Line = lineNo
				finding.Text = strings.TrimSpace(command)
			}
		}

		var messages []string
		for _, detail := range lines[1:] {
			detail = strings.TrimSpace(detail)
			if detail == "" {
				continue
			}
			if suggestion, found := strings.CutPrefix(detail, "suggestion:"); found {
				finding.Suggestion = strings.TrimSpace(suggestion)
			} else {
				messages = append(messages, detail)
			}
		}
		finding.Message = strings.Join(messages, " ")
		findings = append(findings, finding)
	}
	return findings
}
