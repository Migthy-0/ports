package i18n

var catalogES = map[string]string{
	// launch: validation and start errors
	"launch.err.port_invalid":    "el puerto %d no es válido (debe estar entre 1 y 65535)",
	"launch.err.command_missing": "falta el comando a ejecutar",
	"launch.err.dir_unreadable":  "la carpeta %q no existe o no se puede leer: %w",
	"launch.err.not_dir":         "%q no es una carpeta",
	"launch.err.port_busy":       "el puerto %d no está libre: %w",
	"launch.err.already_started": "el puerto %d ya fue levantado desde aquí",
	"launch.err.log_create":      "no se pudo crear el log %s: %w",
	"launch.err.cmd_start":       "no se pudo ejecutar el comando: %w",
	"launch.err.early_exit":      "el comando terminó antes de abrir el puerto %d (código %d)",
	"launch.err.timeout":         "el puerto %d no quedó escuchando después de %s",

	// launch: template labels
	"launch.tpl.astro":    "Astro / Vite (npm)",
	"launch.tpl.next":     "Next.js (npm)",
	"launch.tpl.static":   "Carpeta estática (Python)",
	"launch.tpl.nginx":    "Contenedor nginx",
	"launch.tpl.postgres": "Contenedor PostgreSQL (clave: dev)",
	"launch.tpl.redis":    "Contenedor Redis",
	"launch.tpl.custom":   "Personalizado",

	// ports: errors and notes
	"ports.err.pid_invalid":       "PID %d no es válido",
	"ports.err.kill_self":         "no me voy a matar a mí mismo",
	"ports.err.pid0_idle":         "el PID 0 es el proceso inactivo del sistema",
	"ports.err.pid4_system":       "el PID 4 es el proceso System de Windows",
	"ports.err.proc_check":        "no se pudo comprobar el proceso %d: %w",
	"ports.err.proc_gone":         "el proceso %d ya no existe",
	"ports.err.proc_not_yours":    "el proceso %d no es tuyo: no tengo permiso para matarlo",
	"ports.err.kill_failed":       "no se pudo matar el proceso %d: %w",
	"ports.err.kill_failed_msg":   "no se pudo matar el proceso %d: %s",
	"ports.err.open_dir":          "no se pudo abrir la carpeta: %w",
	"ports.err.path_not_absolute": "la ruta debe ser absoluta",
	"ports.err.path_not_dir":      "la ruta no existe o no es una carpeta",
	"ports.err.ss_failed":         "ss falló: %w",
	"ports.err.netstat_failed":    "netstat falló: %w",
	"ports.err.proctable":         "no se pudo leer la tabla de procesos: %w",
	"ports.err.no_port_in":        "no hay puerto en %q",
	"ports.err.bad_port_in":       "puerto inválido en %q: %w",
	"ports.err.cli_unknown":       "CLI de contenedores desconocido: %q",
	"ports.err.container_name":    "nombre de contenedor no válido: %q",
	"ports.err.container_stop":    "%s stop %s falló: %s",
	"ports.note.cli_unavailable":  "%s no disponible: %s",
	"ports.reason.timeout":        "tiempo agotado",
	"ports.risk.system_service":   "servicio del sistema",
	"ports.risk.container_infra":  "infraestructura de contenedores",

	// main
	"main.kept_hint": "ciérralo desde puertos con Enter, o con kill",
}
