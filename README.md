# Faultline

Local error inbox for any project that writes logs — or prints them to a terminal.

Faultline watches log files and command output, parses them into structured events, groups duplicates, and lets you jump to the offending `file:line` in your editor. Browser page errors arrive through an unpacked extension. The desktop app is the main interface; a terminal UI is still available.

```
┌─────────────────────────────────────────────────────────────┐
│ Faultline                         [app ✓] [browser …]   ⚙   │
│ [search]  all error warning · Recent · Follow · Views       │
├──────────────────────────┬──────────────────────────────────┤
│ TypeError ×3             │ TypeError                        │
│ payments.js:81           │ error · app · ×3                 │
│ 2s ago · app             │ payments.js:81                   │
│                          │ [Open in editor] [Copy ▾] …      │
│ IntegrityError           │ Message + full stack             │
└──────────────────────────┴──────────────────────────────────┘
```

## Download

Prebuilt **Linux** and **Windows** desktop apps, plus the browser extension zip, are on [getfaultline.app](https://getfaultline.app) and the [GitHub releases](https://github.com/mikeybeck/faultline/releases) page (latest: **v0.1.15**). **macOS** desktop is on the near-term roadmap (build with `./build.sh darwin` on a Mac); the TUI already builds on macOS with Go.

## Install from source

Desktop app (Go + Wails, needs Node.js 20+ to build the UI):

```bash
# Linux packages (Ubuntu/Debian):
#   sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev pkg-config
# Arch: gtk3 webkit2gtk-4.1
# Windows cross-compile also needs mingw-w64-gcc
./build.sh                 # → build/bin/faultline (webkit2_41 on Linux)
# or:
wails build -tags webkit2_41
```

TUI-only (no WebKit):

```bash
go install ./cmd/faultline
# or
go build -o faultline ./cmd/faultline
# or
./build.sh tui
```

Requires Go 1.22+ (`go.mod` may pin a newer toolchain). On Linux, desktop notifications use `notify-send` (libnotify); click the notification to focus Faultline and open the file.

## Quick start (desktop)

Fastest path — intentional-fail demo (grouped errors + jump to `file:line` in under a minute):

```bash
faultline demo
# or from Welcome: “Try the intentional-fail demo”
# TUI: faultline demo --tui
```

Then for your own project:

1. Run `faultline` (or `wails dev -tags webkit2_41` while developing).
2. **Open folder** — Faultline scans for `*.log` files (skipping `node_modules`, `vendor`, `.git`, …) and guesses the format (including JSON logs).
3. If nothing is found, use **Add source** for a command (`npm run dev`, `docker compose logs -f`, …), a log file (including one that does not exist yet), or a browser source.
4. Choose your editor (installed editors are detected), then **Start watching**.
5. Load the browser extension (Welcome has the steps) so page errors show up in the inbox.

Settings are saved as `faultline.yaml` in the project folder. Recent projects are remembered. Likely secrets in messages/raw bodies are **redacted in the UI by default** — use **Show raw** when you need the originals (still local-only).

Existing log lines are ingested on start (`--from-start`, the default), then new lines are followed. Pass `--tail` to skip what is already in the file. Config may also be named `faultline.yml`, `.faultline.yaml`, or `.faultline.yml`.

```bash
faultline --config ./faultline.yaml
faultline --config ./faultline.yaml --tail
faultline --from-start --config ./faultline.yaml
```

Full field reference: [docs/config.md](docs/config.md).

## Terminal UI

```bash
faultline --tui
faultline --tui --config ./faultline.yaml
faultline --tui --config ./faultline.yaml --tail
```

| Key | Action |
|---|---|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Enter` | Toggle detail view |
| `o` | Open in editor |
| `d` | Dismiss until it happens again |
| `c` | Mark inbox clean |
| `R` | Replay log files |
| `/` | Filter |
| `s` | Toggle sort by frequency |
| `q` | Quit |

Desktop shortcuts (inbox): `/` search, `j`/`k` or arrows move, `Enter` focus detail, `o` open, `d` dismiss, `z` snooze 15 minutes, `c` mark clean, `s` sort, `?` help. The detail pane keeps **Open in editor** primary; **Copy**, **Snooze**, and **Mute** are menus.

## Browser errors

The extension captures page errors without adding a script tag to your app. Faultline listens on `127.0.0.1:9477` while a project is being watched.

Load it unpacked. From a GitHub release, unzip `faultline-extension.zip` first.

- **Chrome / Edge / Chromium:** `chrome://extensions` → Developer mode → Load unpacked → select the `faultline-extension` folder
- **Firefox 128+:** `about:debugging#/runtime/this-firefox` → Load Temporary Add-on → select `manifest.json` in that folder

It injects into local origins (`localhost`, `127.0.0.1`, `*.test`, `*.local`, `*.ddev.site`, `*.lndo.site`). Custom names such as `localphishingbox.com` are not included by default — add them under **Settings → Extra browser hosts** (Faultline serves them at `http://127.0.0.1:9477/hosts`) or the extension’s **Options**. Uncaught errors, unhandled promise rejections, errors a framework swallows then prints with `console.error` (Vue `v-on` handlers, for example), failed `fetch` and XHR responses (other than 404), connection failures, and HTTP 200 JSON responses with `success: false` and an error message are sent to Faultline. Failed calls include the request body and up to 8KB of the response, so a login or other secret in that body shows up in the inbox. If Faultline is not running the requests fail silently.

A `browser` source in `faultline.yaml` is optional (custom listen address, or a browser-only project with no log files):

```yaml
sources:
  - name: browser
    type: browser
    path: 127.0.0.1:9477
browser:
  extraHosts:
    - localphishingbox.com
```

## What it does

| Capability | Details |
|---|---|
| Sources | Log files (`generic`, `json`, Laravel, Apache, test-runner), command stdout/stderr (for example `npm run dev` or `docker compose logs -f`), and browser errors via the extension |
| Structured events | type, message, file, line, severity, stack, counts |
| Dedup | fingerprints group repeats (`×N`, first/last seen); IDs, quotes, and long numbers are stripped so one bug stays one row |
| Persistence | SQLite inbox at `~/.config/faultline/inbox.db` (or the OS equivalent) so groups, mutes, and snoozes survive restarts; recent projects, mark-clean offsets, self-log, and the unpacked extension also live under that directory — see [docs/config.md](docs/config.md#data-on-disk) |
| Privacy | Local-only; no Faultline cloud account. Display redacts likely secrets by default (**Show raw** to reveal). Failed browser calls may still store request/response bodies in the local inbox — see [docs/troubleshooting.md](docs/troubleshooting.md#secrets-in-the-inbox) |
| Desktop UI | source health, split inbox + detail, grouped toolbar (filters / sort+follow / Views), clickable stacks, git blame on frames, nearby log lines, source snippet |
| Triage | dismiss until it happens again; mute fingerprint or type (toast **Undo**, or unmute in Settings); snooze 15m / 1h; checked-in ignore rules; mark inbox clean; optional clear on git HEAD change |
| Sourcemaps | remaps generated JS `file:line` (and stack frames) using sibling `.map` files, inline `data:` maps, or loopback HTTP maps; original snippet when `sourcesContent` or the project file is available |
| Notifications | desktop alert on **new** fingerprints only; optional sound themes (`default`, `glass`, `ping`, `soft`, `alert`); click opens Faultline and the editor (Linux; macOS with `terminal-notifier`; Windows balloon) |
| Editor | opens VS Code / Cursor / PhpStorm / custom command at file:line |
| Browser | unpacked extension posts uncaught errors, `unhandledrejection`, some `console.error(Error)`, failed `fetch`, failed XHR (request body and up to 8KB of the response, plus connection failures), and HTTP 200 JSON responses with `success: false` to `127.0.0.1:9477` |
| Self-diagnostics | Faultline’s own errors go to `faultline.log` next to app config and show in the inbox as source `faultline` |

## Log formats

### Generic (default)

Error-like lines (`error`, `fatal`, `panic`, `exception`, `traceback`, `warn`, …) with common stacks from Node, Python, Go, Java, PHP, and Ruby. Info/debug noise is skipped. `file:line` is extracted when present. JSON lines (Pino, Winston, Zap) in a mixed stream are parsed too.

### JSON

Newline-delimited JSON logs. Levels may be strings (`error`, `warn`) or Pino numbers (`50`, `40`). Nested `err` / `error` objects supply type, message, and stack.

### Command

`type: command` runs a shell command in the project folder and parses stdout/stderr with the generic parser:

```yaml
sources:
  - name: vite
    type: command
    path: npm run dev
```

### Laravel

Parses Monolog-style lines such as:

```text
[2026-07-15 14:31:01] local.ERROR: TypeError: ...
#0 /var/www/app/Http/Controllers/PaymentController.php(81): ...
```

Uses the first non-`vendor` frame when choosing file/line.

### Apache error log

Parses common bracketed formats and PHP messages. Access logs are not watched.

### Test runner

`type: testrunner` (or `parser: testrunner` on a command source) understands common **jest / vitest / pytest / go test** failure blocks and jumps to the failing file when present.

Format is sniffed when you add a file; you can override it in the UI.

Compose / multitail / agent-log recipes: [docs/compose.md](docs/compose.md).

## Editor setup

```yaml
editor:
  command: code        # VS Code
  # command: cursor
  # command: phpstorm
  # command: "nvim +{line} {file}"
```

Templates may include `{file}` and `{line}`.

## Inbox

Settings live in `faultline.yaml` under `inbox:`:

```yaml
inbox:
  followLatest: false   # always select the newest error as it arrives
  clearOnCommit: true   # hide current errors when .git/HEAD changes
  ignore:
    - type: DeprecationWarning
    - message: ECONNRESET
    - path: "**/node_modules/**"
    - regex: "heartbeat"
  views:
    - name: Browser
      filter: ""
      source: browser
      severity: error
      sort: recent
```

Ignore rules are checked in. Within a rule every set field must match; any matching rule drops the event. **Save and restart** in Settings applies ignore changes. Fields: `type`, `message`, `path` (glob ok), `source`, `regex`.

**Saved views** remember search (`filter`), severity, source, and sort. Use the toolbar **Views** menu to apply a view, save the current filters (inline name field), or delete a view (confirm).

**Mark clean** dismisses what is on screen and stores log resume offsets so the next launch skips those lines. **Replay logs** forgets file offsets and re-reads log files; browser events stay.

**Dismiss** hides a fingerprint until it occurs again. **Snooze** hides it for 15 minutes or an hour even if it repeats (it returns when the timer ends). **Mute** never shows that fingerprint (or event type) until you unmute it — the toast offers **Undo**, and Settings lists mutes for later recovery. Muting a whole type asks for confirmation first.

Fingerprints treat UUIDs, long hex, quoted strings, and long numbers as interchangeable so the same bug does not split into hundreds of rows. Distinct messages for a group show under **Also seen**. Nearby log lines and a source snippet appear in the detail pane when available.

## Demo

```bash
faultline demo
faultline demo --tui
faultline demo --dir /tmp/faultline-demo
```

Creates a tiny project with an intentional `TypeError`, a log that points at `payments.js`, and a ready `faultline.yaml`. Prefer this over hand-copying sample logs.

Manual sample logs still live under `testdata/` if you want to wire them yourself.

## Website

The marketing site is static HTML in `site/` (no build step), hosted on Cloudflare Pages at [getfaultline.app](https://getfaultline.app) (project name `faultline`). It is **not** Git-connected — push alone does not update production. Deploy with:

```bash
npx wrangler pages deploy site --project-name=faultline
```

Download buttons point at the latest GitHub release assets.

## Docs

| Doc | Contents |
|---|---|
| [docs/config.md](docs/config.md) | YAML fields, CLI flags, data directories |
| [docs/compose.md](docs/compose.md) | Compose / multitail / agent-log watch recipes |
| [docs/troubleshooting.md](docs/troubleshooting.md) | Extension, builds, secrets, empty inbox |
| [docs/contributing.md](docs/contributing.md) | Layout, tests, release + site deploy checklist |
| [PRODUCT.md](PRODUCT.md) / [DESIGN.md](DESIGN.md) | Positioning and visual system |

## Development

```bash
go test ./internal/... ./cmd/...
go vet ./internal/... ./cmd/...
go fmt ./...
wails doctor
wails dev -tags webkit2_41
./build.sh                 # Linux desktop (webkit2_41)
./build.sh windows         # faultline.exe (needs mingw-w64-gcc)
./build.sh windows -nsis   # plus NSIS installer
./build.sh darwin          # macOS desktop (run on a Mac)
./build.sh tui
./build.sh tui windows
./build.sh tui darwin      # TUI cross-compile for macOS
./build.sh extension
./build.sh release v0.1.15         # Linux + Windows + extension zip, publish with gh
./build.sh release v0.1.15 -nsis
NOTES='Bug fixes.' ./build.sh release v0.1.15
```

After a release, bump version links in `site/index.html` and deploy with Wrangler (site is not Git-synced) — details in [docs/contributing.md](docs/contributing.md#release-checklist). Attach macOS `.app` builds from a Mac with `gh release upload`.

## Near-term

- Ship macOS desktop release assets alongside Linux/Windows
- Deepen getfaultline.app copy around the demo and tail-adjacent positioning
