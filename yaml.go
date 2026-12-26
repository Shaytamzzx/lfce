package main

import (
	"fmt"
	"strings"
)

type yamlFrame struct {
	indent int
	keys   map[string]int
}

func checkYAML(lines []string) []Finding {
	var findings []Finding
	var stack []yamlFrame
	prevIndent := 0
	prevWasKey := false

	for i, raw := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") ||
			trimmed == "---" || trimmed == "..." {
			continue
		}

		indent := 0
		hasTab := false
		for _, r := range raw {
			if r == ' ' {
				indent++
			} else if r == '\t' {
				hasTab = true
				indent++
			} else {
				break
			}
		}
		if hasTab {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message:    "tab used for indentation, YAML forbids tabs",
				Suggestion: "replace tabs with spaces",
			})
			continue
		}

		content := trimmed
		effectiveIndent := indent
		isList := content == "-" || strings.HasPrefix(content, "- ")
		if isList {
			content = strings.TrimSpace(strings.TrimPrefix(content, "-"))
			effectiveIndent = indent + 2
			for len(stack) > 0 && stack[len(stack)-1].indent >= effectiveIndent {
				stack = stack[:len(stack)-1]
			}
			if content == "" {
				prevIndent = effectiveIndent
				prevWasKey = true
				continue
			}
		}

		key, ok := yamlKey(content)
		if !ok {
			if !isList {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: "line is not in key: value format",
				})
			}
			prevIndent = effectiveIndent
			prevWasKey = false
			continue
		}

		if effectiveIndent > prevIndent && !prevWasKey && !isList {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message: "unexpected indentation, this line has no parent key",
			})
		}

		for len(stack) > 0 && stack[len(stack)-1].indent > effectiveIndent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 || stack[len(stack)-1].indent < effectiveIndent {
			stack = append(stack, yamlFrame{indent: effectiveIndent, keys: map[string]int{}})
		}
		frame := &stack[len(stack)-1]
		if first, dup := frame.keys[key]; dup {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message: fmt.Sprintf("duplicate key %q, first defined on line %d", key, first),
			})
		} else {
			frame.keys[key] = lineNo
		}

		prevIndent = effectiveIndent
		prevWasKey = true
	}
	return findings
}

func yamlKey(content string) (string, bool) {
	var key string
	if idx := strings.Index(content, ": "); idx >= 0 {
		key = content[:idx]
	} else if strings.HasSuffix(content, ":") {
		key = strings.TrimSuffix(content, ":")
	} else {
		return "", false
	}
	key = strings.TrimSpace(key)
	key = strings.Trim(key, "\"'")
	if key == "" || strings.ContainsAny(key, "{}[],") {
		return "", false
	}
	return key, true
}
