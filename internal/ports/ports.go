// Package ports joins the listening sockets reported by the platform scanner
// with the process details the OS exposes, and lets the UI stop them.
package ports

import (
	"fmt"
	"sort"
)

// Risk levels for killing a process.
const (
	RiskNone     = ""
	RiskInfra    = "infra"
	RiskCritical = "critical"
)

// Port is one listening socket enriched with its process information.
type Port struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"` // "tcp" or "udp"
	PID      int    `json:"pid"`
	Process  string `json:"process"`
	Command  string `json:"command"`
	Cwd      string `json:"cwd"`
	IsDev    bool   `json:"isDev"`
	IsSystem bool   `json:"isSystem"`
	IsMine   bool   `json:"isMine"`

	// Launched is set by the UI for ports started from this program.
	Launched bool `json:"launched"`
	// Kept is set with Launched when the process outlives the TUI.
	Kept bool `json:"kept"`

	// Risk explains how dangerous it is to stop this process.
	Risk       string `json:"risk"`
	RiskReason string `json:"riskReason"`
	Unit       string `json:"unit"` // systemd unit or Windows service, when known

	// Container, Image and ContainerCLI are set when a Docker or Podman
	// container publishes this port ("docker" or "podman").
	Container    string `json:"container"`
	Image        string `json:"image"`
	ContainerCLI string `json:"containerCli"`
}

// DevPorts are the common development ports highlighted in the UI.
var DevPorts = map[int]bool{
	4321: true, // astro dev
	3000: true, // react / next
	5173: true, // vite
	1433: true, // sql server
}

// rawSocket is what a listening-socket scanner reports before enrichment.
type rawSocket struct {
	Port     int
	Protocol string
	PID      int
	Process  string
}

// procInfo is one process row from the process table.
type procInfo struct {
	PID  int
	Name string
	Cmd  string
	Svc  string
}

// procTable maps pid to process details used to enrich sockets.
type procTable map[int]procInfo

// List returns every listening socket enriched with process data,
// deduplicated by protocol+port and sorted by port.
func List() ([]Port, error) {
	raw, err := listenSockets()
	if err != nil {
		return nil, err
	}

	// A failing process table degrades the list: the ports are still shown,
	// without process details, and the error travels up so the UI can say so.
	table, tableErr := loadProcTable()
	if tableErr != nil {
		table = procTable{}
	}

	// Deduplicate by protocol+port+PID: two different processes can share
	// a multicast UDP port (e.g. mDNS on 5353), so keep both. The same
	// process bound to several interfaces collapses into one row.
	best := map[string]Port{}
	for _, r := range raw {
		p := enrichSocket(r, table)
		key := fmt.Sprintf("%s:%d:%d", p.Protocol, p.Port, p.PID)
		if _, ok := best[key]; !ok {
			best[key] = p
		}
	}

	list := make([]Port, 0, len(best))
	for _, p := range best {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Port != list[j].Port {
			return list[i].Port < list[j].Port
		}
		return list[i].Protocol < list[j].Protocol
	})
	return applyContainers(list), tableErr
}
