---
title: 'Browser Open/Direct Annotate & URL Fetch-to-Design Toolset (Track B)'
type: feature
ticket: ''
created: '2026-11-30'
status: built
baseline_revision: 'bf77dc07824ad2f35d3178659f322c1ad7b71436'
route: full
route_source: auto
risk: high
review: quick
review_source: auto
lenses_ran: [quick]
review_loop_iteration: 0
context:
  - 'c:/Users/Nadi/Documents/nalarupa-go/_bmad-output/research-browser-annotate-fetch-and-design-a11y-h/research-browser-annotate-fetch-and-design-a11y-h.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** Nalarupa's design agent cannot inspect live web pages directly, users cannot annotate external sites visually into chat/canvas context, and raw HTML or screenshot-only page scrapes inflate context or import WCAG contrast failures.

**Approach:** Add pure-Go `core-go/browser/` built on `github.com/chromedp/chromedp v0.24.0` with a two-mode split: (1) air-gapped headless URL fetching (`--remote-debugging-pipe`, Windows Job Object, Go `net.Dialer.Control` SSRF guard, Cloudflare/WAF interstitial detection, IPI stripping/quarantine, and 3-layer Hybrid IR + `a11y.NormalizePalettePair` WCAG 2.2 AA normalization behind opaque `reference_id` handles), and (2) interactive `VisibleWindow` + `KeepOpen` loopback WebSocket browsing with CDP `Overlay.setInspectMode` and Trusted-Types-safe closed Shadow DOM top-layer annotation pins. Wire 7 off-lock tools into `core-go/engine/`, `core-go/agent/`, MCP, and `app/` UI.

## Boundaries & Constraints

**Always:**
- Enforce socket-level SSRF protection inside `net.Dialer.Control` via `netip.Addr.Unmap()`, blocking loopback, RFC 1918 private, link-local/metadata, multicast, unspecified, and CGNAT `100.64.0.0/10` (with explicit `AllowLoopback` test-only opt-in).
- Bind spawned Chrome/Edge child processes on Windows to `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` without breaking `cmd.SysProcAttr.AdditionalInheritedHandles`.
- Keep all browser I/O, raster/PNG encoding, and CDP calls strictly off `Engine.Lock` via `AgentHooks.CallAsyncTool` and unlocked UI dispatch commands.
- Quarantine all extracted web text inside explicit untrusted-data delimiters, strip hidden/zero-opacity/off-screen DOM nodes, and normalize scraped palette pairs through `a11y.NormalizePalettePair`.
- Follow MyGo UI lifetime rules (`go tool mygo vet .`) and add accessible `.Label(...)` to every interactive UI control in `app/`.

**Never:**
- Never bypass or solve Cloudflare/Turnstile/CAPTCHA challenges automatically.
- Never draw Set-of-Mark numbered boxes over design-reference screenshots.
- Never alter `core-go/guide/md/designing.md` past its `60`-line budget or push to remote branches.

</frozen-after-approval>

## Tasks & Acceptance

**Execution:**
- [ ] Add `github.com/chromedp/chromedp v0.24.0` to `core-go/go.mod` and tidy `core-go` and `app`.
- [ ] Implement `core-go/browser/` (`ssrf.go`, `job_windows.go`, `job_other.go`, `extract.go`, `fetch.go`, `annotate.go`, `store.go`, `browser_test.go`).
- [ ] Wire `AgentHooks.CallAsyncTool`, 7 `ToolSpecs` in `core-go/engine/tools.go`, `core-go/agent/browser_tools.go`, `Shutdown` cleanup, `commands.go` UI commands, `overview.md`, and `agent` tests (`mcp_test.go`, `browser_tools_test.go`).
- [ ] Wire `app/` UI (`agent_panel.go`, `agent_browser.go`, `agent_attachments.go`, `app_state.go`, `agent_browser_test.go`) with `+ Browser` popover, live annotation/reference handlers, `friendlyToolLabel`, and `tt.AccessAll()` audit coverage.
- [ ] Pass `core-go` and `app` vet/test checks (`go tool mygo vet .`, `go vet ./...`, `go test ./...`) after self-review and commit locally on `feat/a11y-harness-and-browser-tools`.

## Verification

- `cd core-go && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test -v ./browser/... && CGO_ENABLED=1 go test ./...`
- `cd app && CGO_ENABLED=1 go tool mygo vet . && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test ./...`
