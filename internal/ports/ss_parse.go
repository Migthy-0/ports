package ports

import (
	"fmt"
	"strconv"
	"strings"

	"openports/internal/i18n"
)

// parseSS turns the text output of `ss -tulpn` into rawSocket values.
// It is a pure function so it can be tested with fixed input.
func parseSS(output string) ([]rawSocket, error) {
	var sockets []rawSocket
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Netid") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		port, err := parsePort(fields[4])
		if err != nil {
			continue
		}
		sock := rawSocket{
			Protocol: normalizeProtocol(fields[0]),
			Port:     port,
		}
		if len(fields) >= 7 {
			sock.Process, sock.PID = parseProcess(fields[6])
		}
		sockets = append(sockets, sock)
	}
	return sockets, nil
}

// parsePort extracts the port from a "Local Address:Port" column such as
// "0.0.0.0:22", "[::]:4321" or "*:3306".
func parsePort(addr string) (int, error) {
	idx := strings.LastIndex(addr, ":")
	if idx == -1 || idx == len(addr)-1 {
		return 0, fmt.Errorf(i18n.T("ports.err.no_port_in"), addr)
	}
	port, err := strconv.Atoi(addr[idx+1:])
	if err != nil {
		return 0, fmt.Errorf(i18n.T("ports.err.bad_port_in"), addr, err)
	}
	return port, nil
}

// normalizeProtocol maps "tcp6"/"udp6" to "tcp"/"udp".
func normalizeProtocol(netid string) string {
	return strings.TrimSuffix(netid, "6")
}

// parseProcess reads a "users:(("name",pid=N,fd=M))" column and returns
// the process name and PID. It returns 0 for the PID when absent.
func parseProcess(s string) (string, int) {
	name := ""
	if start := strings.Index(s, "((\""); start != -1 {
		rest := s[start+3:]
		if end := strings.Index(rest, "\","); end != -1 {
			name = rest[:end]
		}
	}

	pid := 0
	if i := strings.Index(s, "pid="); i != -1 {
		rest := s[i+4:]
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		if end > 0 {
			pid, _ = strconv.Atoi(rest[:end])
		}
	}
	return name, pid
}
