package main

import (
	"fmt"
	"strings"
)

var systemdSections = map[string]map[string]bool{
	"Unit": set("Description", "Documentation", "After", "Before", "Wants",
		"Requires", "Requisite", "BindsTo", "PartOf", "Conflicts", "OnFailure",
		"OnSuccess", "PropagatesReloadTo", "ReloadPropagatedFrom",
		"DefaultDependencies", "ConditionPathExists", "ConditionHost",
		"AssertPathExists", "StartLimitIntervalSec", "StartLimitBurst",
		"StartLimitAction", "FailureAction", "SuccessAction"),
	"Service": set("Type", "ExecStart", "ExecStartPre", "ExecStartPost",
		"ExecStop", "ExecStopPost", "ExecReload", "ExecCondition",
		"Restart", "RestartSec", "RestartPreventExitStatus", "TimeoutStartSec",
		"TimeoutStopSec", "TimeoutSec", "WatchdogSec", "User", "Group",
		"WorkingDirectory", "Environment", "EnvironmentFile", "PIDFile",
		"RemainAfterExit", "GuessMainPID", "KillMode", "KillSignal",
		"SendSIGKILL", "StandardOutput", "StandardError", "StandardInput",
		"SyslogIdentifier", "LimitNOFILE", "LimitNPROC", "Nice",
		"CPUSchedulingPolicy", "IOSchedulingClass", "PrivateTmp",
		"ProtectSystem", "ProtectHome", "NoNewPrivileges", "ReadWritePaths",
		"ReadOnlyPaths", "InaccessiblePaths", "CapabilityBoundingSet",
		"AmbientCapabilities", "DynamicUser", "StateDirectory",
		"CacheDirectory", "LogsDirectory", "RuntimeDirectory",
		"ConfigurationDirectory", "UMask", "OOMScoreAdjust", "Delegate",
		"TasksMax", "MemoryMax", "CPUQuota", "SuccessExitStatus",
		"RestartForceExitStatus", "RootDirectory", "MountAPIVFS",
		"BindPaths", "BindReadOnlyPaths", "SupplementaryGroups",
		"RemoveIPC", "PrivateDevices", "ProtectHostname", "ProtectClock",
		"ProtectKernelTunables", "ProtectKernelModules",
		"ProtectKernelLogs", "ProtectControlGroups", "RestrictAddressFamilies",
		"RestrictNamespaces", "LockPersonality", "MemoryDenyWriteExecute",
		"RestrictRealtime", "RestrictSUIDSGID", "SystemCallFilter",
		"SystemCallArchitectures", "IPAddressAllow", "IPAddressDeny",
		"DeviceAllow", "DevicePolicy", "Slice", "CPUAccounting",
		"MemoryAccounting", "IOAccounting", "TasksAccounting"),
	"Install": set("WantedBy", "RequiredBy", "Alias", "Also",
		"DefaultInstance"),
	"Timer": set("OnCalendar", "OnBootSec", "OnStartupSec", "OnUnitActiveSec",
		"OnUnitInactiveSec", "OnActiveSec", "AccuracySec", "RandomizedDelaySec",
		"FixedRandomDelay", "Persistent", "WakeSystem", "RemainAfterElapse",
		"Unit"),
	"Socket": set("ListenStream", "ListenDatagram", "ListenSequentialPacket",
		"ListenFIFO", "ListenSpecial", "ListenNetlink", "ListenMessageQueue",
		"ListenUSBFunction", "SocketProtocol", "BindIPv6Only", "Backlog",
		"BindToDevice", "SocketUser", "SocketGroup", "SocketMode",
		"DirectoryMode", "Accept", "Writable", "MaxConnections",
		"KeepAlive", "NoDelay", "ReusePort", "Service", "RemoveOnStop",
		"Symlinks", "FileDescriptorName", "TriggerLimitIntervalSec",
		"TriggerLimitBurst", "PassCredentials", "PassFileDescriptors"),
	"Mount": set("What", "Where", "Type", "Options", "SloppyOptions",
		"LazyUnmount", "ReadWriteOnly", "ForceUnmount", "DirectoryMode",
		"TimeoutSec"),
	"Automount": set("Where", "DirectoryMode", "TimeoutIdleSec"),
	"Path":      set("PathExists", "PathExistsGlob", "PathChanged", "PathModified", "DirectoryNotEmpty", "Unit", "MakeDirectory", "DirectoryMode", "TriggerLimitIntervalSec", "TriggerLimitBurst"),
	"Slice":     set("CPUAccounting", "CPUQuota", "MemoryAccounting", "MemoryMax", "TasksAccounting", "TasksMax", "IOAccounting", "Delegate"),
	"Swap":      set("What", "Priority", "Options", "TimeoutSec"),
}

func checkSystemd(lines []string) []Finding {
	var findings []Finding
	section := ""
	for i, raw := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") ||
			strings.HasPrefix(trimmed, ";") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			if !strings.HasSuffix(trimmed, "]") {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: "malformed section header",
				})
				continue
			}
			section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if _, ok := systemdSections[section]; !ok {
				// Same rule for section names: only flag likely typos.
				if s := suggest(section, systemdSectionNames()); s != "" {
					findings = append(findings, Finding{
						Line: lineNo, Text: trimmed,
						Message:    fmt.Sprintf("possible typo: unknown section %q", section),
						Suggestion: fmt.Sprintf("change %q to %q", section, s),
					})
				}
			}
			continue
		}
		key, value, found := strings.Cut(trimmed, "=")
		if !found {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message: "line is not in Key=Value format",
			})
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if section == "" {
			findings = append(findings, Finding{
				Line: lineNo, Text: trimmed,
				Message: fmt.Sprintf("key %q is outside any section", key),
			})
			continue
		}
		keys, known := systemdSections[section]
		if known && !keys[key] {
			// Only flag keys that look like typos. A completely
			// unknown key may be a newer systemd option.
			if s := suggest(key, mapKeys(keys)); s != "" {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message:    fmt.Sprintf("possible typo: unknown key %q in section [%s]", key, section),
					Suggestion: fmt.Sprintf("change %q to %q", key, s),
				})
			}
			continue
		}
		if strings.HasPrefix(key, "Exec") && value != "" {
			cmd := strings.Fields(value)[0]
			cmd = strings.TrimLeft(cmd, "-+!@: ")
			if !strings.HasPrefix(cmd, "/") {
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message:    fmt.Sprintf("%s needs an absolute path, %q is relative", key, cmd),
					Suggestion: fmt.Sprintf("use the full path, for example /usr/bin/%s", cmd),
				})
			}
		}
		if key == "Restart" {
			switch value {
			case "no", "always", "on-success", "on-failure",
				"on-abnormal", "on-abort", "on-watchdog":
			default:
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: "Restart only accepts no, always, on-success, on-failure, on-abnormal, on-abort or on-watchdog",
				})
			}
		}
		if key == "Type" && section == "Service" {
			switch value {
			case "simple", "exec", "forking", "oneshot", "dbus",
				"notify", "notify-reload", "idle":
			default:
				findings = append(findings, Finding{
					Line: lineNo, Text: trimmed,
					Message: "Type only accepts simple, exec, forking, oneshot, dbus, notify, notify-reload or idle",
				})
			}
		}
	}
	return findings
}

func systemdSectionNames() []string {
	names := make([]string, 0, len(systemdSections))
	for name := range systemdSections {
		names = append(names, name)
	}
	return names
}
