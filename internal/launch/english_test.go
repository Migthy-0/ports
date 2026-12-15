package launch

import (
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"openports/internal/i18n"
)

// useEnglish switches to English and restores Spanish (the package TestMain
// default) afterwards.
func useEnglish(t *testing.T) {
	t.Helper()
	i18n.Set(i18n.EN)
	t.Cleanup(func() { i18n.Set(i18n.ES) })
}

func TestValidateMessagesInEnglish(t *testing.T) {
	useEnglish(t)
	dir := t.TempDir()

	err := Spec{Port: 0, Command: "x", Dir: dir}.Validate()
	if err == nil || err.Error() != "port 0 is not valid (must be between 1 and 65535)" {
		t.Errorf("bad port: %v", err)
	}

	err = Spec{Port: 8080, Command: "  ", Dir: dir}.Validate()
	if err == nil || err.Error() != "missing command to run" {
		t.Errorf("missing command: %v", err)
	}

	missing := filepath.Join(dir, "nope")
	err = Spec{Port: freePort(t), Command: "x", Dir: missing}.Validate()
	if err == nil || !strings.HasPrefix(err.Error(), `folder "`+missing+`" does not exist or cannot be read`) {
		t.Errorf("missing folder: %v", err)
	}

	l, lerr := net.Listen("tcp", ":0")
	if lerr != nil {
		t.Fatal(lerr)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	err = Spec{Port: port, Command: "x", Dir: dir}.Validate()
	if err == nil || !strings.HasPrefix(err.Error(), "port "+strconv.Itoa(port)+" is not free") {
		t.Errorf("busy port: %v", err)
	}
}

func TestTemplateLabelsTranslate(t *testing.T) {
	useEnglish(t)
	last := Templates[len(Templates)-1]
	if got := i18n.T(last.LabelKey); got != "Custom" {
		t.Errorf("custom label = %q", got)
	}
	for _, tpl := range Templates {
		if got := i18n.T(tpl.LabelKey); got == tpl.LabelKey || got == "" {
			t.Errorf("template %q has no label", tpl.LabelKey)
		}
	}
}
