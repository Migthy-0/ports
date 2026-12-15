package ports

import (
	"strconv"
	"strings"
)

// Container is the container that publishes a host port.
type Container struct {
	Name  string
	Image string
}

// psFormat is the Go template passed to `<cli> ps --format`: name, image and
// published ports, tab separated.
const psFormat = `{{.Names}}\t{{.Image}}\t{{.Ports}}`

// parseContainerPS parses the output of `<cli> ps --format psFormat` into a
// table keyed by "<port>/<proto>". Entries of the Ports column without "->"
// are not published on the host and are ignored; host-port ranges are
// expanded. Malformed lines and entries are skipped, never fatal.
func parseContainerPS(out string) map[string]Container {
	table := map[string]Container{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			continue
		}
		name := strings.TrimSpace(fields[0])
		if name == "" {
			continue
		}
		c := Container{Name: name, Image: strings.TrimSpace(fields[1])}
		for _, entry := range strings.Split(fields[2], ",") {
			for _, key := range publishedKeys(strings.TrimSpace(entry)) {
				if _, taken := table[key]; !taken {
					table[key] = c
				}
			}
		}
	}
	return table
}

// publishedKeys turns one Ports entry such as "0.0.0.0:8000-8002->80/tcp" or
// "[::]:5432->5432/tcp" into the host "<port>/<proto>" keys it publishes.
func publishedKeys(entry string) []string {
	host, target, ok := strings.Cut(entry, "->")
	if !ok {
		return nil
	}
	proto := "tcp"
	if i := strings.LastIndex(target, "/"); i >= 0 {
		proto = strings.ToLower(target[i+1:])
	}
	if proto != "tcp" && proto != "udp" {
		return nil
	}
	// The host port (or range) follows the last colon, which also covers the
	// "0.0.0.0:", ":::" and "[::]:" address forms.
	i := strings.LastIndex(host, ":")
	if i < 0 {
		return nil
	}
	span := host[i+1:]
	loText, hiText, isRange := strings.Cut(span, "-")
	if !isRange {
		hiText = loText
	}
	lo, err1 := strconv.Atoi(loText)
	hi, err2 := strconv.Atoi(hiText)
	if err1 != nil || err2 != nil || lo < 1 || hi > 65535 || lo > hi {
		return nil
	}
	keys := make([]string, 0, hi-lo+1)
	for port := lo; port <= hi; port++ {
		keys = append(keys, strconv.Itoa(port)+"/"+proto)
	}
	return keys
}
