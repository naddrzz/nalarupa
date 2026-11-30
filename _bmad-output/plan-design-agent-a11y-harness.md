---
title: 'Design Agent Accessibility Harness & Guide Upgrade (Track A)'
type: feature
ticket: ''
created: '2026-11-29'
status: built
baseline_revision: 'b78787158d258cea8c943c75fbfa4581e9b90718'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran:
  - quick
review_loop_iteration: 1
context:
  - 'c:/Users/Nadi/Documents/nalarupa-go/_bmad-output/research-browser-annotate-fetch-and-design-a11y-h/research-browser-annotate-fetch-and-design-a11y-h.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** Agent-generated screens routinely score 50–65 on TypeSafe/Jev visual accessibility because `core-go/script/validate.go` skips translucent, gradient/image, non-text, target-size, and typography-floor checks, omits compliant hex fixes, and `core-go/guide/md/` lacks concise form, warm-hue, dark-mode, and multi-cue CVD rules.

**Approach:** Add pure-Go `core-go/a11y` (Porter-Duff alpha compositing, unrounded WCAG 2.2 AA + OKLCH perceptual lightness guards, gradient/raster scrim checks, scoped SC 1.4.11 checks, target/typography probes, and 20-step OKLCH binary-search hex fixes grouped by `$variable`), wire it off-lock into `core-go/agent/audit.go`, add a monotonic rollback gate in `core-go/agent/typesafe_eval.go`, and update `core-go/guide/md/`.

## Boundaries & Constraints

**Always:**
- Enforce unrounded WCAG 2.2 AA (`4.5:1` normal; `3:1` large `>=24px` regular or `>=18.66px` bold `>=700`; `4.499:1` fails) on all active text including muted captions, helper text, badges, and placeholders (exempting disabled/inactive controls, logos, and pure decoration).
- Use patent-free CSS Color 4 OKLCH math; quantize suggested `#RRGGBB` strictly above the unrounded floor while preserving hue.
- Run all `a11y` checks, raster sampling, and TypeSafe calls off `Engine.Lock`; perform monotonic rollback via `e.Commit(before)` under `EditGate` + brief `Lock`.
- Preserve `script.IssueLine` single-line `- ` bullets under `"## Issues detected (fix them in the next call)\n"`, existing `script/validate.go` warning strings, and the `<=60` line cap + required substrings in `core-go/guide/md/designing.md`.

**Never:**
- Never embed `apca-w3` or patent-encumbered/non-OSI contrast libraries.
- Never require `>=3:1` borders on controls already identified by visible text or contrasting fills (SC 1.4.11).
- Never name or quote competing canvas design tools, and never add external modules to `core-go/go.mod`.

## I/O & Edge-Case Matrix

| Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----------|--------------|---------------------------|----------------|
| Translucent layered text | Text `#9CA3AF` (`opacity: 0.7`) in semi-transparent card over `#111827` | Porter-Duff `source-over` detects `<4.5:1`; emits ratio + OKLCH hex passing `>=4.5:1` and dark `ΔL_oklch` headroom | Skip `enabled: false` or 0×0 boxes |
| Shared `$var` caption failure | 5 text nodes bound to `$muted` failing `4.5:1` on `$surface` | One grouped issue naming `$muted`, node count, and compliant hex | Fallback to node name/ID for literal hex |
| Dark-mode washed-out gray | Dark surface `#121212`, text passing `4.51:1` with low `ΔL_oklch` | Flags perceptual dark-mode hint with brighter OKLCH hex | Preserve distinct hover/disabled states |
| Text over gradient / image | Text over multi-stop gradient or image fill | Evaluates gradient stops (and raster 5th/95th quantiles when PNG available); emits scrim hint | Static scrim reminder if raster absent |
| Scoped SC 1.4.11 border | Borderless text button vs fill-less input with `#D1D5DB` border on `#FFF` | Flags input border `<3:1` with darker hex; ignores borderless text button | Exempt disabled/decorative hairlines |
| Target & typography floors | Mobile (`W<=440`) `36×32px` CTA, `11px` body, or `28px` fixed input | Flags `<44px` mobile / `<24px` AA target, `<12px` body, cramped `<1.5×` line-height/input | Honor inline links & non-interactive frames |
| Auto-revise regression | Revision increases deterministic a11y violations, adds a new class, or drops TypeSafe score below prior best | Rolls screen back to best snapshot via `e.Commit(before)` under `EditGate`+`Lock` and emits note | No-op if doc switched or hash diverged |

</frozen-after-approval>

## Code Map

- `core-go/a11y/` (new) -- Pure-Go WCAG 2.2 AA math, OKLCH 20-step hex solver, Porter-Duff compositing, scene-graph auditor, raster quantile sampler, and `NormalizePalettePair` (reusable by Track B).
- `core-go/svg/paint.go` (`RGBA8`, `Hex`, `Fills`, `Flat`), `core-go/svg/svg.go` (`NodeSVGAtRaster` returning `view Rect`), `core-go/export/export.go` (`NodeTreeAt`), `core-go/resolve/resolve.go` (`New`, `Resolve`, `RNode`), `core-go/layout/text.go` (`StyleOf`) -- Reuse paint parsing, SVG view origin, `$var`/ref resolution, and text styles.
- `core-go/engine/audit_snap.go` (`AuditSnapshot`, `CaptureAuditSnapshot`) -- Carry cloned `Libs []resolve.Lib` without calling `e.Sync()`/`usvg`.
- `core-go/agent/audit.go` (`AppendDesignAuditWithSnapshot`, `collectDesignAuditSnapshot`) -- Call `a11y.Audit` off-lock, supersede `script/validate.go` bare contrast/typography lines for covered `NodeIDs`, and append deduplicated `script.IssueLine` bullets.
- `core-go/engine/agent.go`, `core-go/engine/typesafe_snap.go`, `core-go/agent/typesafe_eval.go` -- Track per-turn `BestScreenSnapshot` (`ScreenNode`, `VarDefs`, `CompDefs`, `Hash`), `ScreenEvalPlan` (`ViewX`, `ViewY`, `Scale`, `ScreenNode`, `VarDefs`, `CompDefs`), monotonic rollback via `e.Commit(before)`, shared-var/component conflict detection, sibling re-planning on rollback, and guaranteed `tool_done` emission.
- `core-go/guide/md/designing.md` (`<=60` lines in `agent_test.go:131-146`) & `core-go/guide/md/design.md` -- Add concise progressive-disclosure a11y rules without breaking `guide_test.go` or `agent_test.go`.

## Tasks & Acceptance

**Execution:**
- [ ] `core-go/a11y/color.go` -- Implement sRGB linearization, unrounded WCAG 2.2 contrast, Porter-Duff `source-over`, CSS Color 4 sRGB↔OKLab↔OKLCH, `ΔL_oklch`, 20-step binary-search `SuggestCompliantHex` (snap strictly above floor), `SuggestCompliantHexWithEval` (or evaluator-backed helper supporting `iso` ancestor opacity stacks), `SuggestScrim`, and `NormalizePalettePair` (zero dead variables) -- Pure stdlib math core.
- [ ] `core-go/a11y/audit.go` -- Implement `Audit(root, libs, flatsByTop) Report` and `AuditScreen(root, libs, screenID, flats, screenImg, rasterScale, viewOrigin ...float64) Report` (or `image.Image` + `viewOrigin [2]float64`): (1) composited text contrast grouped by `$var` (clearing `fillVar`/`strokeVar` when `descendants` override sets literal color), (2) `SuggestCompliantHex` evaluating candidates through enclosing `opacity < 1` `iso` stacks, (3) paired `fgBgPair` sample compaction + translucent sibling child compositing in `compositeSiblingUnder`, (4) raster scrim sampling passing un-precomposited `(fg, fgAlpha)` (plus `iso` blend) over `Q05`/`Q95`, propagating `iso[0].under.sourceBox`, and subtracting exact SVG `viewOrigin` `(ViewX, ViewY)` at `plan.Scale`, (5) leaf-control-first `isInteractiveControl`/`isTextInput` (catching `"Hero CTA"`, `"Sidebar Toggle"`, `"Card Input"` while excluding plural/group containers), strict `isFocusRing` (no bare `"focus"` match on `"Focus Card"`), and `alpha > 0` check in `hasVisibleStroke`, (6) target-size & typography floors -- Deterministic pre-vision gate.
- [ ] `core-go/a11y/a11y_test.go` -- Unit-test all I/O matrix cases with valid v2.19 schema (`gradientType`/`colors`, `stroke`/`strokeWidth`) plus regressions for `iso` hex suggestions, translucent fg raster scrim, shadow/viewOrigin offset, >12-sample pair preservation, translucent sibling children, compound control names, `"Focus Card"` exemption, `0`-alpha stroke, and nested `descendants` literal override -- Proves correctness.
- [ ] `core-go/engine/audit_snap.go` -- Clone `Libs` into `AuditSnapshot` inside `CaptureAuditSnapshot()` -- Enables off-lock `$var`/ref resolution.
- [ ] `core-go/agent/audit.go` & `core-go/agent/audit_test.go` -- Wire `a11y.Audit` off-lock, stripping `script/validate.go` bare contrast (`(<id>): contrast `) and `<12px` body-text lines superseded by `a11y` findings (so `$var` grouping is clean with zero duplicate contrast bullets); use v2.19 schema in `audit_test.go` (`stroke`/`strokeWidth`, `gradientType`/`colors`) and assert no duplicate contrast bullets plus `#D1D5DB` border `<3:1` check -- Surfacing clean fixes every `execute`.
- [ ] `core-go/export/export.go`, `core-go/engine/agent.go`, `core-go/engine/typesafe_snap.go`, `core-go/agent/typesafe_eval.go`, `core-go/agent/typesafe_eval_test.go` -- Capture SVG render `ViewX, ViewY` (`NodeSVGAtRaster` view origin) + `CompDefs` (referenced `reusable: true` components) in `ScreenEvalPlan` and `BestScreenSnapshot` (cleared on turn/doc/settings reset); restore non-conflicting `CompDefs` & `VarDefs` in `restoreScreenToRoot` (aborting rollback without claiming `RolledBack` if shared dependency conflicts prevent restoring regressing dependency); recompute actual post-restore `ScreenVisualHashWithComponents`; in `RunTurnEndTypeSafeGate`, re-plan/refresh remaining sibling plans if an earlier rollback mutated shared `$var`/`CompDefs` before `emitTypeSafeStart`, and always close `emitTypeSafeDone` if `!outcome.SameDoc` after `emitTypeSafeStart`; add tests covering reusable-component rollback, multi-screen shared `$var` rollback, and SVG drop-shadow raster scrim offset -- Guarantees coherent monotonic rollback.
- [ ] `core-go/guide/md/designing.md`, `core-go/guide/md/design.md` -- Keep `designing.md` `<=60` lines (all required substrings intact) and add concise rules to `design.md` (contrast-first pairs, dark text on bright yellow/orange fills, glare-safe light/dark grounds & elevation, accessible form anatomy, `>=2` visual cues per state for CVD) -- Lifts Turn-1 accessibility without prompt bloat.

**Acceptance Criteria:**
- Given translucent low-contrast text, a `$muted` caption below `4.5:1`, an input with a `<3:1` border, and a `32×32px` mobile CTA, when `execute` completes, then `## Issues detected` emits single-line `- ` bullets with measured ratios, one grouped `$muted` OKLCH hex verified `>=4.5:1` (without duplicate ungrouped `validate.go` contrast lines), the input border fix, and the target warning while ignoring borderless text buttons.
- Given an auto-revise that worsens deterministic a11y violations, introduces a new violation class, or drops TypeSafe score below the turn's best (including edits to shared `$var` or local `reusable` components), when `RunTurnEndTypeSafeGate` finishes, then the screen rolls back cleanly via `e.Commit` (Undo/Redo intact, shared sibling screens handled without stranded `tool_start`) while holding `Engine.Lock` only for the commit, never across rasterization or network calls.
- Given all edits, when `core-go` and `app` vet/test suites run, then all tests pass including `designing.md` line-budget and substring checks.

## Implementation Notes

## Plan Change Log

- **Loopback 1 (from `quick` review findings 1–8):**
  - *Triggering findings:* (1) `agent/audit.go` duplicated `script/validate.go` bare contrast lines alongside grouped `$var` findings; (2) `audit_test.go` / `a11y_test.go` used legacy `stroke:{fill,thickness}` and gradient `stops` instead of v2.19 `strokeWidth`/`colors`; (3) `a11y/audit.go` ignored ancestor `opacity < 1` `iso` layers in `SuggestCompliantHexWithFloor`; (4) `AuditScreen` raster scrim pre-composited `effFGs[0]` over image sentinel black, dropped `iso[0].under.sourceBox`, and miscalculated origin/scale when `svg.VisualBounds` expanded past `ScreenW` due to shadows/outer strokes; (5) `compactSamples` broke `(fg, bg)` pairing above 12 samples and `compositeSiblingUnder` skipped children of `opacity < 1` siblings; (6) `isInteractiveControl`/`isTextInput`/`isFocusRing`/`hasVisibleStroke` missed compound controls (`Hero CTA`), flagged `"Focus Card"`, and missed `0`-alpha strokes; (7) `collectRawRefBody` didn't clear inherited `$var` on `descendants` literal overrides; (8) `BestScreenSnapshot`/`ApplyTypeSafeEvaluationResult`/`RunTurnEndTypeSafeGate` omitted local `reusable` `CompDefs`, stranded `tool_start` on sibling rollback hash mismatch, and misreported partial shared-`$var` rollback.
  - *Amended:* Updated `Code Map`, `Tasks & Acceptance`, and `Design Notes` to specify exact fixes across all 8 findings (`bad_plan` route driven by non-trivial Finding 4 `VisualBounds` alignment + Finding 8 multi-screen/reusable-component rollback design).
  - *Known-bad state avoided:* Partial shared-`$var` rollback claiming `RolledBack = true` with forged `best.Hash`, stranded `tool_start` spinners, non-compliant hex suggestions inside `opacity < 1` groups, and shifted raster scrim coordinates on shadowed screens.
  - *KEEP instructions:* Preserve pure-stdlib `core-go/a11y/color.go` CSS Color 4 OKLab/OKLCH 20-step binary-search math, unrounded `TruncateRatio`/`NeedRatio`, `DarkHeadroomMinDeltaL`, `SuggestScrim`, and `NormalizePalettePair` (deleting dead `_ = fgPole`); preserve `core-go/guide/md/designing.md` (58 lines `<=60` with all required substrings) and `core-go/guide/md/design.md`; preserve `core-go/engine/audit_snap.go` lightweight `Libs` clone; preserve comprehensive test coverage across `a11y_test.go`, `audit_test.go`, and `typesafe_eval_test.go`.

## Review Triage Log

- **Pass 1 (`review: quick`, `lenses_ran: [quick]`):** `0` false, `0` maybe-false, `3` high, `5` medium, `0` low (`bad_plan` triggered by Finding 8 + Finding 4; lower `patch` findings folded into plan re-derivation).
  - `[Finding 1]` `core-go/agent/audit.go:249-262` | Verdict: `medium` | Route: `patch` (folded into loopback) | Evidence: `script/validate.go:326` emits bare `"text \"<name>\" (<id>): contrast ...; change the text or background colour"` and `audit.go:255-262` only filters `body text at`, causing duplicate bullets and ungrouped `$muted` warnings.
  - `[Finding 2]` `core-go/agent/audit_test.go:97,105-108` & `core-go/a11y/a11y_test.go:1478` | Verdict: `medium` | Route: `patch` (folded into loopback) | Evidence: Legacy `stroke:{fill,thickness}` lacked `strokeWidth` so `Email Input` bypassed `checkStrokeContrast` via missing-border branch, and `stops` bypassed `svg.go` `colors`.
  - `[Finding 3]` `core-go/a11y/audit.go:1073-1077,1159,1216,1264,1444,1574` | Verdict: `high` | Route: `patch` (folded into loopback) | Evidence: `SuggestCompliantHexWithFloor` used leaf `fgAlpha` directly over `effBg` without compositing enclosing `iso` (`opacity < 1`) layers, yielding non-compliant hex suggestions inside translucent containers.
  - `[Finding 4]` `core-go/a11y/audit.go:1093-1123,1297-1317` & `core-go/agent/typesafe_eval.go:205-209` | Verdict: `high` | Route: `bad_plan` | Evidence: `applyNodeFills` sentinel `[black,white]` caused `resolveEffectiveFgBg` to pre-composite translucent `fg` against black in `effFGs[0]`; `iso[0].under.sourceBox` was skipped when `outerBg.sourceBox==nil`; `svg/export.go:152-155` shifts viewBox via `VisualBounds(node)` so `Dx()/ScreenW` and `(rn.X,rn.Y)` misalign on shadowed/outer-stroked screens.
  - `[Finding 5]` `core-go/a11y/audit.go:697-715,918-938,993-1033,1826-1850` | Verdict: `medium` | Route: `patch` (folded into loopback) | Evidence: `compactSamples` sorts `fgLayer` and `bgLayer` independently above 12 samples breaking `minPairContrast` alignment, and `compositeSiblingUnder` skips `sib.Kids` when `op < 1`.
  - `[Finding 6]` `core-go/a11y/audit.go:1387-1393,1934-1994,2004-2039` | Verdict: `high` | Route: `patch` (folded into loopback) | Evidence: Region words (`hero`, `card`, `sidebar`) short-circuit before leaf control words (`CTA`, `Toggle`, `Button`, `Input`), bare `"focus"` triggers on `"Focus Card"`, and `hasVisibleStroke` returns `true` for 0-alpha strokes.
  - `[Finding 7]` `core-go/a11y/audit.go:498-522` | Verdict: `medium` | Route: `patch` (folded into loopback) | Evidence: `collectRawRefBody` `descendants` loop fails to clear inherited `fillVar`/`strokeVar` when an override supplies a literal color.
  - `[Finding 8]` `core-go/engine/agent.go:688-694`, `core-go/engine/typesafe_snap.go:741-880`, `core-go/agent/typesafe_eval.go:193,227-230` | Verdict: `high` | Route: `bad_plan` | Evidence: `BestScreenSnapshot` omits local `reusable: true` `CompDefs` despite `ScreenVisualHashWithComponents` hashing them; when `S1` rolls back shared `$muted`, `S2`'s `plan.Hash` diverges and `evaluateSingleScreenPlan` returns at line 229 without `tool_done` (stranding `tool_start`); when `S2` advances first, `conflictOther` skips restoring `$muted` while `ApplyTypeSafeEvaluationResult` falsely sets `RolledBack = true` and `EvaluatedScreenHashes[S1] = best.Hash`.
- **Pass 2 (`review: quick`, `lenses_ran: [quick]`):** `0` false, `0` maybe-false, `2` high, `0` medium, `1` low (all 3 routed as `patch` with targeted regression tests).
  - `[P2-1]` `core-go/a11y/audit.go:1300` | Verdict: `high` | Route: `patch` (fixed) | Evidence: `kIso := childIso` in `walkNode` aliased `childIso`'s backing array across siblings inside `opacity < 1` containers; fixed by cloning `kOuter` and `kIso[idx].under` per child (`TestPass2IsoSiblingIsolationRasterScrimAndMainScopeVarOverride/iso_sibling_isolation`).
  - `[P2-2]` `core-go/a11y/audit.go:1573-1639` | Verdict: `high` | Route: `patch` (fixed) | Evidence: `evalRasterScrim` double-composited `iso` on `isoIdx < 0`, mismatched `effFG`/`effBG` on `isoIdx > 0`, and used `prodOp` on `effBG` in hex/scrim solvers while using `compositeThroughIso` in `evalAtPixel`; unified into one `evalPair` helper with single-`iso` outer/inner recovery (`TestPass2IsoSiblingIsolationRasterScrimAndMainScopeVarOverride/raster_scrim_iso_under_outer_no_double_composite`).
  - `[P2-3]` `core-go/a11y/audit.go:402` | Verdict: `low` | Route: `patch` (fixed) | Evidence: `scopeTagValue` early return on `scope == ""` dropped main-doc `$var` scoping when overriding library component properties/`descendants`; removed early return (`TestPass2IsoSiblingIsolationRasterScrimAndMainScopeVarOverride/library_ref_main_doc_var_scope`).
- **Pass 3 (`review: quick`, `lenses_ran: [quick]`):** `0` false, `0` maybe-false, `2` high, `0` medium, `0` low (both routed as `patch` with regression tests).
  - `[P3-1]` `core-go/a11y/audit.go:1054` | Verdict: `high` | Route: `patch` (fixed) | Evidence: `effectiveSourceInfo` returned early on `u.allOpaque()` inside an `iso` (`opacity < 1`) container, suppressing underlying `outer` image/gradient raster detection; removed the early return so translucent-group containers never hide outer media.
  - `[P3-2]` `core-go/a11y/audit.go:1690-1723` | Verdict: `high` | Route: `patch` (fixed) | Evidence: `scrimProvenSufficient` checked only `iv[len-1].under` directly over `extreme` without scaling alpha by container `opacity` or compositing through lower `iso` layers; replaced with full `expandIsoLayers` + `compositeThroughIso` over `{0,0,0}`/`{1,1,1}` (`TestPass3OpaqueFillInsideIsoOverOuterPhoto`).
- **Pass 4 (`review: quick`, `lenses_ran: [quick]`):** `0` false, `0` maybe-false, `0` high, `2` medium, `2` low (all 4 routed as `patch` with regression tests).
  - `[P4-1]` `core-go/a11y/audit.go:1694` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: `scrimProvenSufficient`'s `len(iso)==0` branch read `outer.samples[0]` and mistook translucent photo sentinels (`opacity < 1` `image`/`shader`) for scrims; added dedicated `scrimSamples` tracking across `bgLayer`, fills, and sibling overlays.
  - `[P4-2]` `core-go/a11y/audit.go:1358` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: Partial overlapping siblings (`!coversTarget`) leaked into large wrapper frame backdrops and lacked a `rectsOverlap(textBox, *sourceBox)` check in `effectiveSourceInfo`; added `partials []bgPartial` per-leaf box resolution in `checkNode` plus `rectsOverlap` inside `effectiveSourceInfo`.
  - `[P4-3]` `core-go/a11y/audit.go:1569` | Verdict: `low` | Route: `patch` (fixed) | Evidence: Guarded `hasOpaqueOuter` (`!hasImage && !hasGrad && !hasShader && len(samples)==1`) and `canRecoverSingleIso` (`len(iso)==1 && len(iso[0].under.samples)<=1`) inside `evalRasterScrim`.
  - `[P4-4]` `core-go/a11y/color.go:451` | Verdict: `low` | Route: `patch` (fixed) | Evidence: Updated `NormalizePalettePair` background fallback to use `SuggestCompliantHexWithEval` compositing `fgRGBA` over `candBG` (`TestPass4ScrimSamplesPartialWrapperAndTranslucentNormalize`).
- **Pass 5 (`review: quick`, `lenses_ran: [quick]`):** `0` false, `0` maybe-false, `0` high, `3` medium, `0` low (all 3 routed as `patch` with regression tests).
  - `[P5-1]` `core-go/a11y/audit.go:998` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: `collectPartialUnder` skipped children of overlapping `clip: true` frames; updated to walk overlapping clipped frames while clamping descendant boxes/sourceBoxes to the intersected clip rect (`TestPass5ClippedPartialZOrderAndOpPartialSiblings/clipped_partial_frame_walks_children_and_clamps_to_clip`).
  - `[P5-2]` `core-go/a11y/audit.go:1006,1147-1191` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: Preserved back-to-front painter z-order when `cur.partials` is non-empty (routing non-opaque fills/gradients/media into `partials` instead of underneath them), cleared `out.scrimSamples` when merging `!rectCovers` media partials, and propagated scaled `local.partials` inside covering `op < 1` siblings (`TestPass5ClippedPartialZOrderAndOpPartialSiblings/later_scrim_and_op_covering_wrapper_with_partial_child`).
  - `[P5-3]` `core-go/guide/md/design.md:50` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: Large-text contrast threshold stated WCAG points `(18px/14px bold)` instead of pixel floors matching `a11y.NeedRatio` and `script/validate.go:320`; updated to `(≥3:1 for ≥24px or ≥18.66px bold)`.
- **Pass 6 (`review: quick`, `lenses_ran: [quick]`):** `0` false, `0` maybe-false, `0` high, `2` medium, `0` low (both routed as `patch` with regression tests).
  - `[P6-1]` `core-go/a11y/audit.go:1038-1047` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: `collectPartialUnder` returned early on `!intersectRect` before checking `!isBounded` (`clip:false` + `Kids>0`) and `compositeSiblingUnder` dropped `&sibBox` clip bounds on children; fixed via `clippedOut` guard and `compositeSiblingUnderWithClip`.
  - `[P6-2]` `core-go/a11y/audit.go:1211-1284` | Verdict: `medium` | Route: `patch` (fixed) | Evidence: Covering `op < 1` siblings with `local.partials` baked `local.samples * op` beneath `local.partials * op`, double-compositing inside the isolation group; represented isolated `op < 1` groups as `bgPartial.groupOp` resolved against `p.layer` prior to single `groupOp` scaling (`TestPass6UnclippedDisjointContainerAndOpSiblingIsolation`).

## Design Notes

- **Unrounded WCAG + OKLCH binary search:** `SuggestCompliantHex` converts the failing color to OKLCH, binary-searches `L` (20 steps) toward `0` or `1`, gamut-maps chroma into sRGB `[0,1]`, quantizes to `#RRGGBB`, and verifies `>= target` unrounded (nudging 1 step past if quantization dipped). When enclosing `iso` (`opacity < 1`) layers exist, candidate evaluation runs the candidate through `iso` over `outerBg`.
- **Variable-grouped root causes & deduplication:** Map node IDs to raw `$varName` fills from `snap.Root` before resolution (clearing when `descendants` overrides with literals); cluster nodes sharing `(class, varName, bgHex, themeKey)` into one issue. In `agent/audit.go`, strip bare `script/validate.go` `contrast` / `body text at` lines for `NodeID`s already covered by `a11y.Audit`.
- **Exact SVG viewBox alignment for raster scrim sampling:** `svg.NodeSVGAtRaster` computes `view := Rect{b.X, b.Y, pw/scale, ph/scale}` from `VisualBounds`. Capture `ViewX, ViewY` on `ScreenEvalPlan` (and update on redraw in `RasterizeScreenPlan`), and translate `(n.X - ViewX)*Scale` inside `sampleTextBackdropRaster` while passing un-precomposited `(fg, fgAlpha)` into `SampleRasterContrast`.
- **Monotonic rollback with reusable components & multi-screen shared dependencies:** Snapshot both `VarDefs` and referenced local `CompDefs` on `ScreenEvalPlan` and `BestScreenSnapshot`. Never report `RolledBack = true` if a shared `VarDef`/`CompDef` conflict prevents restoring the regressing dependency (or recompute actual `restoredHash` from `e.Doc.Root`), and re-plan any remaining sibling screen in `RunTurnEndTypeSafeGate` whose hash changed after an earlier screen rolled back before emitting `tool_start` (always emitting `tool_done` if `!SameDoc` occurs mid-flight).

## Verification

**Commands:**
- `cd core-go && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test ./...` -- expected: exit 0, all existing + new `a11y`, `agent`, `engine`, `guide` tests pass.
- `cd app && CGO_ENABLED=1 go tool mygo vet . && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test ./...` -- expected: exit 0, no regressions in desktop app or accessibility audit tests.
