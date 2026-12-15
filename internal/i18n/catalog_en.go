package i18n

var catalogEN = map[string]string{
	// launch: validation and start errors
	"launch.err.port_invalid":    "port %d is not valid (must be between 1 and 65535)",
	"launch.err.command_missing": "missing command to run",
	"launch.err.dir_unreadable":  "folder %q does not exist or cannot be read: %w",
	"launch.err.not_dir":         "%q is not a folder",
	"launch.err.port_busy":       "port %d is not free: %w",
	"launch.err.already_started": "port %d was already started from here",
	"launch.err.log_create":      "could not create the log %s: %w",
	"launch.err.cmd_start":       "could not run the command: %w",
	"launch.err.early_exit":      "the command exited before opening port %d (code %d)",
	"launch.err.timeout":         "port %d was not listening after %s",

	// launch: template labels
	"launch.tpl.astro":    "Astro / Vite (npm)",
	"launch.tpl.next":     "Next.js (npm)",
	"launch.tpl.static":   "Static folder (Python)",
	"launch.tpl.nginx":    "nginx container",
	"launch.tpl.postgres": "PostgreSQL container (password: dev)",
	"launch.tpl.redis":    "Redis container",
	"launch.tpl.custom":   "Custom",

	// ports: errors and notes
	"ports.err.pid_invalid":       "PID %d is not valid",
	"ports.err.kill_self":         "I will not kill myself",
	"ports.err.pid0_idle":         "PID 0 is the system idle process",
	"ports.err.pid4_system":       "PID 4 is the Windows System process",
	"ports.err.proc_check":        "could not check process %d: %w",
	"ports.err.proc_gone":         "process %d no longer exists",
	"ports.err.proc_not_yours":    "process %d is not yours: no permission to kill it",
	"ports.err.kill_failed":       "could not kill process %d: %w",
	"ports.err.kill_failed_msg":   "could not kill process %d: %s",
	"ports.err.open_dir":          "could not open the folder: %w",
	"ports.err.path_not_absolute": "the path must be absolute",
	"ports.err.path_not_dir":      "the path does not exist or is not a folder",
	"ports.err.ss_failed":         "ss failed: %w",
	"ports.err.netstat_failed":    "netstat failed: %w",
	"ports.err.proctable":         "could not read the process table: %w",
	"ports.err.no_port_in":        "no port in %q",
	"ports.err.bad_port_in":       "invalid port in %q: %w",
	"ports.err.cli_unknown":       "unknown container CLI: %q",
	"ports.err.container_name":    "invalid container name: %q",
	"ports.err.container_stop":    "%s stop %s failed: %s",
	"ports.note.cli_unavailable":  "%s not available: %s",
	"ports.reason.timeout":        "timed out",
	"ports.risk.system_service":   "system service",
	"ports.risk.container_infra":  "container infrastructure",

	// main
	"main.kept_hint": "close it from puertos with Enter, or with kill",
}
