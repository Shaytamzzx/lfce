package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	tomlBareKey  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	tomlNumber   = regexp.MustCompile(`^[+-]?(\d(_?\d)*)(\.\d(_?\d)*)?([eE][+-]?\d(_?\d)*)?$`)
	tomlHex      = regexp.MustCompile(`^0x[0-9A-Fa-f](_?[0-9A-Fa-f])*$`)
	tomlOctal    = regexp.MustCompile(`^0o[0-7](_?[0-7])*$`)
	tomlBinary   = regexp.MustCompile(`^0b[01](_?[01])*$`)
	tomlDateTime = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([Tt ]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})?)?$`)
	tomlTime     = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}(\.\d+)?$`)
)

// checkTOML validates TOML structure: tables, key = value pairs,
// duplicate keys/tables, and value syntax.
func checkTOML(lines []string) []Finding {
	var findings []Finding
	seenKeys := map[string]int{}
	seenTables := map[string]int{}
	arrayCounts := map[string]int{}
	table := ""
	scope := ""

	pending := ""
	pendingLine := 0
	triple := ""

	for i, raw := range lines {
		line := raw
		if triple == "" {
			line = stripTOMLComment(line)
		}
		if pending == "" && strings.TrimSpace(line) == "" {
			continue
		}
		if pending == "" {
			pendingLine = i + 1
		}
		if pending != "" {
			pending += "\n"
		}
		pending += line

		// Track multiline strings (""" or ''').
		for _, delim := range []string{`"""`, `'''`} {
			if strings.Count(pending, delim)%2 == 1 {
				triple = delim
			}
		}
		if triple != "" && strings.Count(pending, triple)%2 == 0 {
			triple = ""
		}
		if triple != "" || tomlDepth(pending) > 0 {
			continue
		}

		logical := strings.TrimSpace(pending)
		pending = ""
		lineNo := pendingLine

		// Table headers: [table] or [[array-table]]
		if strings.HasPrefix(logical, "[") {
			arrayTable := strings.HasPrefix(logical, "[[")
			inner := ""
			if arrayTable && strings.HasSuffix(logical, "]]") {
				inner = logical[2 : len(logical)-2]
			} else if !arrayTable && strings.HasSuffix(logical, "]") {
				inner = logical[1 : len(logical)-1]
			} else {
				findings = append(findings, Finding{
					Line: lineNo, Text: logical,
					Message: "malformed table header, expected [name] or [[name]]",
				})
				continue
			}
			name, ok := parseTOMLKeyPath(inner)
			if !ok {
				findings = append(findings, Finding{
					Line: lineNo, Text: logical,
					Message: fmt.Sprintf("invalid table name %q", inner),
				})
				continue
			}
			table = name
			if arrayTable {
				arrayCounts[name]++
				scope = fmt.Sprintf("%s#%d", name, arrayCounts[name])
			} else {
				scope = name
				if first, dup := seenTables[name]; dup {
					findings = append(findings, Finding{
						Line: lineNo, Text: logical,
						Message: fmt.Sprintf("duplicate table [%s] (first defined on line %d)", name, first),
					})
				} else {
					seenTables[name] = lineNo
				}
			}
			continue
		}

		// key = value
		eq := indexOutsideQuotes(logical, '=')
		if eq < 0 {
			findings = append(findings, Finding{
				Line: lineNo, Text: logical,
				Message: "line is not in key = value format",
			})
			continue
		}
		key, ok := parseTOMLKeyPath(logical[:eq])
		if !ok {
			findings = append(findings, Finding{
				Line: lineNo, Text: logical,
				Message: fmt.Sprintf("invalid key %q", strings.TrimSpace(logical[:eq])),
			})
			continue
		}
		value := strings.TrimSpace(logical[eq+1:])

		id := scope + "\x00" + key
		if first, dup := seenKeys[id]; dup {
			where := "at the top level"
			if table != "" {
				where = fmt.Sprintf("in table [%s]", table)
			}
			findings = append(findings, Finding{
				Line: lineNo, Text: logical,
				Message: fmt.Sprintf("duplicate key %q %s (first defined on line %d)", key, where, first),
			})
		} else {
			seenKeys[id] = lineNo
		}

		if msg := validateTOMLValue(value); msg != "" {
			findings = append(findings, Finding{
				Line: lineNo, Text: logical, Message: msg,
			})
		}
	}

	if strings.TrimSpace(pending) != "" {
		findings = append(findings, Finding{
			Line: pendingLine, Text: strings.TrimSpace(pending),
			Message: "unexpected end of file: a string, array, or inline table is not closed",
		})
	}

	return findings
}

func validateTOMLValue(v string) string {
	if v == "" {
		return "missing value after ="
	}
	switch {
	case strings.HasPrefix(v, `"""`) || strings.HasPrefix(v, `'''`):
		delim := v[:3]
		if len(v) < 6 || !strings.HasSuffix(v, delim) {
			return "unterminated multiline string"
		}
		return ""
	case strings.HasPrefix(v, `"`):
		if _, err := strconv.Unquote(v); err != nil {
			return fmt.Sprintf("invalid string %s", v)
		}
		return ""
	case strings.HasPrefix(v, `'`):
		if len(v) < 2 || !strings.HasSuffix(v, `'`) ||
			strings.Contains(v[1:len(v)-1], `'`) {
			return fmt.Sprintf("invalid literal string %s", v)
		}
		return ""
	case strings.HasPrefix(v, "["):
		if !strings.HasSuffix(v, "]") {
			return "array is not closed with ]"
		}
		inner := strings.TrimSpace(v[1 : len(v)-1])
		if inner == "" {
			return ""
		}
		for _, item := range splitTopLevel(inner) {
			item = strings.TrimSpace(item)
			if item == "" {
				continue // trailing comma
			}
			if msg := validateTOMLValue(item); msg != "" {
				return msg
			}
		}
		return ""
	case strings.HasPrefix(v, "{"):
		if !strings.HasSuffix(v, "}") {
			return "inline table is not closed with }"
		}
		inner := strings.TrimSpace(v[1 : len(v)-1])
		if inner == "" {
			return ""
		}
		seen := map[string]bool{}
		for _, pair := range splitTopLevel(inner) {
			eq := indexOutsideQuotes(pair, '=')
			if eq < 0 {
				return fmt.Sprintf("inline table entry %q is not key = value",
					strings.TrimSpace(pair))
			}
			key, ok := parseTOMLKeyPath(pair[:eq])
			if !ok {
				return fmt.Sprintf("invalid key %q in inline table",
					strings.TrimSpace(pair[:eq]))
			}
			if seen[key] {
				return fmt.Sprintf("duplicate key %q in inline table", key)
			}
			seen[key] = true
			if msg := validateTOMLValue(strings.TrimSpace(pair[eq+1:])); msg != "" {
				return msg
			}
		}
		return ""
	case v == "true" || v == "false":
		return ""
	case v == "inf" || v == "+inf" || v == "-inf" ||
		v == "nan" || v == "+nan" || v == "-nan":
		return ""
	case tomlNumber.MatchString(v) || tomlHex.MatchString(v) ||
		tomlOctal.MatchString(v) || tomlBinary.MatchString(v) ||
		tomlDateTime.MatchString(v) || tomlTime.MatchString(v):
		return ""
	case v == "yes" || v == "no" || v == "on" || v == "off":
		return fmt.Sprintf("invalid value %q: TOML booleans are only true and false", v)
	default:
		return fmt.Sprintf("invalid value %q: strings must be quoted, e.g. \"%s\"", v, v)
	}
}

func parseTOMLKeyPath(s string) (string, bool) {
	parts := splitTopLevelDots(strings.TrimSpace(s))
	if len(parts) == 0 {
		return "", false
	}
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		switch {
		case tomlBareKey.MatchString(part):
			normalized = append(normalized, part)
		case strings.HasPrefix(part, `"`):
			unquoted, err := strconv.Unquote(part)
			if err != nil {
				return "", false
			}
			normalized = append(normalized, unquoted)
		case strings.HasPrefix(part, `'`) && strings.HasSuffix(part, `'`) &&
			len(part) >= 2:
			normalized = append(normalized, part[1:len(part)-1])
		default:
			return "", false
		}
	}
	return strings.Join(normalized, "."), true
}

func stripTOMLComment(line string) string {
	inBasic, inLiteral := false, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\\':
			if inBasic {
				i++
			}
		case '"':
			if !inLiteral {
				inBasic = !inBasic
			}
		case '\'':
			if !inBasic {
				inLiteral = !inLiteral
			}
		case '#':
			if !inBasic && !inLiteral {
				return line[:i]
			}
		}
	}
	return line
}

func tomlDepth(s string) int {
	depth := 0
	inBasic, inLiteral := false, false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if inBasic {
				i++
			}
		case '"':
			if !inLiteral {
				inBasic = !inBasic
			}
		case '\'':
			if !inBasic {
				inLiteral = !inLiteral
			}
		case '[', '{':
			if !inBasic && !inLiteral {
				depth++
			}
		case ']', '}':
			if !inBasic && !inLiteral {
				depth--
			}
		}
	}
	return depth
}

func indexOutsideQuotes(s string, target byte) int {
	inBasic, inLiteral := false, false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if inBasic {
				i++
			}
		case '"':
			if !inLiteral {
				inBasic = !inBasic
			}
		case '\'':
			if !inBasic {
				inLiteral = !inLiteral
			}
		default:
			if s[i] == target && !inBasic && !inLiteral {
				return i
			}
		}
	}
	return -1
}

func splitTopLevel(s string) []string {
	return splitOutside(s, ',')
}

func splitTopLevelDots(s string) []string {
	return splitOutside(s, '.')
}

func splitOutside(s string, sep byte) []string {
	var parts []string
	depth := 0
	inBasic, inLiteral := false, false
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if inBasic {
				i++
			}
		case '"':
			if !inLiteral {
				inBasic = !inBasic
			}
		case '\'':
			if !inBasic {
				inLiteral = !inLiteral
			}
		case '[', '{':
			if !inBasic && !inLiteral {
				depth++
			}
		case ']', '}':
			if !inBasic && !inLiteral {
				depth--
			}
		default:
			if s[i] == sep && depth == 0 && !inBasic && !inLiteral {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}
