package launch

import (
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// TestHelperListen is not a test: when OPENPORTS_HELPER is set the launcher
// re-runs the test binary as a tiny server that listens on $PORT forever.
func TestHelperListen(t *testing.T) {
	if os.Getenv("OPENPORTS_HELPER") != "1" {
		return
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("PORT"))
	if err != nil {
		os.Exit(2)
	}
	defer l.Close()
	select {}
}

func listening(port int) bool {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 40; i++ {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("no se cumplió a tiempo: %s", what)
}

func helperCommand(t *testing.T, suffix string) string {
	t.Helper()
	t.Setenv("OPENPORTS_HELPER", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("'%s' -test.run=TestHelperListen%s", exe, suffix)
}

func TestStartListensOnThePortAndStopAllClosesIt(t *testing.T) {
	l := New()
	port := freePort(t)
	// The port reaches the program only through the PORT variable.
	spec := Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, "")}

	if err := l.Start(spec); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	if !listening(port) {
		t.Fatal("después de Start() el puerto no está escuchando")
	}
	if !l.Running(port) {
		t.Error("Running() debería reconocer el puerto levantado aquí")
	}

	l.StopAll()
	waitUntil(t, "el puerto se cierra", func() bool { return !listening(port) })
	if l.Running(port) {
		t.Error("Running() sigue diciendo que corre después de StopAll()")
	}
}

func TestStopAllKillsChildrenOfTheShell(t *testing.T) {
	l := New()
	port := freePort(t)
	// The server is a child of the shell, like node under npm.
	spec := Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, " & wait")}

	if err := l.Start(spec); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	l.StopAll()
	waitUntil(t, "el hijo también muere", func() bool { return !listening(port) })
}

func TestStartReportsACommandThatExitsEarly(t *testing.T) {
	l := New()
	spec := Spec{Port: freePort(t), Dir: t.TempDir(), Command: "echo boom; exit 3"}

	err := l.Start(spec)
	if err == nil {
		t.Fatal("Start() debería fallar si el comando termina sin abrir el puerto")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("el error no incluye la salida real del comando: %v", err)
	}
	if l.Running(spec.Port) {
		t.Error("un comando que murió no debe quedar como levantado")
	}
}

func TestStartTimesOutWhenThePortNeverOpens(t *testing.T) {
	l := New()
	l.StartTimeout = 400 * time.Millisecond
	spec := Spec{Port: freePort(t), Dir: t.TempDir(), Command: "sleep 30"}

	err := l.Start(spec)
	if err == nil || !strings.Contains(err.Error(), "escuchando") {
		t.Fatalf("Start() = %v, esperaba un error que diga que no quedó escuchando", err)
	}
	if l.Running(spec.Port) {
		t.Error("tras el timeout el proceso debe quedar detenido")
	}
}

func TestStartRefusesToRunTwiceOnTheSamePort(t *testing.T) {
	l := New()
	defer l.StopAll()
	port := freePort(t)
	spec := Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, "")}
	if err := l.Start(spec); err != nil {
		t.Fatal(err)
	}
	if err := l.Start(spec); err == nil {
		t.Error("el segundo Start() en el mismo puerto debería fallar")
	}
}
