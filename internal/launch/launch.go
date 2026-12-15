// Package launch starts a user-chosen command on a given port from the TUI
// and makes sure everything it started dies with the TUI.
//
// Safety note: the command is the user's own shell command on their own
// machine. Only {port} is substituted, and the port is a validated integer.
package launch

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Spec describes what to launch: a command, in a folder, on a port.
type Spec struct {
	Port    int
	Dir     string
	Command string
}

// Expanded returns the command with every {port} replaced by the port number.
func (s Spec) Expanded() string {
	return strings.ReplaceAll(s.Command, "{port}", strconv.Itoa(s.Port))
}

// Validate checks the spec and returns the real reason when it is unusable.
func (s Spec) Validate() error {
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("el puerto %d no es válido (debe estar entre 1 y 65535)", s.Port)
	}
	if strings.TrimSpace(s.Command) == "" {
		return errors.New("falta el comando a ejecutar")
	}
	info, err := os.Stat(s.Dir)
	if err != nil {
		return fmt.Errorf("la carpeta %q no existe o no se puede leer: %w", s.Dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q no es una carpeta", s.Dir)
	}
	l, err := net.Listen("tcp", ":"+strconv.Itoa(s.Port))
	if err != nil {
		return fmt.Errorf("el puerto %d no está libre: %w", s.Port, err)
	}
	l.Close()
	return nil
}

// Template is a ready-made command offered in the launch form.
type Template struct {
	Label   string
	Command string
}

// Templates lists the offered commands; the last one is the custom entry.
var Templates = []Template{
	{"Astro / Vite (npm)", "npm run dev -- --port {port}"},
	{"Next.js (npm)", "npm run dev -- -p {port}"},
	{"Carpeta estática (Python)", pythonBin + " -m http.server {port}"},
	{"Personalizado", ""},
}

const (
	outputTail = 2048
	killGrace  = 3 * time.Second
)

// tailBuffer keeps only the last outputTail bytes written to it.
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if len(b.buf) > outputTail {
		b.buf = append([]byte(nil), b.buf[len(b.buf)-outputTail:]...)
	}
	return len(p), nil
}

func (b *tailBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(string(b.buf))
}

type process struct {
	cmd  *exec.Cmd
	done chan struct{} // closed when the process has exited
	out  *tailBuffer
}

// Launcher starts commands and tracks them by port.
type Launcher struct {
	StartTimeout time.Duration

	mu    sync.Mutex
	procs map[int]*process
}

// New returns a Launcher with a 20 s start timeout.
func New() *Launcher {
	return &Launcher{StartTimeout: 20 * time.Second, procs: map[int]*process{}}
}

// Start validates the spec, runs the command and returns once the port accepts
// connections, or with the real reason it did not.
func (l *Launcher) Start(s Spec) error {
	if l.Running(s.Port) {
		return fmt.Errorf("el puerto %d ya fue levantado desde aquí", s.Port)
	}
	if err := s.Validate(); err != nil {
		return err
	}

	cmd := shellCommand(s.Expanded())
	cmd.Dir = s.Dir
	cmd.Env = append(os.Environ(), "PORT="+strconv.Itoa(s.Port))
	out := &tailBuffer{}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = 500 * time.Millisecond
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("no se pudo ejecutar el comando: %w", err)
	}
	p := &process{cmd: cmd, done: make(chan struct{}), out: out}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()

	timeout := time.NewTimer(l.StartTimeout)
	defer timeout.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-p.done:
			code := cmd.ProcessState.ExitCode()
			msg := fmt.Sprintf("el comando terminó antes de abrir el puerto %d (código %d)", s.Port, code)
			if o := out.String(); o != "" {
				msg += ": " + o
			}
			return errors.New(msg)
		case <-timeout.C:
			stopTree(p)
			return fmt.Errorf("el puerto %d no quedó escuchando después de %s", s.Port, l.StartTimeout.Round(time.Millisecond))
		case <-tick.C:
			if accepts(s.Port) {
				l.register(s.Port, p)
				return nil
			}
		}
	}
}

func accepts(port int) bool {
	for _, host := range []string{"127.0.0.1", "::1"} {
		c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 200*time.Millisecond)
		if err == nil {
			c.Close()
			return true
		}
	}
	return false
}

func (l *Launcher) register(port int, p *process) {
	l.mu.Lock()
	l.procs[port] = p
	l.mu.Unlock()
	go func() {
		<-p.done
		l.mu.Lock()
		if l.procs[port] == p {
			delete(l.procs, port)
		}
		l.mu.Unlock()
	}()
}

// Running reports whether this Launcher started a live process on the port.
func (l *Launcher) Running(port int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.procs[port]
	return ok
}

// Ports returns the launched ports, sorted.
func (l *Launcher) Ports() []int {
	l.mu.Lock()
	defer l.mu.Unlock()
	ports := make([]int, 0, len(l.procs))
	for p := range l.procs {
		ports = append(ports, p)
	}
	sort.Ints(ports)
	return ports
}

// StopAll stops every launched process and its children. Safe to call twice.
func (l *Launcher) StopAll() {
	l.mu.Lock()
	procs := l.procs
	l.procs = map[int]*process{}
	l.mu.Unlock()

	var wg sync.WaitGroup
	for _, p := range procs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stopTree(p)
		}()
	}
	wg.Wait()
}

// stopTree asks the tree to end, waits the grace period, then forces it.
func stopTree(p *process) {
	terminateTree(p.cmd)
	select {
	case <-p.done:
	case <-time.After(killGrace):
	}
	// Force even if the leader is gone: children may have outlived it.
	killTree(p.cmd)
	select {
	case <-p.done:
	case <-time.After(time.Second):
	}
}
