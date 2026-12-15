package launch

import (
	"net"
	"os"
	"strings"
	"testing"

	"openports/internal/i18n"
)

// freePort asks the OS for a port nobody is using right now.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestExpandedReplacesEveryPortPlaceholder(t *testing.T) {
	s := Spec{Port: 8080, Command: "npm run dev -- --port {port} --host 127.0.0.1:{port}"}
	want := "npm run dev -- --port 8080 --host 127.0.0.1:8080"
	if got := s.Expanded(); got != want {
		t.Errorf("Expanded() = %q, esperaba %q", got, want)
	}
}

func TestExpandedLeavesCommandsWithoutPlaceholderAlone(t *testing.T) {
	s := Spec{Port: 3000, Command: "node server.js"}
	if got := s.Expanded(); got != "node server.js" {
		t.Errorf("Expanded() = %q, esperaba el comando intacto", got)
	}
}

func TestValidateRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/archivo.txt"
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	port := freePort(t)

	cases := []struct {
		name string
		spec Spec
		want string
	}{
		{"puerto cero", Spec{Port: 0, Dir: dir, Command: "x"}, "puerto"},
		{"puerto demasiado grande", Spec{Port: 70000, Dir: dir, Command: "x"}, "puerto"},
		{"comando vacío", Spec{Port: port, Dir: dir, Command: "   "}, "comando"},
		{"carpeta inexistente", Spec{Port: port, Dir: dir + "/no-existe", Command: "x"}, "carpeta"},
		{"carpeta que es un archivo", Spec{Port: port, Dir: file, Command: "x"}, "carpeta"},
	}
	for _, c := range cases {
		err := c.spec.Validate()
		if err == nil {
			t.Errorf("%s: Validate() no devolvió error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: el error %q no menciona %q", c.name, err, c.want)
		}
	}
}

func TestValidateRejectsBusyPort(t *testing.T) {
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	busy := l.Addr().(*net.TCPAddr).Port

	err = Spec{Port: busy, Dir: t.TempDir(), Command: "x"}.Validate()
	if err == nil || !strings.Contains(err.Error(), "libre") {
		t.Errorf("Validate() con puerto ocupado = %v, esperaba un error que diga que no está libre", err)
	}
}

func TestValidateAcceptsGoodInput(t *testing.T) {
	spec := Spec{Port: freePort(t), Dir: t.TempDir(), Command: "npm run dev"}
	if err := spec.Validate(); err != nil {
		t.Errorf("Validate() = %v, esperaba nil", err)
	}
}

func TestTemplatesAreUsable(t *testing.T) {
	if len(Templates) < 2 {
		t.Fatal("debería haber plantillas")
	}
	last := Templates[len(Templates)-1]
	if last.Command != "" {
		t.Errorf("la última plantilla debe ser la personalizada (vacía), es %q", last.Command)
	}
	for _, tpl := range Templates[:len(Templates)-1] {
		if !strings.Contains(tpl.Command, "{port}") {
			t.Errorf("la plantilla %q no usa {port}: %q", i18n.T(tpl.LabelKey), tpl.Command)
		}
	}
}

func TestContainerTemplatesPublishThePortAndNameTheContainer(t *testing.T) {
	var found int
	for _, tpl := range Templates {
		if !strings.HasPrefix(i18n.T(tpl.LabelKey), "Contenedor") {
			continue
		}
		found++
		if !strings.HasPrefix(tpl.Command, ContainerCLI+" run ") {
			t.Errorf("%q no usa la herramienta de contenedores detectada (%s): %q", i18n.T(tpl.LabelKey), ContainerCLI, tpl.Command)
		}
		if !strings.Contains(tpl.Command, "-p {port}:") {
			t.Errorf("%q no publica el puerto elegido: %q", i18n.T(tpl.LabelKey), tpl.Command)
		}
		if !strings.Contains(tpl.Command, "--rm") {
			t.Errorf("%q debe usar --rm para no dejar contenedores muertos: %q", i18n.T(tpl.LabelKey), tpl.Command)
		}
		if !strings.Contains(tpl.Command, "--name puertos-") || !strings.Contains(tpl.Command, "-{port}") {
			t.Errorf("%q debe nombrar el contenedor puertos-<tipo>-{port}: %q", i18n.T(tpl.LabelKey), tpl.Command)
		}
	}
	if found < 3 {
		t.Errorf("esperaba al menos 3 plantillas de contenedores, hay %d", found)
	}
}
