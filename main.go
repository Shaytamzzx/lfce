package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	format := ""

	if len(args) >= 2 && args[0] == "--format" {
		format = strings.ToLower(args[1])
		args = args[2:]
	}

	if len(args) < 1 {
		fmt.Println("usage: lfce [--format FORMAT] <config-file>")
		fmt.Println("formats: hyprland,json,toml,ini,env")
		return
	}

	path := args[0]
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

func checkHyprland(lines []string) []string {
	var findings []string
	var sectionStack []string

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if strings.HasSuffix(trimmed, "{") {
			name := strings.TrimSpace(strings.TrimSuffix(trimmed, "{"))
			name = strings.ReplaceAll(name, ":", ".")
			sectionStack = append(sectionStack, name)

			path := strings.Join(sectionStack, ".")
			_, known := hyprlandSections[path]

			parentKnown := len(sectionStack) == 1
			if len(sectionStack) > 1 {
				parent := strings.Join(sectionStack[:len(sectionStack)-1], ".")
				_, parentKnown = hyprlandSections[parent]
			}

			if !known && parentKnown && !hyprlandSpecialSections[sectionStack[0]] {
				msg := fmt.Sprintf("%d# %s\n   unknown section %q", i+1, trimmed, path)
				if s := suggest(path, hyprlandSectionNames()); s != "" {
					msg += fmt.Sprintf("\n   suggestion: change %q to %q", path, s)
				}
				findings = append(findings, msg)
			}
			continue
		}

		if trimmed == "}" {
			if len(sectionStack) > 0 {
				sectionStack = sectionStack[:len(sectionStack)-1]
			}
			continue
		}

		section := strings.Join(sectionStack, ".")

		if !strings.Contains(trimmed, "=") {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   line is not in key = value format", i+1, trimmed))
			continue
		}

		parts := strings.SplitN(trimmed, "=", 2)
		key := strings.TrimSpace(parts[0])

		if strings.HasPrefix(key, "$") {
			continue
		}

		if len(sectionStack) > 0 && hyprlandSpecialSections[sectionStack[0]] {
			continue
		}

		if strings.Contains(key, ":") {
			keyParts := strings.Split(key, ":")
			option := keyParts[len(keyParts)-1]
			optionSection := strings.Join(keyParts[:len(keyParts)-1], ".")
			if section != "" {
				optionSection = section + "." + optionSection
			}

			keys, known := hyprlandSections[optionSection]
			if !known {
				msg := fmt.Sprintf("%d# %s\n   unknown section %q",
					i+1, trimmed, optionSection)
				if s := suggest(optionSection, hyprlandSectionNames()); s != "" {
					msg += fmt.Sprintf("\n   suggestion: change %q to %q",
						optionSection, s)
				}
				findings = append(findings, msg)
			} else if !keys[option] {
				msg := fmt.Sprintf("%d# %s\n   unknown key %q in section %q",
					i+1, trimmed, option, optionSection)
				if s := suggest(option, keys); s != "" {
					msg += fmt.Sprintf("\n   suggestion: change %q to %q", option, s)
				}
				findings = append(findings, msg)
			}
			continue
		}

		if section == "" {
			if !hyprlandKeywords[key] && !isHyprlandBindKeyword(key) {
				msg := fmt.Sprintf("%d# %s\n   unknown keyword %q", i+1, trimmed, key)
				if s := suggest(key, hyprlandKeywords); s != "" {
					msg += fmt.Sprintf("\n   suggestion: change %q to %q", key, s)
				}
				findings = append(findings, msg)
			}
			continue
		}

		if keys, known := hyprlandSections[section]; known && !keys[key] {
			msg := fmt.Sprintf("%d# %s\n   unknown key %q in section %q",
				i+1, trimmed, key, section)
			if s := suggest(key, keys); s != "" {
				msg += fmt.Sprintf("\n   suggestion: change %q to %q", key, s)
			}
			findings = append(findings, msg)
		}
	}

	return findings
}

func detectFormat(path string) string {
	p := strings.ToLower(path)
	switch {
	case strings.Contains(p, "hyprland") || strings.Contains(p, "/hypr/"):
		return "hyprland"
	case strings.HasSuffix(p, ".json") || strings.HasSuffix(p, ".jsonc"):
		return "json"
	case strings.HasSuffix(p, ".toml"):
		return "toml"
	case strings.HasSuffix(p, ".ini"):
		return "ini"
	case strings.HasSuffix(p, ".env") || strings.HasSuffix(p, "/.env"):
		return "env"
	default:
		return "unknown"
	}
}

func suggest(key string, known map[string]bool) string {
	best := ""
	bestDist := 4
	for candidate := range known {
		d := distance(key, candidate)
		if d < bestDist {
			bestDist = d
			best = candidate
		}
	}
	return best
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
