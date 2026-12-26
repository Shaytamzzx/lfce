package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// runOfficialValidator asks the format's own tool to check the file,
// when that tool is installed. lfce's own checker still runs either
// way; the validator only adds what lfce cannot know on its own,
// such as completely unknown option names.
func runOfficialValidator(format, path string, lines []string, existing []Finding) []Finding {
	switch format {
	case "sshd":
		return runSSHDValidator(path, lines, existing)
	case "nginx":
		return runNginxValidator(path, lines, existing)
	case "systemd":
		return runSystemdValidator(path, lines, existing)
	default:
		return nil
	}
}

func runSystemdValidator(path string, lines []string, existing []Finding) []Finding {
	bin, err := exec.LookPath("systemd-analyze")
	if err != nil {
		return nil
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, "verify", abs)
	// Ask for English messages so reports read the same everywhere.
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	out, _ := cmd.CombinedOutput()

	// Lines lfce already reported do not need a second report
	// from the validator saying the same thing.
	reported := map[int]bool{}
	for _, f := range existing {
		if f.Line > 0 {
			reported[f.Line] = true
		}
	}

	var findings []Finding
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		// systemd also prints a summary line; the specific
		// messages above it already say what is wrong.
		if strings.Contains(line, "has a bad unit file setting") {
			continue
		}

		if strings.HasPrefix(line, abs+":") {
			rest := strings.TrimPrefix(line, abs+":")
			num, msg, found := strings.Cut(rest, ":")
			if found {
				if lineNo, err := strconv.Atoi(num); err == nil {
					if reported[lineNo] {
						continue
					}
					text := ""
					if lineNo >= 1 && lineNo <= len(lines) {
						text = strings.TrimSpace(lines[lineNo-1])
					}
					findings = append(findings, Finding{
						Line:    lineNo,
						Text:    text,
						Message: "systemd-analyze: " + strings.TrimSpace(msg),
					})
					continue
				}
			}
		}

		findings = append(findings, Finding{
			Text:    line,
			Message: "reported by systemd-analyze verify",
		})
	}
	return findings
}

func runSSHDValidator(path string, lines []string, existing []Finding) []Finding {
	bin, err := exec.LookPath("sshd")
	if err != nil {
		// sshd often lives outside PATH on some distros.
		if _, err := os.Stat("/usr/sbin/sshd"); err == nil {
			bin = "/usr/sbin/sshd"
		} else {
			return nil
		}
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, "-t", "-f", abs)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	out, _ := cmd.CombinedOutput()

	reported := map[int]bool{}
	for _, f := range existing {
		if f.Line > 0 {
			reported[f.Line] = true
		}
	}

	var findings []Finding
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		// Environment problems, not config problems: a machine
		// without host keys or a privilege-separation directory
		// does not make this config file wrong.
		if strings.Contains(line, "no hostkeys available") ||
			strings.Contains(line, "Missing privilege separation directory") ||
			strings.Contains(line, "Unable to load host key") || strings.Contains(line, "bad configuration options") {
			continue
		}

		// sshd reports: /path/sshd_config line 2: message
		if strings.HasPrefix(line, abs+": line ") {
			rest := strings.TrimPrefix(line, abs+": line ")
			num, msg, found := strings.Cut(rest, ":")
			if found {
				if lineNo, err := strconv.Atoi(strings.TrimSpace(num)); err == nil {
					if reported[lineNo] {
						continue
					}
					text := ""
					if lineNo >= 1 && lineNo <= len(lines) {
						text = strings.TrimSpace(lines[lineNo-1])
					}
					findings = append(findings, Finding{
						Line:    lineNo,
						Text:    text,
						Message: "sshd: " + strings.TrimSpace(msg),
					})
					continue
				}
			}
		}

		findings = append(findings, Finding{
			Text:    line,
			Message: "reported by sshd -t",
		})
	}
	return findings
}

func runNginxValidator(path string, lines []string, existing []Finding) []Finding {
	bin, err := exec.LookPath("nginx")
	if err != nil {
		return nil
	}

	// nginx -t only makes sense for a complete config. A lone
	// server block from sites-available would fail the test
	// even when it is perfectly correct.
	full := false
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "events") || strings.HasPrefix(trimmed, "http") {
			full = true
			break
		}
	}
	if !full {
		return nil
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// -t tests and exits. The -g overrides keep nginx from
	// touching the real pid file and error log while testing.
	cmd := exec.CommandContext(ctx, bin, "-t", "-c", abs,
		"-g", "pid /tmp/lfce-nginx-test.pid; error_log stderr;")
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	out, _ := cmd.CombinedOutput()

	reported := map[int]bool{}
	for _, f := range existing {
		if f.Line > 0 {
			reported[f.Line] = true
		}
	}

	var findings []Finding
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		// Summary lines; the specific message is already reported.
		if strings.Contains(line, "test failed") ||
			strings.Contains(line, "test is successful") ||
			strings.Contains(line, "syntax is ok") {
			continue
		}

		// nginx reports: nginx: [emerg] unknown directive "x" in /path:12
		if idx := strings.LastIndex(line, " in "+abs+":"); idx >= 0 {
			num := strings.TrimSpace(line[idx+len(" in "+abs+":"):])
			msg := strings.TrimSpace(line[:idx])
			msg = strings.TrimPrefix(msg, "nginx:")
			msg = strings.TrimSpace(msg)
			if lineNo, err := strconv.Atoi(num); err == nil {
				if reported[lineNo] {
					continue
				}
				text := ""
				if lineNo >= 1 && lineNo <= len(lines) {
					text = strings.TrimSpace(lines[lineNo-1])
				}
				findings = append(findings, Finding{
					Line:    lineNo,
					Text:    text,
					Message: "nginx: " + msg,
				})
				continue
			}
		}

		findings = append(findings, Finding{
			Text:    line,
			Message: "reported by nginx -t",
		})
	}
	return findings
}
