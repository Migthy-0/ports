# ports

[English](README.md) | **Español**

Una app de terminal (TUI) que responde *"¿qué está escuchando en mi compu y de dónde salió?"*, y que te deja detener un proceso, detener un contenedor o levantar tu propio proyecto en el puerto que elijas.

Un solo binario. Sin daemon, sin sudo, y nunca abre un puerto de red por sí sola. Nació como proyecto para aprender Go. La interfaz viene en inglés por defecto y también está disponible en español.

**Versión actual: v0.7.0** (aparece en el título de la app, o ejecuta `ports --version`).

## Qué hace

- Lista cada socket en escucha como tabla: puerto, protocolo, PID, proceso, comando y carpeta de trabajo.
- Agrupa los puertos por carpeta de proyecto, así ves `astro dev` junto a la carpeta de donde salió.
- Cuatro pestañas con contadores en vivo: `todos`, `desarrollo`, `críticos` e `infra`. Abre en `desarrollo`.
- Marca los procesos riesgosos con evidencia, no con suposiciones: `crítico` para servicios del sistema e `infra` para la red de contenedores. Matar uno pide una confirmación extra que explica la consecuencia.
- Mata un proceso solo después de una confirmación que muestra su nombre, PID y comando.
- **Levanta un proyecto en el puerto que elijas**, y lo detiene al cerrar la app, a menos que pidas que siga corriendo.
- **Muestra los contenedores de Docker y Podman** con su nombre e imagen, y los detiene con `docker stop` / `podman stop` en lugar de matar el proceso proxy.
- **Habla inglés o español**, cambiable en vivo con `s` (mira [Idioma](#idioma)).
- Abre la carpeta de un proyecto en tu explorador de archivos.

## Instalación

Necesitas un binario ya compilado (lo más fácil) o la herramienta de Go para compilarlo tú.

La app, el binario, los archivos del release y el repositorio de GitHub se llaman `ports`. Los releases hasta la v0.4.0 publicaron los archivos como `puertos-*`, y el repositorio se llamó `puertos` hasta la v0.5.0 (la dirección vieja sigue redirigiendo).

### Opción A: descargar el binario

Entra al [último release](https://github.com/Migthy-0/ports/releases/latest) y descarga el archivo de tu sistema.

**Linux**

```sh
chmod +x ports-linux-amd64
mkdir -p ~/.local/bin
mv ports-linux-amd64 ~/.local/bin/ports
ports
```

Si no encuentra `ports`, agrega `~/.local/bin` a tu `PATH` (por ejemplo `export PATH="$HOME/.local/bin:$PATH"` en `~/.bashrc` o `~/.zshrc`) y abre una terminal nueva.

**Windows**

1. Descarga `ports-windows-amd64.exe`.
2. Abre Windows Terminal, PowerShell o cmd en la carpeta donde lo guardaste.
3. Ejecuta `.\ports-windows-amd64.exe`.

Windows SmartScreen puede avisar que es una app no reconocida. El binario no está firmado (un certificado cuesta dinero), así que ese aviso es normal. Cada release incluye un checksum SHA-256 para que lo compares, y siempre puedes compilarlo tú (Opción B).

Para comprobar una descarga:

```sh
sha256sum ports-linux-amd64        # Linux
certutil -hashfile ports-windows-amd64.exe SHA256   # Windows
```

### Opción B: compilar desde el código

Requiere Go (la versión de `go.mod`, 1.27.4 o más nueva) y git.

```sh
git clone https://github.com/Migthy-0/ports.git
cd ports
go build -o ports .
./ports
```

Para Windows, compila de forma cruzada desde cualquier equipo:

```sh
GOOS=windows GOARCH=amd64 go build -o ports.exe .
```

Para fijar la versión que muestra la app al compilar (opcional):

```sh
go build -ldflags "-X openports/internal/version.Version=0.7.0" -o ports .
```

## Idioma

La app arranca en **inglés**. Para usarla en español elige una de estas formas:

```sh
ports --lang es              # solo para esta ejecución
export PORTS_LANG=es         # para todas (agrégalo a ~/.bashrc o ~/.zshrc)
```

En PowerShell de Windows usa `$env:PORTS_LANG = "es"`.

El orden es: primero la bandera `--lang`, luego `PORTS_LANG`, y al final inglés. `PUERTOS_LANG`, el nombre que se usó hasta la v0.4.0, sigue funcionando como respaldo después de `PORTS_LANG`. Los valores válidos son `en` y `es` (también `english`, `spanish` y valores tipo locale como `es_MX.UTF-8`). Cualquier otro valor muestra `ports: unknown language "xx" (supported: en, es)` y termina con código 2 sin abrir la app.

Con la app abierta, presiona `s` en la lista para cambiar entre inglés y español al instante. El cambio dura solo esa sesión; no modifica `PORTS_LANG`.

La versión en inglés de este documento es [README.md](README.md).

## Uso

Ejecuta `ports` en una terminal. El pie de pantalla siempre muestra las teclas disponibles.

> Los nombres de abajo (pestañas, filas, etiquetas) son los que ves con `--lang es`. En inglés, la app usa sus equivalentes: `all`, `dev`, `critical`, `infra`, `here`, `kept`, etc.

### Leer la lista

- Cambia de pestaña con `←` `→` o `Tab` (o presiona `1` a `4`).
- Muévete con `↑` `↓` o `j` `k`.
- Presiona `/` para filtrar por puerto, proceso o proyecto dentro de la pestaña. `esc` lo limpia.
- Presiona `r` para refrescar. El reloj de arriba dice hace cuánto fue el último refresco; nada se refresca solo.
- Presiona `o` para abrir la carpeta del proyecto seleccionado.

### Detener un proceso

1. Selecciónalo y presiona `Enter`.
2. Lee la confirmación (nombre, PID, comando y cualquier advertencia).
3. Presiona `y` para confirmar, o `n` / `esc` para cancelar.

### Levantar un proyecto en un puerto

Úsalo cuando quieras un servidor de desarrollo en un puerto específico, por ejemplo el 8080.

1. Presiona `n`. Se abre un formulario.
2. Elige una **plantilla** con `←` `→`:
   - `Astro / Vite (npm)`: `npm run dev -- --port {port}`
   - `Next.js (npm)`: `npm run dev -- -p {port}`
   - `Carpeta estática (Python)`: sirve una carpeta con el servidor web incluido en Python
   - `Contenedor nginx`, `Contenedor PostgreSQL (clave: dev)` y `Contenedor Redis`: ejecutan el contenedor en primer plano con `--rm` y un nombre reconocible como `ports-nginx-8080`. Usan `docker` si está instalado y `podman` si no.
   - `Personalizado`: un comando vacío para que lo escribas tú
3. Muévete con `Tab` y define el **puerto** (por defecto 8080), la **carpeta** donde corre el comando (por defecto, la carpeta donde abriste la app) y el **comando** (editable). La última fila, **mantener**, es una casilla (`Espacio` la marca): mira "Mantenerlo vivo" más abajo.
4. Revisa la línea de vista previa: muestra exactamente qué se va a ejecutar, por ejemplo `se ejecutará: PORT=8080 npm run dev -- --port 8080  en ~/mi-proyecto`.
5. Presiona `Enter`. La app valida lo escrito, ejecuta el comando y espera hasta que el puerto de verdad acepte conexiones.

Para comandos de npm el formulario avisa temprano: si la carpeta no tiene `package.json`, aparece un aviso amarillo mientras escribes, y `Enter` te explica que npm no tiene qué correr ahí en lugar de lanzar un comando que moriría.

Cómo llega el puerto a tu programa: la app siempre define la variable de entorno `PORT` y además reemplaza cada `{port}` de tu comando. Entre las dos, casi todas las herramientas lo toman (Express usa `PORT`; Astro y Vite necesitan la bandera).

Si algo sale mal recibes la razón real, no un éxito falso: un puerto inválido, un puerto que ya está en uso, una carpeta que no existe, un comando que termina antes de tiempo (con su última salida), o un programa que nunca empieza a escuchar en 20 segundos.

Todo lo que levantes lleva la etiqueta `aquí` en la lista y **se detiene al cerrar la app**, junto con todos sus procesos hijos (por ejemplo `npm` y el `node` que arrancó). Sal con `q` o `Ctrl+C`.

### Mantenerlo vivo al salir

Marca **mantener** (`Espacio`) en el formulario cuando un puerto levantado deba sobrevivir a la app, por ejemplo en un servidor donde no quieres que el proceso muera al terminar tu sesión SSH.

- El proceso se desprende de la terminal, así que cerrar la app o la sesión SSH no lo detiene.
- Su salida va a un archivo de registro, `~/.cache/ports/port-<puerto>.log` en Linux, y la ruta se muestra al iniciarlo.
- Lleva la etiqueta `queda` en la lista. Al salir, la app imprime una línea `sigue vivo: :<puerto>` por cada proceso que dejaste corriendo, para que sepas qué sigue activo.
- Para detenerlo después, abre la app de nuevo, selecciona el puerto y presiona `Enter`, o usa `kill`.
- ¿Cambiaste de opinión después de levantar? Selecciona el puerto y presiona `e`: la app pregunta y lo reinicia en el otro modo (un proceso corriendo no se puede desprender en caliente, así que se detiene y se vuelve a levantar con el mismo puerto, carpeta y comando). Funciona en ambos sentidos: dejarlo vivo, o regresarlo a "se cierra con la app".

Sin marcar (lo normal) se queda como antes: muere con la app.

### Contenedores

Si `docker` o `podman` está instalado, la app le pregunta qué contenedores publican puertos y los muestra en un grupo `contenedores`, con el nombre del contenedor y la imagen, etiquetados con el nombre de la herramienta. Al presionar `Enter` sobre uno pregunta `¿Detener este contenedor?` y ejecuta `docker stop <nombre>` (o `podman stop`). Los procesos normales conservan el flujo de matar de siempre.

Si la herramienta está instalada pero falla (daemon apagado, sin permiso al socket), la lista sigue funcionando y la caja de arriba muestra una línea `contenedores :` con el motivo. Si no hay ninguna instalada, no se muestra nada y no se rompe nada.

## Teclas

| Tecla | Acción |
|---|---|
| `↑` `↓` / `j` `k` | mover |
| `←` `→` / `Tab` `Shift+Tab` / `1`-`4` | cambiar de pestaña |
| `Enter` | detener el proceso o contenedor seleccionado (pregunta primero) |
| `n` | levantar un proyecto o contenedor en un puerto |
| `o` | abrir la carpeta del proyecto |
| `r` | refrescar |
| `/` | filtrar dentro de la pestaña (`esc` limpia) |
| `d` | saltar a la pestaña `desarrollo` |
| `s` | cambiar idioma (inglés / español) |
| `e` | cambiar cómo se cierra un puerto levantado desde aquí (lo reinicia en el modo nuevo) |
| `q` / `Ctrl+C` | salir (también detiene lo que levantaste, salvo que marques mantener) |

En el formulario de levantar: `←` `→` plantilla · `Tab` / `↑` `↓` campo siguiente o anterior · `Espacio` seguir vivo al salir · `Enter` levantar · `Esc` cancelar.

## Qué cambia según la plataforma

| | Linux | Windows |
|---|---|---|
| Sockets en escucha | `ss -tulpn` | `netstat -ano` |
| Nombre y comando del proceso | `/proc/<pid>/cmdline` | PowerShell `Win32_Process` |
| Evidencia de riesgo | dueño root o unidad de `/system.slice` | un servicio de Windows en ejecución |
| Detener un proceso | `SIGTERM` | `taskkill /PID <n> /T` |
| Levantar un comando | `sh -c`, grupo de procesos propio | `cmd /C` |
| Detener lo que levantaste | señal a todo el grupo de procesos | `taskkill /T` |
| Abrir una carpeta | `xdg-open` | `explorer` |
| Mantener vivo un proceso | sesión nueva (`setsid`) | proceso desprendido |
| Contenedores | `docker ps` / `podman ps` | `docker ps` / `podman ps` |

### Límites honestos en Windows

- **Sin carpeta de trabajo.** Windows no expone la carpeta de un proceso, así que los puertos aparecen en "sin proyecto" en lugar de inventar uno, y "abrir carpeta" no está disponible.
- **No se verifica el dueño.** La advertencia de seguridad viene de las etiquetas de riesgo (`crítico` para servicios, `infra` para la red de contenedores).
- **Sin señal amable.** `taskkill` se parece más a cerrar una ventana que a `SIGTERM`; algunos programas lo ignoran, y la app muestra el error real.
- **Levantar solo está compilado y probado en Linux.** El lanzador de Windows compila (`GOOS=windows go vet ./...`), pero su comportamiento, como el entrecomillado de `cmd /C`, que `taskkill /T` alcance a los hijos de `npm` y el modo desprendido de "mantener", todavía no se ha comprobado en una máquina Windows real.

### Límites honestos con contenedores

- Podman se probó con un contenedor real. Docker usa los mismos comandos y está cubierto por pruebas unitarias con un CLI falso, pero todavía no se ha corrido contra un daemon de Docker real.
- Si tienes ambas herramientas, cada refresco las consulta una tras otra (cada llamada tiene un límite de 3 segundos).
- Un contenedor que levanta una plantilla en primer plano se detiene cuando la app lo detiene con una señal. Si la app se mata sin oportunidad de limpiar, el contenedor puede seguir corriendo; deténlo con `docker stop <nombre>`.

## Versiones

El proyecto sigue [versionado semántico](https://semver.org/lang/es/). La versión vive en un solo lugar, `internal/version/version.go`.

| Versión | Qué cambió |
|---|---|
| v0.7.0 | Presiona `e` sobre un puerto levantado desde la app para cambiar su modo keep después de levantarlo; la confirmación explica el reinicio antes de hacer nada |
| v0.6.0 | Cambio de idioma en vivo con `s`; el formulario avisa temprano cuando un comando de npm no tiene `package.json` que correr |
| v0.5.1 | El formulario de levantar borra su error en cuanto escribes, y el aviso de puerto faltante explica qué hacer |
| v0.5.0 | La app y el binario ahora se llaman `ports` (archivos del release `ports-linux-amd64` y `ports-windows-amd64.exe`); `PORTS_LANG` reemplaza a `PUERTOS_LANG`, que sigue funcionando; los registros van a `~/.cache/ports/`; las plantillas de contenedores se llaman `ports-<tipo>-<puerto>` |
| v0.4.0 | Inglés por defecto, español con `--lang es` o `PORTS_LANG=es`; README en español |
| v0.3.0 | Mantener vivo un puerto levantado al cerrar la app (casilla por puerto, archivo de registro), contenedores de Docker y Podman en la lista con `docker stop` / `podman stop`, plantillas de contenedores (nginx, PostgreSQL, Redis) |
| v0.2.0 | Nuevo aspecto inspirado en dev-tui (fondo transparente, cajas con degradado), levantar un proyecto en un puerto con plantillas, versión visible en la app, bandera `--version` |
| v0.1.0 | Primer release: lista, filtro, matar con confirmación, etiquetas de riesgo, Linux y Windows |

## Desarrollo

```sh
gofmt -l .                 # no debe imprimir nada
go vet ./...
GOOS=windows go vet ./...  # el código de Windows también debe compilar
go test ./...
```

Los parsers de ambas plataformas son funciones puras que se prueban en cualquier sistema operativo, así que `go test ./...` cubre el parseo de Windows desde Linux. Las pruebas del lanzador arrancan procesos reales (un servidor de prueba diminuto), así que corren en Linux; lo único que solo una máquina Windows real puede demostrar es el comportamiento de los comandos de Windows.

Estructura:

- `internal/ports`: lee el sistema, clasifica el riesgo y habla con `docker` / `podman` (código por plataforma tras build tags, parsers puros compartidos).
- `internal/launch`: arranca un comando en un puerto, opcionalmente desprendido, y detiene todo su árbol de procesos.
- `internal/ui`: la interfaz con Bubble Tea.
- `internal/i18n`: los catálogos de mensajes en inglés y español.
- `internal/version`: la versión.

### Agregar o cambiar un mensaje

Todo texto que lee el usuario vive en `internal/i18n/catalog_en.go` y `internal/i18n/catalog_es.go`, y el código llama a `i18n.T("alguna.clave")`. Agrega la clave en **ambos** catálogos: una prueba falla si una clave existe en un solo idioma o si los dos textos usan distintos marcadores de formato. La lógica nunca compara texto traducido; usa identificadores.

## Licencia

MIT. Mira [LICENSE](LICENSE).
