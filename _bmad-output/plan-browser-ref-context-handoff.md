---
title: 'Browser Reference Context Handoff & Latest Fallback'
type: bugfix
ticket: ''
created: '2026-11-30'
status: built
baseline_revision: '42d1434706e9f1b0e312b6fd27655bc4fd5a5cfe'
route: oneshot
route_source: auto
risk: low
review: quick
review_source: pinned
lenses_ran: [quick]
review_loop_iteration: 0
context: []
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** Fetching a webpage reference in `+ Browser -> Fetch Ref` caches the bundle on the engine, but neither attaches its `reference_id` to `agent_send` prompts nor lists active `reference_id` handles in `get_editor_state`, and deferred-schema clients calling `get_reference_*` without `reference_id` fail with `reference_id is required`.

**Approach:** Add removable web reference chips + `browser_refs` handoff in `app/`, fall back to the latest cached reference when `reference_id` is omitted in `core-go/browser` + `core-go/agent` (updating `toolSpecs`), and expose cached reference handles in `get_editor_state` without taking the engine lock.

</frozen-after-approval>

## Implementation Notes

Oneshot route selected: focused ~100-line cohesive bugfix spanning `core-go/browser`, `core-go/engine`, `core-go/agent`, and `app`.

## Plan Change Log

## Review Triage Log

- Quick inspection of `oneshot.diff` across 10 files: verified `browserRefsSummary` avoids `e.Lock()` reentry by reading `browserMgrs[e]` directly under `browserMgrMu`; verified removable web reference chip follows MyGo `.Key()`/`Label()` rules; verified omitted `reference_id` fallback, `get_editor_state` output, and UI accessibility audit pass cleanly. Zero remaining findings.

## Verification

**Commands:**
- `cd core-go; $env:CGO_ENABLED="1"; go vet ./...; go test ./...` -- expected: all packages exit 0
- `cd app; $env:CGO_ENABLED="1"; go tool mygo vet .; go vet ./...; go test ./...` -- expected: exit 0 with all UI & accessibility tests passing
- `powershell -ExecutionPolicy Bypass -File app/build.ps1` -- expected: builds `app/dist/nalarupa.exe`
