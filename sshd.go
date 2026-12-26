package main

import (
	"fmt"
	"strconv"
	"strings"
)

var sshdKeywords = map[string]bool{
	"acceptenv": true, "addressfamily": true, "allowagentforwarding": true,
	"allowgroups": true, "allowstreamlocalforwarding": true,
	"allowtcpforwarding": true, "allowusers": true,
	"authenticationmethods": true, "authorizedkeyscommand": true,
	"authorizedkeyscommanduser": true, "authorizedkeysfile": true,
	"banner": true, "casignaturealgorithms": true, "challengeresponseauthentication": true,
	"chrootdirectory": true, "ciphers": true, "clientalivecountmax": true,
	"clientaliveinterval": true, "compression": true, "denygroups": true,
	"denyusers": true, "disableforwarding": true, "exposeauthinfo": true,
	"forcecommand": true, "gatewayports": true, "gssapiauthentication": true,
	"hostbasedauthentication": true, "hostcertificate": true, "hostkey": true,
	"hostkeyalgorithms": true, "ignoreuserknownhosts": true, "include": true,
	"ipqos": true, "kbdinteractiveauthentication": true,
	"kerberosauthentication": true, "kexalgorithms": true,
	"listenaddress": true, "logingracetime": true, "loglevel": true,
	"macs": true, "match": true, "maxauthtries": true, "maxsessions": true,
	"maxstartups": true, "passwordauthentication": true,
	"permitemptypasswords": true, "permitlisten": true, "permitopen": true,
	"permitrootlogin": true, "permittty": true, "permituserrc": true,
	"pidfile": true, "port": true, "printlastlog": true, "printmotd": true,
	"protocol": true, "pubkeyacceptedalgorithms": true,
	"pubkeyauthentication": true, "rekeylimit": true,
	"revokedkeys": true, "securitykeyprovider": true, "setenv": true,
	"streamlocalbindmask": true, "streamlocalbindunlink": true,
	"strictmodes": true, "subsystem": true, "syslogfacility": true,
	"tcpkeepalive": true, "trustedusercakeys": true, "usedns": true,
	"usepam": true, "versionaddendum": true, "x11displayoffset": true,
	"x11forwarding": true, "x11uselocalhost": true,
}

var sshdBoolKeywords = map[string]bool{
	"allowagentforwarding": true, "allowtcpforwarding": true,
	"challengeresponseauthentication": true, "compression": true,
	"gssapiauthentication": true, "hostbasedauthentication": true,
	"ignoreuserknownhosts": true, "kbdinteractiveauthentication": true,
	"kerberosauthentication": true, "passwordauthentication": true,
	"permitemptypasswords": true, "permittty": true, "permituserrc": true,
	"printlastlog": true, "printmotd": true, "pubkeyauthentication": true,
	"strictmodes": true, "tcpkeepalive": true, "usedns": true,
	"usepam": true, "x11forwarding": true, "x11uselocalhost": true,
}

func checkSSHD(lines []string) []Finding {
	var findings []Finding
	for i, raw := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		keyword, value, _ := strings.Cut(trimmed, " ")
		keyword = strings.TrimSuffix(keyword, "=")
		value = strings.TrimSpace(strings.TrimPrefix(value, "="))
		lower := strings.ToLower(keyword)

		if !sshdKeywords[lower] {
			// Only speak up when the word looks like a typo of a
			// known keyword. A completely unknown word may be a
			// newer OpenSSH option lfce does not know yet.
			if s := suggest(lower, mapKeys(sshdKeywords)); s != "" {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message:    fmt.Sprintf("possible typo: unknown keyword %q", keyword),
					Suggestion: fmt.Sprintf("change %q to %q", keyword, s),
				})
			}
			continue
		}
		if value == "" {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message: fmt.Sprintf("keyword %q has no value", keyword),
			})
			continue
		}
		if lower == "port" {
			port, err := strconv.Atoi(value)
			if err != nil || port < 1 || port > 65535 {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: "port must be a number between 1 and 65535",
				})
			}
		}
		if sshdBoolKeywords[lower] {
			v := strings.ToLower(value)
			if v != "yes" && v != "no" {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: fmt.Sprintf("%s only accepts yes or no", keyword),
				})
			}
		}
		if lower == "permitrootlogin" {
			v := strings.ToLower(value)
			if v != "yes" && v != "no" && v != "prohibit-password" &&
				v != "forced-commands-only" {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: "PermitRootLogin only accepts yes, no, prohibit-password or forced-commands-only",
				})
			}
		}
	}
	return findings
}
