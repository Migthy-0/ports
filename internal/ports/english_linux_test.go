//go:build linux

package ports

import (
	"testing"

	"openports/internal/i18n"
)

// A socket whose owner cannot be read belongs to root; the reason shown in
// the kill confirmation must follow the selected language.
func TestUnreadableOwnerReasonFollowsLanguage(t *testing.T) {
	raw := rawSocket{Port: 631, Protocol: "tcp", PID: 0}

	useEnglish(t)
	if got := enrichSocket(raw, procTable{}).RiskReason; got != "root-owned process; cannot be inspected" {
		t.Errorf("EN reason = %q", got)
	}

	i18n.Set(i18n.ES)
	if got := enrichSocket(raw, procTable{}).RiskReason; got != "proceso de root; no puedo inspeccionarlo" {
		t.Errorf("ES reason = %q", got)
	}
}
