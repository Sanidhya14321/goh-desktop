# GoHarness Desktop Beta

A standalone beta desktop app for GoHarness with a Wails v3 host, one native webview, and a TypeScript UI. The installers include GoHarness. Users launch the app from their OS launcher and can use it without a Go installation or a GoHarness command on PATH.

- [Website and benchmarks](https://goh-website-three.vercel.app)
- [Public downloads](https://goh-website-three.vercel.app/downloads/#desktop)
- [GoHarness engine and CLI](https://github.com/GoHarness-dev/goh)

See [engine-version.txt](engine-version.txt) for the verified development engine pin and the Desktop release notes for the engine bundled in a published installer.

## Work in several projects

1. Launch **GoHarness Desktop** from the OS launcher. On macOS, drag the app from the DMG into Applications before opening it.
2. Use **Projects** to open a repository or folder. Pin frequently used folders, filter the list, and switch between projects without closing sessions and terminals from other folders.
3. Click **New session** to talk to GoHarness. If setup is needed, the app opens the provider dialog and returns to the requested project after setup. An empty session offers **Explain this project**, which fills the composer with an editable prompt. A terminal can be opened before a provider is set up. Use the **Needs input** control to jump to an approval or question in any open project.
4. Use the terminal button in the top bar to show the dock. The dock’s **+** opens a real shell in the selected project. Terminal tabs keep running when the dock is hidden or when another project is selected. Use **Split terminal view** to see two panes, and drag the top divider to resize the dock. Rename terminals from the dock and switch to them by name through the palette. Search scrollback in the active pane with the dock’s Find button.
5. Use **Workspace settings** to choose a dark theme, density, terminal font size, default shell, and panel visibility. Pinning, session names, and the selected project persist. With session restoration enabled, the app reopens those tabs on launch.

| Action | macOS | Ubuntu and Windows |
| --- | --- | --- |
| Command palette | Cmd+K or Cmd+Shift+P | Ctrl+K or Ctrl+Shift+P |
| Open project | Cmd+O | Ctrl+O |
| New terminal | Cmd+Shift+T | Ctrl+Shift+T |
| Workspace settings | Cmd+, | Ctrl+, |
| Send message | Cmd+Enter | Ctrl+Enter |
| Find in the conversation | Cmd+F | Ctrl+F |
| Find in the focused terminal | Cmd+F | Ctrl+Shift+F |
| Copy or paste in a terminal | Cmd+C / Cmd+V | Ctrl+Shift+C / Ctrl+Shift+V |

When focused in an Ubuntu or Windows terminal, use Ctrl+Shift+K for the palette. The palette also offers terminal copy, paste, and scrollback clearing. Native menus expose the main workspace actions.

Two GoHarness runs can be active across separate projects or Git worktrees. Two sessions in the same checkout share one writer slot. Up to 12 interactive terminals can be open, with up to two visible in the dock. Terminals are user-operated OS shells and can edit the same files as GoHarness. Quit closes live terminals, and in-app updates wait for active runs and terminals to finish before restarting. Shell processes and their scrollback are tied to the current app launch.

## Folder trust

When you open a folder, Desktop shows its full path and asks whether GoHarness can use it as project context. Trust applies to the folder and its subfolders. Tool actions continue to follow GoHarness permissions. Existing recent folders ask once when you reopen them. Use **Revoke folder trust** in the command palette to review and revoke a saved entry. Finish or cancel any affected agent runs first. Revocation keeps journals and stops idle helpers that lose trust.

## Find and reopen sessions

Choose a project and use **Filter sessions** to find a recent session by its displayed title or ID. Click the preview icon beside a session to see an excerpt, run outcome when available, and the project path. **Open session** switches to that conversation.

Completed replies render Markdown, including code blocks and tables. Use **Copy reply** to copy the loaded Markdown source. **Find in session** searches loaded messages, including collapsed tool output, with previous and next controls.

To branch a conversation, choose **Fork session** in its preview or **Fork current session** in the command palette. The fork copies the completed conversation into a new session in the same project. To relocate a portable GoHarness JSON archive, open the destination project and choose **Import session archive** from its Sessions area or the command palette. GoHarness preserves conversation history and starts the new session with its own tool permission decisions.

## Plan, verify, and export

- Use the paperclip beside the composer or **Attach project files…** in the command palette. The picker inserts editable GoHarness `@` references for text files and PNG, JPEG, GIF, or WebP images inside the session’s project. When you send the message, GoHarness reads eligible files under its existing rules and sends their contents to the configured provider. Image input requires a compatible model. The conversation shows the confirmed filenames and session archives can include file contents.
- Choose **Plan** beside Send to investigate with GoHarness’s read-only project tools. When ready to implement, finish the run, choose **Build**, and send a follow-up in the same session. **Configured agent** uses your GoHarness settings. The selection is saved per session.
- Open **Run history** from the session header or command palette to see recent outcomes and the checks GoHarness recorded. A finished run can have unverified changes. When the engine records a check, its command, result, and available details appear in the run history.
- Use **Export session** from the session header or command palette once the run ends. Choose a Markdown or HTML transcript, or a portable JSON archive. Transcripts omit tool output by default. The portable JSON archive can be imported by GoHarness. Choose a new filename in the native Save dialog and review the output before sharing it.

The [harness feature report](reports/Desktop%20harness%20features.md) and the [project context and branding report](reports/Project%20context%20and%20branding.md) cover the design choices, engine interfaces, and packaged tests.

## Development

Use Go 1.27.5, Node 22.23.4, npm, Python 3.9 or later, and an authenticated GitHub CLI for exact engine asset and provenance downloads. macOS builds need Xcode Command Line Tools. Ubuntu 24.04 builds need `build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`. Windows 11 builds need NSIS on PATH or `MAKENSIS` set to its absolute path. Windows uses the system WebView2 Evergreen runtime.

From this repo:

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go test -race ./...
go vet ./...
```

On this workspace’s Mac, the upstream checkout already contains the required Go toolchain. Set `PATH="$PWD/../harness/research/tooling/go/bin:$PATH"` before building if `go` is missing. The build and fixture scripts can also read an absolute tool path from `GO`.

### Cross-repository checklist

Use this checklist when changing the engine API, Desktop packaging, or the website’s downloads. The `harness`, `desktop`, and `website` checkouts live side by side and each has its own Git history.

- [ ] Run `go test ./...` in `harness`. For changes that affect Desktop, run the workspace smoke test below against the engine built from that checkout.
- [ ] In `desktop`, run the frontend build and `go test ./...`. For release changes, also run the native package smoke tests with the exact stable engine tag from `engine-version.txt` or the proposed new pin. See the [release runbook](docs/RELEASE.md) for the native matrix.
- [ ] In `website`, run `npm test`, `npm run check`, and `npm run test:build` when changing downloads or public release content. Run `npm run check:catalogs` to compare the checked-in catalogs with GitHub. Keep links for benchmarks and release-specific documentation tied to their source tags.
- [ ] For a coordinated release, publish the stable Harness release first, verify it with Desktop’s release dry run, then publish Desktop. Confirm that the website catalog sync picked up the published versions and the engine version recorded in the Desktop release notes.

From `desktop` on macOS or Linux, build both executables into a temporary directory and run the existing Desktop workspace fixture against them. Install the frontend dependencies first with `npm --prefix frontend ci`.

```sh
(
  set -eu
  work="$(mktemp -d)"
  trap 'rm -rf "$work"' EXIT
  go_bin="${GO:-go}"
  engine_revision="$(git -C ../harness rev-parse --short HEAD)"
  (cd ../harness && CGO_ENABLED=0 "$go_bin" build -trimpath \
    -ldflags "-X main.version=dev-$engine_revision" -o "$work/goh" ./cmd/harness)
  npm --prefix frontend run build
  "$go_bin" build -tags production -o "$work/goh-desktop" .
  python3 scripts/smoke.py "$work/goh-desktop" --binary --engine "$work/goh" --mode workspace
)
```

The fixture uses a temporary profile and a scripted loopback model. It checks the Desktop-to-engine flow through session runs, restoration, import, fork, and transcript export.

### Build and test a development package

The following examples read the upstream tag from `engine-version.txt` and use `0.1.10` as a local development version.

```sh
engine_tag="$(cat engine-version.txt)"

# macOS universal
python3 scripts/fetch-engine.py "$engine_tag" darwin-universal .cache/engine-mac
python3 scripts/package.py --target darwin-universal --engine .cache/engine-mac --engine-tag "$engine_tag" --version 0.1.10 --output out/dev-mac
python3 scripts/smoke.py out/dev-mac/goh-desktop-macos-universal.dmg --launcher --mode measure

# Ubuntu 24.04 or later, use amd64 or arm64 to match the machine
arch="$(dpkg --print-architecture)"
python3 scripts/fetch-engine.py "$engine_tag" "linux-$arch" .cache/engine-linux
python3 scripts/package.py --target "linux-$arch" --engine .cache/engine-linux --engine-tag "$engine_tag" --version 0.1.10 --output out/dev-linux
sudo apt install "./out/dev-linux/goh-desktop-ubuntu-$arch.deb"
xvfb-run -a dbus-run-session -- python3 scripts/smoke.py "out/dev-linux/goh-desktop-ubuntu-$arch.deb" --installed --launcher --mode measure
```

```powershell
# Windows PowerShell, set $arch to amd64 or arm64
$arch = "amd64"
$engine_tag = (Get-Content engine-version.txt -Raw).Trim()
python scripts/fetch-engine.py "$engine_tag" "windows-$arch" .cache/engine-windows
python scripts/package.py --target "windows-$arch" --engine .cache/engine-windows --engine-tag "$engine_tag" --version 0.1.10 --output out/dev-windows
python scripts/smoke.py "out/dev-windows/goh-desktop-windows-$arch-installer.exe"
```

Repeat the smoke command with `--mode workspace` for desktop workflows or `--mode audit` for provider failures, rules, contention, recovery, and idle cleanup. On Windows, use the development installer path with the same mode option. The [end-to-end audit](docs/END-TO-END.md) lists coverage, tested platforms, and remaining live checks.

Run `python3 scripts/update-smoke.py --target darwin-universal --engine .cache/engine-mac --upstream ../harness --work "$(mktemp -d /tmp/goh-desktop-update.XXXXXX)"` for the macOS version transition and tamper fixture. On Windows, use the same script with the native Windows target and a new work folder. The fixture uses an ephemeral signing key, the exact upstream source tag archived outside the engine checkout, and a locally stamped version for the new engine. To compare standalone process measurements, run `python3 scripts/measure-engine.py /absolute/path/to/goh`.

For an unpackaged development run, build the frontend, then run `GOH_DESKTOP_ENGINE=/absolute/path/to/goh go run .`. `GOH_DESKTOP_DATA_DIR` optionally selects a separate absolute development data directory. Production builds ignore both overrides.

### Local data and integration

Desktop settings and journals live under the OS user config directory in `GoHarness Desktop`. The preview channel uses `GoHarness Desktop Preview`. Windows caches its embedded engine and notices in a digest-named folder there and removes old cached versions after a successful start. Custom API keys are in a private per-user provider settings file and passed only to the engine through its supported API-key environment setting. Existing GoHarness provider config and browser OAuth credentials stay in GoHarness’s own user locations.

The Go host launches the engine by an absolute path and verifies its reported version. Each helper binds `127.0.0.1:0` and receives a fresh bearer token. The host authenticates `GET /v1/info`, checks the fixed project and session directory, and handles the NDJSON stream and input routes. The webview gets batched display events and the bounded recent portion of durable journals. It has no helper address or token. Exit cancels active streams and stops helpers.

The [existing-app research and UX plan](reports/Desktop%20workflow%20usability.md) explains the usability changes, and the [usability verification](docs/USABILITY-VERIFICATION.md) records the installed tests. The [workspace redesign verification](docs/WORKSPACE.md) records the latest checks. The repository also includes the [release and signing runbook](docs/RELEASE.md), and the [verification and performance report](docs/VERIFICATION.md).
