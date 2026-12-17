// Package launch starts a user-chosen command on a given port from the TUI
// and makes sure everything it started dies with the TUI.
//
// Safety note: the command is the user's own shell command on their own
// machine. Only {port} is substituted, and the port is a validated integer.
package launch

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"openports/internal/i18n"
)

// Spec describes what to launch: a command, in a folder, on a port.
type Spec struct {
	Port    int
	Dir     string
	Command string

	// Keep detaches the process so it survives the TUI: it gets its own
	// session and its output goes to LogFile(Port).
	Keep bool
}

// Expanded returns the command with every {port} replaced by the port number.
func (s Spec) Expanded() string {
	return strings.ReplaceAll(s.Command, "{port}", strconv.Itoa(s.Port))
}

// Validate checks the spec and returns the real reason when it is unusable.
func (s Spec) Validate() error {
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf(i18n.T("launch.err.port_invalid"), s.Port)
	}
	if strings.TrimSpace(s.Command) == "" {
		return errors.New(i18n.T("launch.err.command_missing"))
	}
	info, err := os.Stat(s.Dir)
	if err != nil {
		return fmt.Errorf(i18n.T("launch.err.dir_unreadable"), s.Dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf(i18n.T("launch.err.not_dir"), s.Dir)
	}
	l, err := net.Listen("tcp", ":"+strconv.Itoa(s.Port))
	if err != nil {
		return fmt.Errorf(i18n.T("launch.err.port_busy"), s.Port, err)
	}
	l.Close()
	return nil
}

// Template is a ready-made command offered in the launch form.
type Template struct {
	// LabelKey is the i18n key of the display label: use i18n.T(t.LabelKey).
	LabelKey string
	Command  string
}

// ContainerCLI is the container tool the templates call: docker when it is
// installed, otherwise podman, otherwise docker (so the error names a tool the
// user will recognise).
var ContainerCLI = detectContainerCLI()

func detectContainerCLI() string {
	for _, name := range []string{"docker", "podman"} {
		if _, err := exec.LookPath(name); err == nil {
			return name
		}
	}
	return "docker"
}

// Templates lists the offered commands; the last one is the custom entry.
// Container templates run in the foreground with --rm and a recognisable name,
// so stopping the launcher stops the container and the list can show it.
var Templates = []Template{
	{"launch.tpl.astro", "npm run dev -- --port {port}"},
	{"launch.tpl.next", "npm run dev -- -p {port}"},
	{"launch.tpl.static", pythonBin + " -m http.server {port}"},
	{"launch.tpl.nginx", ContainerCLI + " run --rm --name ports-nginx-{port} -p {port}:80 nginx"},
	{"launch.tpl.postgres", ContainerCLI + " run --rm --name ports-postgres-{port} -p {port}:5432 -e POSTGRES_PASSWORD=dev postgres"},
	{"launch.tpl.redis", ContainerCLI + " run --rm --name ports-redis-{port} -p {port}:6379 redis"},
	{"launch.tpl.custom", ""},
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

// LogFile is where the output of a kept process on the port is written:
// <user cache dir>/ports/port-<port>.log.
func LogFile(port int) string {
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "ports", "port-"+strconv.Itoa(port)+".log")
}

// openLog creates the log file (directory 0700, file 0600), truncating it.
func openLog(port int) (*os.File, error) {
	path := LogFile(port)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// readTail returns the last outputTail bytes of the file, trimmed.
func readTail(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > outputTail {
		_, _ = f.Seek(info.Size()-outputTail, 0)
	}
	b, _ := io.ReadAll(io.LimitReader(f, outputTail))
	return strings.TrimSpace(string(b))
}

type process struct {
	cmd     *exec.Cmd
	done    chan struct{} // closed when the process has exited
	out     *tailBuffer   // nil for kept processes: their output is in logPath
	keep    bool
	logPath string
	spec    Spec // what was launched, so it can be restarted in another mode
}

// output is the recent output of the process, wherever it is stored.
func (p *process) output() string {
	if p.keep {
		return readTail(p.logPath)
	}
	return p.out.String()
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
		return errors.New(i18n.T("launch.err.already_started", s.Port))
	}
	if err := s.Validate(); err != nil {
		return err
	}

	cmd := shellCommand(s.Expanded())
	cmd.Dir = s.Dir
	cmd.Env = append(os.Environ(), "PORT="+strconv.Itoa(s.Port))
	p := &process{cmd: cmd, done: make(chan struct{}), keep: s.Keep, spec: s}
	cmd.WaitDelay = 500 * time.Millisecond
	if s.Keep {
		logFile, err := openLog(s.Port)
		if err != nil {
			return fmt.Errorf(i18n.T("launch.err.log_create"), LogFile(s.Port), err)
		}
		p.logPath = LogFile(s.Port)
		detach(cmd)
		cmd.Stdin = nil // /dev/null
		cmd.Stdout, cmd.Stderr = logFile, logFile
		err = cmd.Start()
		logFile.Close() // the child keeps its own copy
		if err != nil {
			return fmt.Errorf(i18n.T("launch.err.cmd_start"), err)
		}
	} else {
		p.out = &tailBuffer{}
		cmd.Stdout, cmd.Stderr = p.out, p.out
		if err := cmd.Start(); err != nil {
			return fmt.Errorf(i18n.T("launch.err.cmd_start"), err)
		}
	}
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
			msg := i18n.T("launch.err.early_exit", s.Port, code)
			if o := p.output(); o != "" {
				msg += ": " + o
			}
			return errors.New(msg)
		case <-timeout.C:
			stopTree(p)
			msg := i18n.T("launch.err.timeout", s.Port, l.StartTimeout.Round(time.Millisecond))
			if p.keep {
				if o := p.output(); o != "" {
					msg += ": " + o
				}
			}
			return errors.New(msg)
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

// SpecOf returns the spec remembered for a live launched port.
func (l *Launcher) SpecOf(port int) (Spec, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, ok := l.procs[port]
	if !ok {
		return Spec{}, false
	}
	return p.spec, true
}

// SetKeep flips how a launched port closes. A running process cannot be
// detached in place, so the port is stopped and started again with the same
// spec in the requested mode. A port already in that mode is left alone.
func (l *Launcher) SetKeep(port int, keep bool) error {
	l.mu.Lock()
	p, ok := l.procs[port]
	if !ok {
		l.mu.Unlock()
		return fmt.Errorf(i18n.T("launch.err.unknown_port"), port)
	}
	spec, current := p.spec, p.keep
	l.mu.Unlock()
	if current == keep {
		return nil
	}
	l.Stop(port)
	spec.Keep = keep
	if err := l.Start(spec); err != nil {
		return fmt.Errorf(i18n.T("launch.err.restart_failed"), port, err)
	}
	return nil
}

// Running reports whether this Launcher started a live process on the port.
func (l *Launcher) Running(port int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.procs[port]
	return ok
}

// LogPath is the log file of a port launched with Keep, or "" otherwise.
func (l *Launcher) LogPath(port int) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if p, ok := l.procs[port]; ok && p.keep {
		return p.logPath
	}
	return ""
}

// Kept returns the ports of the processes launched with Keep, sorted.
func (l *Launcher) Kept() []int {
	l.mu.Lock()
	defer l.mu.Unlock()
	var ports []int
	for port, p := range l.procs {
		if p.keep {
			ports = append(ports, port)
		}
	}
	sort.Ints(ports)
	return ports
}

// Stop stops one launched process (kept or not) and its children, and
// forgets it. Unknown ports are ignored.
func (l *Launcher) Stop(port int) {
	l.mu.Lock()
	p, ok := l.procs[port]
	delete(l.procs, port)
	l.mu.Unlock()
	if ok {
		stopTree(p)
	}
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

// StopAll stops every launched process that was not kept, and its children.
// Kept processes are left alone and stay registered. Safe to call twice.
func (l *Launcher) StopAll() {
	l.mu.Lock()
	var procs []*process
	for port, p := range l.procs {
		if !p.keep {
			procs = append(procs, p)
			delete(l.procs, port)
		}
	}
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
