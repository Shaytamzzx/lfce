package main

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// checkYAML uses the yaml.v3 parser, the same YAML engine used by
// Kubernetes and Docker, instead of judging YAML grammar ourselves.
// On top of parsing, lfce still reports duplicate keys, which the
// parser accepts silently but which are almost always a mistake
// in a config file.
func checkYAML(data []byte) []Finding {
	lines := strings.Split(string(data), "\n")
	dec := yaml.NewDecoder(bytes.NewReader(data))

	var findings []Finding
	for {
		var doc yaml.Node
		err := dec.Decode(&doc)
		if err == io.EOF {
			break
		}
		if err != nil {
			findings = append(findings, yamlErrorFinding(err, lines))
			break
		}
		findings = append(findings, yamlDuplicateKeys(&doc, lines)...)
	}
	return findings
}

func yamlErrorFinding(err error, lines []string) Finding {
	msg := err.Error()
	// Parser errors look like: yaml: line 4: found character '\t' ...
	lineNo := 0
	if rest, ok := strings.CutPrefix(msg, "yaml: line "); ok {
		if num, _, found := strings.Cut(rest, ":"); found {
			if n, convErr := strconv.Atoi(strings.TrimSpace(num)); convErr == nil {
				lineNo = n
			}
		}
	}
	text := ""
	if lineNo >= 1 && lineNo <= len(lines) {
		text = strings.TrimSpace(lines[lineNo-1])
	}
	return Finding{
		Line:    lineNo,
		Text:    text,
		Message: "invalid YAML: " + msg,
	}
}

func yamlDuplicateKeys(node *yaml.Node, lines []string) []Finding {
	if node == nil {
		return nil
	}
	var findings []Finding
	if node.Kind == yaml.MappingNode {
		seen := map[string]int{}
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i]
			name := key.Value
			// Merge keys (<<) may repeat on purpose.
			if name == "<<" {
				continue
			}
			if first, dup := seen[name]; dup {
				text := ""
				if key.Line >= 1 && key.Line <= len(lines) {
					text = strings.TrimSpace(lines[key.Line-1])
				}
				findings = append(findings, Finding{
					Line:    key.Line,
					Column:  key.Column,
					Text:    text,
					Message: fmt.Sprintf("duplicate key %q, first defined on line %d", name, first),
				})
			} else {
				seen[name] = key.Line
			}
		}
	}
	for _, child := range node.Content {
		findings = append(findings, yamlDuplicateKeys(child, lines)...)
	}
	return findings
}
