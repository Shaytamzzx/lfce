package main

import (
	"fmt"
	"regexp"
	"strings"
)

// checkLua is a light checker for Lua configs such as hyprland.lua.
// It catches the mistakes that actually break a Lua config at load time:
// unbalanced brackets, unterminated strings, likely typos in hl.* calls,
// and the same key bound twice. Unknown hl.* names are left alone unless
// they look like a typo of a known one, so new Hyprland API additions
// never turn into false positives.
func checkLua(lines []string) []Finding {
	var findings []Finding
	add := func(line int, msg string) {
		text := ""
		if line >= 1 && line <= len(lines) {
			text = strings.TrimSpace(lines[line-1])
		}
		findings = append(findings, Finding{Line: line, Text: text, Message: msg})
	}

	type openBracket struct {
		ch   byte
		line int
	}
	var stack []openBracket
	closing := map[byte]byte{')': '(', '}': '{', ']': '['}
	binds := map[string]int{}

	for i, raw := range lines {
		lineNo := i + 1
		code := stripLuaComment(raw)

		// Bracket balance, ignoring brackets inside strings.
		inString := byte(0)
		for j := 0; j < len(code); j++ {
			ch := code[j]
			if inString != 0 {
				if ch == '\\' {
					j++
				} else if ch == inString {
					inString = 0
				}
				continue
			}
			switch ch {
			case '"', '\'':
				inString = ch
			case '(', '{', '[':
				stack = append(stack, openBracket{ch, lineNo})
			case ')', '}', ']':
				if len(stack) == 0 {
					add(lineNo, fmt.Sprintf("closing %q without a matching opening bracket", string(ch)))
				} else if top := stack[len(stack)-1]; top.ch != closing[ch] {
					add(lineNo, fmt.Sprintf("closing %q does not match %q opened on line %d", string(ch), string(top.ch), top.line))
					stack = stack[:len(stack)-1]
				} else {
					stack = stack[:len(stack)-1]
				}
			}
		}
		if inString != 0 {
			add(lineNo, "unterminated string: missing closing quote")
		}

		// Likely typos in hl.* calls, e.g. hl.bnid or hl.dsp.exec_cdm.
		for _, m := range luaHLCall.FindAllStringSubmatch(code, -1) {
			name := m[1]
			if luaKnownHL[name] {
				continue
			}
			if suggestion := suggestLuaName(name); suggestion != "" {
				add(lineNo, fmt.Sprintf("possible typo: unknown hl.%s, suggestion: change %q to %q", name, "hl."+name, "hl."+suggestion))
			}
		}

		// The same key bound twice: the later bind silently wins.
		if m := luaBindKeys.FindStringSubmatch(code); m != nil {
			keys := normalizeLuaKeys(m[1])
			if keys != "" {
				if first, seen := binds[keys]; seen {
					add(lineNo, fmt.Sprintf("key %q is already bound on line %d, this bind overrides it", keys, first))
				} else {
					binds[keys] = lineNo
				}
			}
		}
	}

	for _, open := range stack {
		add(open.line, fmt.Sprintf("unclosed %q: opened here but never closed", string(open.ch)))
	}
	return findings
}

var luaHLCall = regexp.MustCompile(`\bhl\.([A-Za-z_][A-Za-z0-9_.]*)`)

// First string argument of hl.bind(...), including "A" .. " + B" joins.
var luaBindKeys = regexp.MustCompile(`\bhl\.bind\(\s*((?:"[^"]*"|'[^']*')(?:\s*\.\.\s*(?:"[^"]*"|'[^']*'))*)`)

var luaStringPart = regexp.MustCompile(`"([^"]*)"|'([^']*)'`)

func normalizeLuaKeys(expr string) string {
	var parts []string
	for _, m := range luaStringPart.FindAllStringSubmatch(expr, -1) {
		if m[1] != "" {
			parts = append(parts, m[1])
		} else {
			parts = append(parts, m[2])
		}
	}
	keys := strings.Join(parts, "")
	keys = strings.ReplaceAll(keys, " ", "")
	return strings.ToUpper(keys)
}

// stripLuaComment removes a -- comment, respecting quoted strings.
func stripLuaComment(line string) string {
	inString := byte(0)
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inString != 0 {
			if ch == '\\' {
				i++
			} else if ch == inString {
				inString = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			inString = ch
		} else if ch == '-' && i+1 < len(line) && line[i+1] == '-' {
			return line[:i]
		}
	}
	return line
}

// Names seen in real hyprland.lua configs. Only used for typo
// suggestions, never to reject an unknown name outright.
var luaKnownHL = map[string]bool{
	"bind": true, "unbind": true, "config": true, "monitor": true,
	"env": true, "on": true, "exec": true, "exec_once": true, "windowrule": true,
	"layerrule": true, "animation": true, "bezier": true, "gesture": true,
	"device": true, "permission": true, "workspace": true, "source": true,
	"dsp.focus": true, "dsp.exec_cmd": true, "dsp.window.move": true,
	"dsp.window.close": true, "dsp.window.float": true,
	"dsp.window.fullscreen": true, "dsp.workspace.move": true,
}

func suggestLuaName(name string) string {
	best, bestDist := "", 1<<30
	for known := range luaKnownHL {
		if d := luaLevenshtein(name, known); d < bestDist {
			best, bestDist = known, d
		}
	}
	limit := len(name) / 3
	if limit < 2 {
		limit = 2
	}
	if bestDist <= limit {
		return best
	}
	return ""
}

func luaLevenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := []int{i}
		for j := 1; j <= len(rb); j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			cur = append(cur, luaMin3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost))
		}
		prev = cur
	}
	return prev[len(rb)]
}

func luaMin3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
