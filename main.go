package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v", "version":
			fmt.Println("lfce", version)
			return
		case "--help", "-h", "help":
			printHelp()
			return
		}
	}

	args := os.Args[1:]
	format := ""
	var positional []string

	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--format" && i+1 < len(args):
			format = strings.ToLower(args[i+1])
			i++
		case strings.HasPrefix(args[i], "--"):
			fmt.Println("unknown option:", args[i])
			fmt.Println("try: lfce --help")
			os.Exit(2)
		default:
			positional = append(positional, args[i])
		}
	}

	if len(positional) != 1 {
		fmt.Println("usage: lfce [--format FORMAT] <config-file>")
		fmt.Println("formats: hyprland, lua, yaml, sshd, systemd, nginx, json, toml, ini, env")
		os.Exit(2)
	}

	path := positional[0]
	if format == "" {
		format = detectFormat(path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("failed to read config:", err)
		os.Exit(2)
	}

	var structured []Finding
	switch format {
	case "hyprland":
		structured = checkHyprland(strings.Split(string(data), "\n"))
	case "json":
		structured = checkJSON(data)
	case "ini":
		structured = checkINI(strings.Split(string(data), "\n"))
	case "env":
		structured = checkEnv(strings.Split(string(data), "\n"))
	case "toml":
		structured = checkTOML(strings.Split(string(data), "\n"))
	case "lua":
		structured = checkLua(strings.Split(string(data), "\n"))
	case "yaml":
		structured = checkYAML(strings.Split(string(data), "\n"))
	case "sshd":
		structured = checkSSHD(strings.Split(string(data), "\n"))
	case "systemd":
		structured = checkSystemd(strings.Split(string(data), "\n"))
	case "nginx":
		structured = checkNginx(strings.Split(string(data), "\n"))
	default:
		fmt.Printf("unsupported format %q: lfce cannot check this file yet\n", format)
		fmt.Println("hint: force a checker with --format hyprland or --format json")
		os.Exit(2)
	}

	structured = append(structured, runOfficialValidator(format, path, strings.Split(string(data), "\n"), structured)...)
	allFindings := append(scanCharacters(data), structured...)
	printReport(path, format, allFindings)
	if len(allFindings) > 0 {
		os.Exit(1)
	}
}

func detectFormat(path string) string {
	base := strings.ToLower(filepath.Base(path))
	lowerPath := strings.ToLower(path)

	switch {
	case strings.HasSuffix(base, ".lua"):
		return "lua"
	case base == "hyprland.conf" || strings.Contains(lowerPath, "/hypr/"):
		return "hyprland"
	case base == ".env" || strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".env"):
		return "env"
	case strings.HasSuffix(base, ".json") || strings.HasSuffix(base, ".jsonc"):
		return "json"
	case strings.HasSuffix(base, ".toml"):
		return "toml"
	case strings.HasSuffix(base, ".ini"):
		return "ini"
	case strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml"):
		return "yaml"
	case base == "sshd_config" || strings.Contains(lowerPath, "/ssh/sshd_config"):
		return "sshd"
	case strings.HasSuffix(base, ".service") || strings.HasSuffix(base, ".timer") ||
		strings.HasSuffix(base, ".socket") || strings.HasSuffix(base, ".mount") ||
		strings.HasSuffix(base, ".automount") || strings.HasSuffix(base, ".path") ||
		strings.HasSuffix(base, ".slice") || strings.HasSuffix(base, ".swap"):
		return "systemd"
	case base == "nginx.conf" || strings.Contains(lowerPath, "/nginx/"):
		return "nginx"
	default:
		return "unknown"
	}
}

func checkHyprland(lines []string) []Finding {
	var findings []Finding
	var sectionStack []string
	var knownStack []bool

	for i, line := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if trimmed == "}" {
			if len(sectionStack) > 0 {
				sectionStack = sectionStack[:len(sectionStack)-1]
				knownStack = knownStack[:len(knownStack)-1]
			}
			continue
		}

		if strings.HasSuffix(trimmed, "{") {
			name := strings.TrimSpace(strings.TrimSuffix(trimmed, "{"))
			name = strings.Fields(name)[0]
			fullName := name
			if len(sectionStack) > 0 && !strings.Contains(name, ".") {
				fullName = strings.Join(sectionStack, ".") + "." + name
			}

			parentKnown := len(knownStack) == 0 || knownStack[len(knownStack)-1]
			_, known := hyprlandSections[fullName]
			if hyprlandSpecialSections[name] || hyprlandSpecialSections[fullName] {
				known = true
			}

			// Only flag section names that look like typos. A
			// completely unknown section may come from a newer
			// Hyprland version or a plugin.
			if parentKnown && !known {
				if suggestion := suggest(name, hyprlandSectionCandidates()); suggestion != "" {
					findings = append(findings, Finding{
						Line: lineNo, Text: trimmed,
						Message:    fmt.Sprintf("possible typo: unknown section %q", name),
						Suggestion: fmt.Sprintf("change %q to %q", name, suggestion),
					})
				}
			}

			sectionStack = append(sectionStack, name)
			knownStack = append(knownStack, parentKnown && known)
			continue
		}

		if !strings.Contains(trimmed, "=") {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message: "line is not in key = value format",
			})
			continue
		}

		parts := strings.SplitN(trimmed, "=", 2)
		key := strings.TrimSpace(parts[0])
		if strings.HasPrefix(key, "$") {
			continue
		}

		section := strings.Join(sectionStack, ".")
		if len(sectionStack) > 0 && !knownStack[len(knownStack)-1] {
			continue
		}
		if len(sectionStack) > 0 && hyprlandSpecialSections[sectionStack[0]] {
			continue
		}

		if section == "" {
			if hyprlandKeywords[key] || isHyprlandBindKeyword(key) {
				continue
			}
			if suggestion := suggest(key, hyprlandKeywordCandidates()); suggestion != "" {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message:    fmt.Sprintf("possible typo: unknown keyword %q", key),
					Suggestion: fmt.Sprintf("change %q to %q", key, suggestion),
				})
			}
			continue
		}

		keySection := section
		keyName := key
		if strings.Contains(key, ":") {
			keyParts := strings.SplitN(key, ":", 2)
			keySection = strings.ReplaceAll(keyParts[0], ":", ".")
			keyName = keyParts[1]
		}

		knownKeys, ok := hyprlandSections[keySection]
		if !ok {
			continue
		}
		if knownKeys[keyName] {
			continue
		}

		if suggestion := suggest(keyName, mapKeys(knownKeys)); suggestion != "" {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message:    fmt.Sprintf("possible typo: unknown key %q in section %q", keyName, keySection),
				Suggestion: fmt.Sprintf("change %q to %q", keyName, suggestion),
			})
		}
	}

	return findings
}

func hyprlandSectionCandidates() []string {
	var candidates []string
	for name := range hyprlandSections {
		if !strings.Contains(name, ".") {
			candidates = append(candidates, name)
		}
	}
	return candidates
}

func hyprlandKeywordCandidates() []string {
	candidates := mapKeys(hyprlandKeywords)
	return append(candidates, "bind")
}

func mapKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	return keys
}

func suggest(word string, candidates []string) string {
	best := ""
	bestDistance := 100
	for _, candidate := range candidates {
		d := distance(word, candidate)
		if d < bestDistance {
			bestDistance = d
			best = candidate
		}
	}
	if bestDistance <= 2 {
		return best
	}
	return ""
}

func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

func printHelp() {
	fmt.Println("lfce - Look For Configuration Errors")
	fmt.Println()
	fmt.Println("usage: lfce [--format <format>] <config-file>")
	fmt.Println()
	fmt.Println("formats: hyprland, lua, yaml, sshd, systemd, nginx, json, toml, ini, env")
	fmt.Println("The format is detected from the file name when --format is not given.")
	fmt.Println()
	fmt.Println("options:")
	fmt.Println("  --format <format>  force a checker instead of auto-detecting")
	fmt.Println("  --version, -v      print version")
	fmt.Println("  --help, -h         print this help")
	fmt.Println()
	fmt.Println("exit codes: 0 = clean, 1 = errors found, 2 = could not check")
}
