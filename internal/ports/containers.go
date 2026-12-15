package ports

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"openports/internal/i18n"
)

const (
	psTimeout   = 3 * time.Second
	stopTimeout = 30 * time.Second
	maxNoteLen  = 80
)

// containerCLIs are the supported container tools, in lookup order. Both can
// be installed at once, so both are queried and merged.
var containerCLIs = []string{"docker", "podman"}

var validContainerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

var (
	noteMu        sync.Mutex
	containerNote string
)

// ContainerNote is a short human note about the latest List call: why the
// container CLI could not be queried. It is empty when everything is fine or
// when no CLI is installed.
func ContainerNote() string {
	noteMu.Lock()
	defer noteMu.Unlock()
	return containerNote
}

func setContainerNote(note string) {
	noteMu.Lock()
	containerNote = note
	noteMu.Unlock()
}

// applyContainers tags the ports published by Docker or Podman containers and
// refreshes the note. A missing CLI is silent; a failing one leaves the list
// untouched and is reported through ContainerNote.
func applyContainers(list []Port) []Port {
	var notes []string
	for _, cli := range containerCLIs {
		if _, err := exec.LookPath(cli); err != nil {
			continue
		}
		table, err := queryContainers(cli)
		if err != nil {
			notes = append(notes, err.Error())
			continue
		}
		list = enrichContainers(list, table, cli)
	}
	setContainerNote(strings.Join(notes, " · "))
	return list
}

// queryContainers runs `<cli> ps` with a short timeout and parses it.
func queryContainers(cli string) (map[string]Container, error) {
	ctx, cancel := context.WithTimeout(context.Background(), psTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "ps", "--format", psFormat)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		reason := firstLine(stderr.String())
		switch {
		case ctx.Err() != nil:
			reason = i18n.T("ports.reason.timeout")
		case reason == "":
			reason = err.Error()
		}
		return nil, errors.New(i18n.T("ports.note.cli_unavailable", cli, truncateNote(reason)))
	}
	return parseContainerPS(stdout.String()), nil
}

// enrichContainers returns a copy of list where every port published by a
// container in table carries its name, image and CLI. Stopping a container is
// safe, so those rows are dev, mine and risk-free: the proxy's own risk tag
// must not leak into them. A port already tagged by another CLI is kept.
func enrichContainers(list []Port, table map[string]Container, cli string) []Port {
	out := make([]Port, len(list))
	copy(out, list)
	for i, p := range out {
		if p.Container != "" {
			continue
		}
		c, ok := table[fmt.Sprintf("%d/%s", p.Port, p.Protocol)]
		if !ok {
			continue
		}
		out[i].Container = c.Name
		out[i].Image = c.Image
		out[i].ContainerCLI = cli
		out[i].IsDev = true
		out[i].Risk = RiskNone
		out[i].RiskReason = ""
		out[i].IsMine = true
	}
	return out
}

// stopArgs validates the CLI and the container name and builds the arguments
// of the stop command. Nothing runs before this passes.
func stopArgs(cli, name string) ([]string, error) {
	known := false
	for _, c := range containerCLIs {
		if cli == c {
			known = true
		}
	}
	if !known {
		return nil, errors.New(i18n.T("ports.err.cli_unknown", cli))
	}
	if !validContainerName.MatchString(name) {
		return nil, errors.New(i18n.T("ports.err.container_name", name))
	}
	return []string{"stop", name}, nil
}

// StopContainer stops a container with `<cli> stop <name>`, no shell.
func StopContainer(cli, name string) error {
	args, err := stopArgs(cli, name)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		reason := firstLine(stderr.String())
		switch {
		case ctx.Err() != nil:
			reason = i18n.T("ports.reason.timeout")
		case reason == "":
			reason = err.Error()
		}
		return errors.New(i18n.T("ports.err.container_stop", cli, name, reason))
	}
	return nil
}

// firstLine is the first non-empty line of s.
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

func truncateNote(s string) string {
	r := []rune(s)
	if len(r) <= maxNoteLen {
		return s
	}
	return string(r[:maxNoteLen-1]) + "…"
}
