# ports

**English** | [Español](README.es.md)

A terminal app (TUI) that answers *"what is listening on my machine, and where does it come from?"*, and lets you stop a process, stop a container, or start your own project on a port you choose.

One binary. No daemon, no sudo, and it never opens a network port by itself. Built as a Go learning project. The interface is in English by default and also available in Spanish.

**Current version: v0.7.0** (shown in the title of the app, or run `ports --version`).

## What it does

- Lists every listening socket as a table: port, protocol, PID, process, command and working folder.
- Groups the ports by project folder, so you see `astro dev` next to the folder it came from.
- Four tabs with live counts: `all`, `dev`, `critical` and `infra`. It opens on `dev`.
- Flags risky processes with evidence, not guesses: `critical` for system services and `infra` for container networking. Killing one asks for an extra confirmation that explains the consequence.
- Kills a process only after a confirmation showing its name, PID and command.
- **Launches a project on a port you choose**, and stops it again when you close the app, unless you ask it to keep running.
- **Shows Docker and Podman containers** with their name and image, and stops them with `docker stop` / `podman stop` instead of killing the proxy process.
- **Speaks English or Spanish**, switchable live with `s` (see [Language](#language)).
- Opens a project folder in your file manager.

## Install

You need either a ready-made binary (easiest) or the Go toolchain to build it yourself.

The app, the binary, the release files and the GitHub repository are all called `ports`. Releases up to v0.4.0 shipped the files as `puertos-*`, and the repository was called `puertos` until v0.5.0 (the old address still redirects).

### Option A: download the binary

Go to the [latest release](https://github.com/Migthy-0/ports/releases/latest) and download the file for your system.

**Linux**

```sh
chmod +x ports-linux-amd64
mkdir -p ~/.local/bin
mv ports-linux-amd64 ~/.local/bin/ports
ports
```

If `ports` is not found, add `~/.local/bin` to your `PATH` (for example `export PATH="$HOME/.local/bin:$PATH"` in `~/.bashrc` or `~/.zshrc`) and open a new terminal.

**Windows**

1. Download `ports-windows-amd64.exe`.
2. Open Windows Terminal, PowerShell or cmd in the folder where you saved it.
3. Run `.\ports-windows-amd64.exe`.

Windows SmartScreen may warn about an unrecognised app. The binary is not code-signed (a certificate costs money), so that warning is expected. Each release lists a SHA-256 checksum you can compare against, and you can always build it yourself (Option B).

Check a download:

```sh
sha256sum ports-linux-amd64        # Linux
certutil -hashfile ports-windows-amd64.exe SHA256   # Windows
```

### Option B: build from source

Requires Go (the version in `go.mod`, 1.27.4 or newer) and git.

```sh
git clone https://github.com/Migthy-0/ports.git
cd ports
go build -o ports .
./ports
```

For Windows, cross-compile from any machine:

```sh
GOOS=windows GOARCH=amd64 go build -o ports.exe .
```

Set the version shown by the app at build time (optional):

```sh
go build -ldflags "-X openports/internal/version.Version=0.7.0" -o ports .
```

## Language

The app starts in **English**. To use Spanish, pick one of these:

```sh
ports --lang es              # for one run
export PORTS_LANG=es         # for every run (add it to ~/.bashrc or ~/.zshrc)
```

On Windows PowerShell, use `$env:PORTS_LANG = "es"`.

The order is: the `--lang` flag first, then `PORTS_LANG`, then English. `PUERTOS_LANG`, the name used up to v0.4.0, still works as a fallback after `PORTS_LANG`. Accepted values are `en` and `es` (also `english`, `spanish` and locale-style values such as `es_MX.UTF-8`). Anything else prints `ports: unknown language "xx" (supported: en, es)` and exits with code 2 without starting the app.

While the app is running, press `s` on the list to switch between English and Spanish instantly. The toggle lasts for that session only; it does not change `PORTS_LANG`.

The Spanish version of this document is [README.es.md](README.es.md).

## Use

Run `ports` in a terminal. The footer always shows the available keys.

### Read the list

- Pick a tab with `←` `→` or `Tab` (or press `1` to `4`).
- Move with `↑` `↓` or `j` `k`.
- Press `/` to filter by port, process or project inside the tab. `esc` clears it.
- Press `r` to refresh. The clock at the top shows how long ago the last refresh was; nothing refreshes by itself.
- Press `o` to open the selected project's folder.

### Stop a process

1. Select it and press `Enter`.
2. Read the confirmation (name, PID, command and any warning).
3. Press `y` to confirm, or `n` / `esc` to cancel.

### Launch a project on a port

Use this when you want a dev server on a specific port, for example port 8080.

1. Press `n`. A form opens.
2. Pick a **template** with `←` `→`:
   - `Astro / Vite (npm)`: `npm run dev -- --port {port}`
   - `Next.js (npm)`: `npm run dev -- -p {port}`
   - `Static folder (Python)`: serves a folder with Python's built-in web server
   - `nginx container`, `PostgreSQL container (password: dev)` and `Redis container`: run the container in the foreground with `--rm` and a recognisable name such as `ports-nginx-8080`. They use `docker` if it is installed and `podman` otherwise.
   - `Custom`: an empty command for you to write
3. Move with `Tab` and set the **port** (default 8080), the **folder** where the command runs (default: the folder you started the app in) and the **command** (editable). The last row, **keep**, is a checkbox (`Space` toggles it): see "Keep it running" below.
4. Check the preview line: it shows exactly what will run, such as `will run: PORT=8080 npm run dev -- --port 8080  in ~/my-project`.
5. Press `Enter`. The app checks the input, starts the command and waits until the port really accepts connections.

For npm commands the form warns you early: if the folder has no `package.json`, a yellow hint appears while you type, and `Enter` explains that npm has nothing to run there instead of launching a command that would die.

How the port reaches your program: the app always sets the environment variable `PORT` and also replaces every `{port}` in your command. Between the two, most tools pick it up (Express uses `PORT`; Astro and Vite need the flag).

If something goes wrong you get the real reason, not a fake success: an invalid port, a port that is already in use, a folder that does not exist, a command that exits early (with its last output), or a program that never starts listening within 20 seconds.

Anything you launch is tagged `here` in the list and **stops when you close the app**, together with all of its child processes (for example `npm` and the `node` it started). Quit with `q` or `Ctrl+C`.

### Keep it running after you quit

Tick **keep** (`Space`) in the form when a launched port should outlive the app, for example on a server where you do not want the process to die when your SSH session ends.

- The process is detached from the terminal, so closing the app or the SSH session does not stop it.
- Its output goes to a log file, `~/.cache/ports/port-<port>.log` on Linux, and the path is shown when it starts.
- It is tagged `kept` in the list. When you quit, the app prints one `still running: :<port>` line per kept process, so you know what is still running.
- To stop it later, open the app again, select the port and press `Enter`, or use `kill`.
- Changed your mind after launching? Select the port and press `e`: the app asks, then restarts it in the other mode (a running process cannot be detached in place, so it is stopped and started again with the same port, folder and command). Works both ways: keep it alive, or hand it back to "closes with the app".

Unticked (the default) keeps the old behaviour: it dies with the app.

### Containers

If `docker` or `podman` is installed, the app asks it which containers publish ports and shows them under a `containers` group, with the container name and the image, tagged with the tool's name. Pressing `Enter` on one asks `Stop this container?` and runs `docker stop <name>` (or `podman stop`). Normal processes keep the usual kill flow.

If the tool is installed but fails (daemon stopped, no permission to the socket), the list still works and the top box shows a `containers :` line with the reason. If neither tool is installed, nothing is shown and nothing breaks.

## Keys

| Key | Action |
|---|---|
| `↑` `↓` / `j` `k` | move |
| `←` `→` / `Tab` `Shift+Tab` / `1`-`4` | switch tab |
| `Enter` | stop the selected process or container (asks first) |
| `n` | launch a project or container on a port |
| `o` | open the project folder |
| `r` | refresh |
| `/` | filter inside the tab (`esc` clears) |
| `d` | jump to the `dev` tab |
| `s` | switch language (English / Spanish) |
| `e` | change how a port started here closes (restarts it in the new mode) |
| `q` / `Ctrl+C` | quit (also stops what you launched, unless you ticked keep) |

In the launch form: `←` `→` template · `Tab` / `↑` `↓` next or previous field · `Space` keep running after quit · `Enter` start · `Esc` cancel.

## What differs per platform

| | Linux | Windows |
|---|---|---|
| Listening sockets | `ss -tulpn` | `netstat -ano` |
| Process name and command | `/proc/<pid>/cmdline` | PowerShell `Win32_Process` |
| Risk evidence | root-owned or `/system.slice` unit | a running Windows service |
| Stop a process | `SIGTERM` | `taskkill /PID <n> /T` |
| Launch a command | `sh -c`, own process group | `cmd /C` |
| Stop what you launched | signal the whole process group | `taskkill /T` |
| Open a folder | `xdg-open` | `explorer` |
| Keep a launched process alive | new session (`setsid`) | detached process |
| Containers | `docker ps` / `podman ps` | `docker ps` / `podman ps` |

### Honest limits on Windows

- **No working directory.** Windows does not expose a process's folder, so ports appear under "no project" instead of an invented project, and "open folder" is unavailable.
- **Ownership is not verified.** The safety warning comes from the risk tags (`critical` for services, `infra` for container plumbing).
- **No graceful signal.** `taskkill` is closer to closing a window than to `SIGTERM`; some programs ignore it, and the app reports the real error.
- **Launching is compiled and unit-tested on Linux only.** The Windows launcher compiles (`GOOS=windows go vet ./...`), but its behaviour, such as `cmd /C` quoting, `taskkill /T` reaching the children of `npm`, and the detached "keep" mode, has not been proven on a real Windows machine yet.

### Honest limits for containers

- Podman was tested against a real container. Docker uses the same commands and is covered by unit tests with a fake CLI, but it has not been run against a real Docker daemon yet.
- With both tools installed, each refresh asks both in turn (each call has a 3 second limit).
- A container started in the foreground by a template stops when the app stops it with a signal. If the app is killed without any chance to clean up, the container may keep running; stop it with `docker stop <name>`.

## Versioning

The project follows [semantic versioning](https://semver.org/). The version lives in one place, `internal/version/version.go`.

| Version | What changed |
|---|---|
| v0.7.0 | Press `e` on a port started from the app to switch its keep mode after launching; the confirmation explains the restart before anything happens |
| v0.6.0 | Live language toggle with `s`; the launch form warns early when an npm command has no `package.json` to run |
| v0.5.1 | The launch form clears its error as soon as you type, and the missing-port message explains what to do |
| v0.5.0 | The app and the binary are now called `ports` (release files `ports-linux-amd64` and `ports-windows-amd64.exe`); `PORTS_LANG` replaces `PUERTOS_LANG`, which still works; logs go to `~/.cache/ports/`; container templates are named `ports-<kind>-<port>` |
| v0.4.0 | English by default, Spanish with `--lang es` or `PORTS_LANG=es`; Spanish README |
| v0.3.0 | Keep a launched port running after the app closes (per-port checkbox, log file), Docker and Podman containers in the list with `docker stop` / `podman stop`, container launch templates (nginx, PostgreSQL, Redis) |
| v0.2.0 | New look inspired by dev-tui (transparent background, gradient boxes), launch a project on a port with a template combobox, version shown in the app, `--version` flag |
| v0.1.0 | First release: list, filter, kill with confirmation, risk tags, Linux and Windows |

## Develop

```sh
gofmt -l .                 # must print nothing
go vet ./...
GOOS=windows go vet ./...  # the Windows code must compile too
go test ./...
```

The parsers for both platforms are pure functions tested on any operating system, so `go test ./...` covers the Windows parsing on Linux. The launcher tests start real processes (a tiny test server), so they run on Linux; what only a real Windows machine can prove is the behaviour of the Windows commands themselves.

Layout:

- `internal/ports`: reads the system, classifies risk and talks to `docker` / `podman` (platform code behind build tags, pure parsers shared).
- `internal/launch`: starts a command on a port, optionally detached, and stops its whole process tree.
- `internal/ui`: the Bubble Tea interface.
- `internal/i18n`: the English and Spanish message catalogs.
- `internal/version`: the version.

### Adding or changing a message

Every text the user can read lives in `internal/i18n/catalog_en.go` and `internal/i18n/catalog_es.go`, and the code calls `i18n.T("some.key")`. Add the key to **both** catalogs: a test fails if a key exists in only one language or if the two texts use different format verbs. Logic never compares translated text; it uses ids.

## License

MIT. See [LICENSE](LICENSE).
