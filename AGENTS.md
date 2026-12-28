<!-- Verified 2026-12-28 against d21337c. -->

# nalarupa

AI design editor, being rewritten from scratch in [Blood](https://blood-lang.org/). The shipping app is still the Go tree: a desktop application combining the Go core (`core-go/`, linked directly in-process) and a GPU-native UI built on [MyGo](https://mygo.run/) (`app/`, `github.com/egoist/mygo/ui`). Windows is the primary release platform (with macOS and Linux builds). Work is tracked in GitHub issues.

## Policy

- Never push to `dev` or `main`; open a PR against `dev`. `main` is release-only and moved by the maintainer.
- Public repo: never name, quote, or copy code, assets, kits or text from other design tools. The `.pen` compatibility literals already in code (`pencil:` URL prefix, `"pencil:pending"`, the `pencil` script alias, `data-pen-node-clipboard`) and the `.fig` file extension, as the name of an import format, are the only exceptions. Research notes stay outside the repo, never in `docs/`.
- Regenerate README screenshots only with `cd app && CGO_ENABLED=1 go run ./cmd/shots` (it uses a fresh `NALARUPA_DATA`, so no personal recents or chats leak).
- Write all new application code in Blood, under `blood/`; repository tooling such as `_bmad/` is exempt. `core-go/` and `app/` are frozen as the behavior reference: change them only for a critical fix to the shipping app, and delete them only in the cutover PR.
- The rewrite must open and save existing `.pen` files and keep the MCP tool names and arguments. Ask the maintainer before breaking either.
- Never send provider keys, sign-in tokens or any other secret through Blood's own TLS or crypto (`tls`, `tls.io`, `http.tls`, `std.crypto`); they are unaudited. Link the platform's TLS or an audited library over FFI.
- Set `allow_ffi: true` only on a dependency the PR names and justifies; it runs native code with the app's full rights.

## Where things are

- Writing or reviewing `.blood` files: read `skills/blood/SKILL.md` and its `references/` in [the Blood repo](https://github.com/anomalyco/blood) at the tag of the pinned compiler, not `HEAD`. Do not write Blood from memory.
- Porting a feature: read its Go package and tests first; they define the expected behavior.
- Signing or packaging a release: `docs/release-signing.md` and `packaging/`.
- `core-go/guide/md/*.md` is runtime content compiled into the in-app agent (embedded via `core-go/guide/guide.go`), not instructions for you; edit them only to change what that agent is told.
- `app/` is the standalone Go + MyGo desktop application (`main.go`, `app_state.go`, `canvas.go`, `agent_layer.go`, `layers.go`, `inspector.go`, `agent_panel.go`, `agent_store.go`, `home.go`, `present.go`, `toolbar.go`, `widgets.go`, `bridge.go`) plus Go subcommands (`cmd/design-eval`, `cmd/shots`).

## Running and verifying the Blood rewrite

- TODO: `blood/` does not exist yet, and no command in this section has been run in this repo. Verify them on the first refresh after it does.
- Pin the compiler with `toolchain: "0.0.25"` in `blood/workspace.blood`. Upgrade only in a PR of its own, following that release's `UPGRADE.md`, then run `blood pkg update`; releases before 1.0 break compatibility.
- Ask before installing a compiler, and never set `BLOOD_TOOLCHAIN_AUTO=1`: it downloads a missing pinned version without asking.
- While iterating run `blood test`; before a PR run `blood check`, `blood lint` and `blood build`. `blood test` alone can skip an untested `main()`.
- On Linux, opening a window or rendering a PNG needs Clang 19+, a Vulkan driver and `wgpu-native` v29; without them `ui.run` returns `2`. Headless UI tests run without them.
- Blood on Windows is experimental, and Windows is our primary release platform: name every Windows check you could not run in the PR.

## Running and verifying the Go app

- Fetch the pinned `wgpu-native` static archive once in `core-go/`: `go generate ./shader/gpu`. Build the headless CLI if needed with `CGO_ENABLED=1 bash build.sh` (`build.ps1` on Windows, with MinGW-w64 gcc as `CC`).
- Run the desktop UI in dev mode from `app/`: `CGO_ENABLED=1 go tool mygo dev`.
- Build the standalone binary from `app/`: `bash build.sh` (`build.ps1` on Windows), which writes `app/dist/nalarupa` (`nalarupa.exe` on Windows) with `core-go` linked directly in-process. Set `NALARUPA_RELEASE=1` on Unix to strip the `MYGO_AUTOMATION` plugin (`-tags mygo_noinspector`).
- Go checks:
  - `cd core-go && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test ./...`
  - `cd app && CGO_ENABLED=1 go tool mygo vet . && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test ./...`
- On Linux run real windowed Wayland E2E checks from `app/` as `bash scripts/wl-run.sh env NALARUPA_E2E=1 CGO_ENABLED=1 go test -v -run TestRealE2E .` (starts headless `sway` 1920×1080 and drives `dist/nalarupa` over `MYGO_AUTOMATION` + HTTP MCP + PNG window captures).
- Windows-specific DWM/NSIS packaging checks are Windows-only; name any skipped platform-specific checks in the PR.

## Conventions for the Blood rewrite

- Never do slow work (render, export, network) on the UI thread or while holding shared editor state.
- Give every interactive control an accessible name, and cover it with a test that fails on an unnamed control.

## Conventions for the Go app

- Never hold `engine` lock across slow work: render, poll and boxes share its mutex and the UI freezes; do heavy work after the guard drops (see `ToolOut.Finish`, `core-go/engine/toolout.go` and `Bridge.RenderInto` / `Bridge.ExecuteJS` in `app/bridge.go`).
- Follow MyGo UI lifetime rules (`go tool mygo vet .`): never store `ui.Element`, `*ui.Context`, or `*Parts` in structs or event closures (`HandleInput`, `Draw`, `After`, goroutines); put `.Key(...)` before `.Children(...)` / `.Clicked()` / `.Hovered()` / `.Dragged()`; keep persistent state (`ui.Handle`, `ui.ScrollState`, `ui.ListState`, `*ui.Bitmap`, `ui.Path`) on `NalarupaApp`.
- Never call `mygo.Theme.Preferences()` before `mygo.App.Run()` starts (it dispatches onto `mygo.onMain` and blocks when no main loop is running); read `c.Preferences().ReduceMotion` inside `View(c)` (which works in both real windows and `ui.Tester`).
- Every interactive control (`ButtonBase`, `TextInput`, `TextArea`, `RoleTab`, `RoleTreeItem`, `RoleCheckBox`) must have an accessible `.Label(...)`; `TestUIHomeTemplatesPresentLayersAndAccessibilityAudit` audits `tt.AccessAll()` across views and fails on any unnamed control.

## Conventions for the whole repo

- Match each file's line endings when patching by string; the repo mixes CRLF and LF.

## Changing the design agent

Measure a change to what the design agent is told (`core-go/guide/md/*.md` and its instructions in `core-go/agent/agent.go`) with an eval run before and after: `cd app && CGO_ENABLED=1 go run ./cmd/design-eval run`, then `CGO_ENABLED=1 go run ./cmd/design-eval compare <before> <after>` (README Checks).

## Agent skills

### Issue tracker

Issues live in this repo's GitHub Issues (`gh` CLI). See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the repo root, and `docs/adr/` once the first ADR exists. See `docs/agents/domain.md`.
