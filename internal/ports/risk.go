package ports

import (
	"strings"

	"openports/internal/i18n"
)

// infraNames are process names that provide networking or lifecycle for
// containers. Killing them does not break the OS, but it does break the
// containers they serve.
var infraNames = []string{
	"pasta",
	"slirp4netns",
	"rootlessport",
	"conmon",
	"podman",
	"docker-proxy",
	"containerd",
	"dockerd",
}

// classifyRisk decides how dangerous it is to stop a process, using evidence
// rather than a guess: who owns it and which systemd slice it runs in.
//
//   - critical: root-owned, or running under /system.slice. These are OS
//     services (DNS, printing, NTP, SSH).
//   - infra: user-owned helper that provides networking or lifecycle for
//     containers.
//   - none: a normal user process.
func classifyRisk(process string, isSystem bool, scope string) (risk, reason string) {
	switch {
	case isSystem || scope == "system":
		return RiskCritical, i18n.T("ports.risk.system_service")
	case isInfraName(process):
		return RiskInfra, i18n.T("ports.risk.container_infra")
	default:
		return RiskNone, ""
	}
}

// isInfraName reports whether the process name looks like container plumbing.
func isInfraName(process string) bool {
	name := strings.ToLower(process)
	if name == "" {
		return false
	}
	for _, infra := range infraNames {
		if strings.Contains(name, infra) {
			return true
		}
	}
	return false
}
