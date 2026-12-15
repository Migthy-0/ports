package launch

import (
	"os"
	"testing"

	"openports/internal/i18n"
)

// TestMain pins Spanish so the existing assertions on Spanish text stay valid.
func TestMain(m *testing.M) {
	i18n.Set(i18n.ES)
	os.Exit(m.Run())
}
