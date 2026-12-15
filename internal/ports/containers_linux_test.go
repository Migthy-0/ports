//go:build linux

package ports

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// writeFakeCLI installs a fake container CLI named name in dir. `ps` prints
// psOut (or psErr on stderr with a non-zero exit when psFail), and `stop`
// records its arguments to <dir>/<name>.stop.
func writeFakeCLI(t *testing.T, dir, name, psOut, psErr string, psFail bool) string {
	t.Helper()
	record := filepath.Join(dir, name+".stop")
	script := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"ps)\n"
	if psFail {
		script += "  echo '" + psErr + "' >&2\n  exit 1\n"
	} else {
		script += "  printf '%s' '" + psOut + "'\n  exit 0\n"
	}
	script += ";;\n" +
		"stop)\n  echo \"$@\" > '" + record + "'\n  exit 0\n;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return record
}

func listenOnFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l.Addr().(*net.TCPAddr).Port
}

func TestListMergesFakeDockerAndNote(t *testing.T) {
	dir := t.TempDir()
	port := listenOnFreePort(t)
	ps := "web\tnginx:1.27\t0.0.0.0:" + strconv.Itoa(port) + "->80/tcp\n"
	writeFakeCLI(t, dir, "docker", ps, "", false)
	writeFakeCLI(t, dir, "podman", "", "", false)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	list, _ := List()
	var found *Port
	for i := range list {
		if list[i].Port == port && list[i].Protocol == "tcp" {
			found = &list[i]
		}
	}
	if found == nil {
		t.Fatalf("List() no devolvió el puerto %d", port)
	}
	if found.Container != "web" || found.Image != "nginx:1.27" || found.ContainerCLI != "docker" {
		t.Errorf("faltan datos del contenedor: %+v", *found)
	}
	if !found.IsDev || found.Risk != RiskNone {
		t.Errorf("el contenedor debe ser dev y sin riesgo: %+v", *found)
	}
	if n := ContainerNote(); n != "" {
		t.Errorf("tras una ejecución buena la nota debe estar vacía, obtuve %q", n)
	}

	// Now docker fails: the list keeps working and the note says why.
	writeFakeCLI(t, dir, "docker", "", "permission denied while trying to connect to the daemon\nsecond line", true)
	list, _ = List()
	if len(list) == 0 {
		t.Fatal("la lista debe seguir funcionando con el CLI roto")
	}
	note := ContainerNote()
	if !strings.HasPrefix(note, "docker no disponible: permission denied") || strings.Contains(note, "second line") {
		t.Errorf("nota inesperada: %q", note)
	}

	// And it clears on the next good run.
	writeFakeCLI(t, dir, "docker", "", "", false)
	_, _ = List()
	if n := ContainerNote(); n != "" {
		t.Errorf("la nota debe limpiarse, obtuve %q", n)
	}
}

func TestMergesBothCLIs(t *testing.T) {
	dir := t.TempDir()
	writeFakeCLI(t, dir, "docker", "a\timg-a\t0.0.0.0:7001->1/tcp\n", "", false)
	writeFakeCLI(t, dir, "podman", "b\timg-b\t0.0.0.0:7002->1/tcp\n", "", false)
	t.Setenv("PATH", dir)

	got := applyContainers([]Port{{Port: 7001, Protocol: "tcp"}, {Port: 7002, Protocol: "tcp"}})
	if got[0].Container != "a" || got[0].ContainerCLI != "docker" {
		t.Errorf("7001: %+v", got[0])
	}
	if got[1].Container != "b" || got[1].ContainerCLI != "podman" {
		t.Errorf("7002: %+v", got[1])
	}
}

func TestNoCLIInstalledNoNoteNoFields(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	got := applyContainers([]Port{{Port: 8080, Protocol: "tcp", PID: 3, Risk: RiskInfra}})
	if got[0].Container != "" || got[0].Risk != RiskInfra {
		t.Errorf("sin CLI el puerto no debe cambiar: %+v", got[0])
	}
	if n := ContainerNote(); n != "" {
		t.Errorf("sin CLI no debe haber nota, obtuve %q", n)
	}
}

func TestStopContainerRunsCLIStop(t *testing.T) {
	dir := t.TempDir()
	record := writeFakeCLI(t, dir, "docker", "", "", false)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	if err := StopContainer("docker", "web"); err != nil {
		t.Fatalf("StopContainer devolvió error: %v", err)
	}
	b, err := os.ReadFile(record)
	if err != nil {
		t.Fatalf("docker stop no se ejecutó: %v", err)
	}
	if got := strings.TrimSpace(string(b)); got != "stop web" {
		t.Errorf("argumentos registrados = %q, esperaba %q", got, "stop web")
	}
}

func TestStopContainerReportsStderr(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'no such container: web' >&2\necho 'more' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	err := StopContainer("podman", "web")
	if err == nil || !strings.Contains(err.Error(), "no such container: web") || strings.Contains(err.Error(), "more") {
		t.Errorf("el error debe traer la primera línea de stderr: %v", err)
	}
}
