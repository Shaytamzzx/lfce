package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: lfce <config-file>")
		return
	}

	path := os.Args[1]
	fmt.Println("checking config:", path)

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("failed to read config:", err)
		return
	}

	lines := strings.Split(string(data), "\n")

	knownKeys := map[string]bool{
		"gaps_in":     true,
		"gaps_out":    true,
		"border_size": true,
		"layout":      true,
	}
	section := ""
	var findings []string

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasSuffix(trimmed, "{") {
			section = strings.TrimSpace(strings.TrimSuffix(trimmed, "{"))
			continue
		}
		if trimmed == "}" {
			section = ""
			continue
		}

		if !strings.Contains(trimmed, "=") {
			findings = append(findings, fmt.Sprintf(
				"%d# %s\n   line is not in key = value format", i+1, trimmed))
			continue
		}

		parts := strings.SplitN(trimmed, "=", 2)
		key := strings.TrimSpace(parts[0])

		if !knownKeys[key] {
			msg := fmt.Sprintf("%d# %s\n   unknown key %q in section %q",
				i+1, trimmed, key, section)
			if s := suggest(key, knownKeys); s != "" {
				msg += fmt.Sprintf("\n   suggestion: change %q to %q", key, s)
			}
			findings = append(findings, msg)
		}
	}

	if len(findings) == 0 {
		fmt.Printf("success: no errors found in %s\n", path)
		return
	}

	fmt.Printf("found %d error(s) in %s\n", len(findings), path)
	fmt.Printf("# %s\n", path)
	for _, f := range findings {
		fmt.Println(f)
	}
	os.Exit(1)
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
