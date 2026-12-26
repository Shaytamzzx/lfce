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

	fmt.Println("checking config:", path)
	fmt.Println("format:", format)

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("failed to read config:", err)
		os.Exit(2)
	}

	var findings []string
	switch format {
	case "hyprland":
		findings = checkHyprland(strings.Split(string(data), "\n"))
	case "json":
		findings = checkJSON(data)
	case "ini":
		findings = checkINI(strings.Split(string(data), "\n"))
	case "env":
		findings = checkEnv(strings.Split(string(data), "\n"))
	case "toml":
		findings = checkTOML(strings.Split(string(data), "\n"))
	case "lua":
		findings = checkLua(strings.Split(string(data), "\n"))
	case "yaml":
		findings = checkYAML(strings.Split(string(data), "\n"))
	case "sshd":
		findings = checkSSHD(strings.Split(string(data), "\n"))
	case "systemd":
		findings = checkSystemd(strings.Split(string(data), "\n"))
	case "nginx":
		findings = checkNginx(strings.Split(string(data), "\n"))
	default:
		fmt.Printf("unsupported format %q: lfce cannot check this file yet\n", format)
		fmt.Println("hint: force a checker with --format hyprland or --format json")
		os.Exit(2)
	}

	if len(findings) == 0 {
		fmt.Printf("success: no errors found in %s\n", path)
		return
	}

	fmt.Printf("found %d error(s) in %s\n", len(findings), path)
	fmt.Printf("# %s\n", path)
	for _, finding := range findings {
		fmt.Println(finding)
	}
	os.Exit(1)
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

func checkHyprland(lines []string) []string {
	var findings []string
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

			if parentKnown && !known {
				msg := fmt.Sprintf("%d# %s\n   unknown section %q", lineNo, trimmed, name)
				if suggestion := suggest(name, hyprlandSectionCandidates()); suggestion != "" {
					msg += fmt.Sprintf("\n   suggestion: change %q to %q", name, suggestion)
				}
				findings = append(findings, msg)
			}

			sectionStack = append(sectionStack, name)
			knownStack = append(knownStack, parentKnown && known)
			continue
		}

		if !strings.Contains(trimmed, "=") {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   line is not in key = value format", lineNo, trimmed))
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
			msg := fmt.Sprintf("%d# %s\n   unknown keyword %q", lineNo, trimmed, key)
			if suggestion := suggest(key, hyprlandKeywordCandidates()); suggestion != "" {
				msg += fmt.Sprintf("\n   suggestion: change %q to %q", key, suggestion)
			}
			findings = append(findings, msg)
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

		msg := fmt.Sprintf("%d# %s\n   unknown key %q in section %q",
			lineNo, trimmed, keyName, keySection)
		if suggestion := suggest(keyName, mapKeys(knownKeys)); suggestion != "" {
			msg += fmt.Sprintf("\n   suggestion: change %q to %q", keyName, suggestion)
		}
		findings = append(findings, msg)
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
