package agent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/naddrzz/nalarupa/core-go/browser"
	"github.com/naddrzz/nalarupa/core-go/engine"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
)

var (
	browserMgrMu sync.Mutex
	browserMgrs  = map[*engine.Engine]*browser.Manager{}
)

// browserManager returns the per-Engine browser.Manager, creating one on demand off the engine lock.
func browserManager(e *engine.Engine) *browser.Manager {
	if e == nil {
		return nil
	}
	browserMgrMu.Lock()
	if mgr, ok := browserMgrs[e]; ok {
		browserMgrMu.Unlock()
		return mgr
	}
	browserMgrMu.Unlock()

	var dataDir string
	e.Locked(func() { dataDir = e.DataDir })

	mgr := browser.NewManager(dataDir, func(ann browser.Annotation) {
		e.Locked(func() {
			obj := engine.Object(
				"type", "browser_annotation",
				"id", ann.ID,
				"url", ann.URL,
				"title", ann.Title,
				"selector", ann.Selector,
				"tag", ann.Tag,
				"text", ann.Text,
				"note", ann.Note,
			)
			if rawBox, err := json.Marshal(ann.Box); err == nil {
				if v, err := jsonv.Parse(rawBox); err == nil {
					obj.Set("box", v)
				}
			}
			if len(ann.Styles) > 0 {
				if rawSt, err := json.Marshal(ann.Styles); err == nil {
					if v, err := jsonv.Parse(rawSt); err == nil {
						obj.Set("styles", v)
					}
				}
			}
			if ann.CropB64 != "" {
				obj.Set("image_b64", ann.CropB64)
			} else if len(ann.CropPNG) > 0 {
				obj.Set("image_b64", base64.StdEncoding.EncodeToString(ann.CropPNG))
			}
			e.Emit(obj)
		})
	}, func(st browser.SessionStatus) {
		emitBrowserStatus(e, st)
	})

	browserMgrMu.Lock()
	if existing, ok := browserMgrs[e]; ok {
		browserMgrMu.Unlock()
		return existing
	}
	browserMgrs[e] = mgr
	browserMgrMu.Unlock()
	return mgr
}

// CloseBrowser shuts down any active interactive browser session bound to e and cleans up the manager.
func CloseBrowser(e *engine.Engine) {
	if e == nil {
		return
	}
	browserMgrMu.Lock()
	mgr, ok := browserMgrs[e]
	if ok {
		delete(browserMgrs, e)
	}
	browserMgrMu.Unlock()
	if mgr != nil {
		_ = mgr.Close()
	}
}

func emitBrowserStatus(e *engine.Engine, st browser.SessionStatus) {
	if e == nil {
		return
	}
	e.Locked(func() {
		ev := engine.Object(
			"type", "browser_status",
			"open", st.Open,
			"annotating", st.Annotating,
			"mode", st.Mode,
			"url", st.CurrentURL,
			"title", st.Title,
			"annotation_count", jsonv.Int(int64(st.AnnotationCount)),
		)
		if st.Error != "" {
			ev.Set("error", st.Error)
		}
		e.Emit(ev)
	})
}

func callBrowserTool(e *engine.Engine, name string, args jsonv.Value) (engine.ToolOut, bool) {
	switch name {
	case "fetch_webpage":
		return toolFetchWebpage(e, args), true
	case "get_reference_tokens":
		return toolGetReferenceTokens(e, args), true
	case "get_reference_layout":
		return toolGetReferenceLayout(e, args), true
	case "get_reference_screenshot":
		return toolGetReferenceScreenshot(e, args), true
	case "browser_open":
		return toolBrowserOpen(e, args), true
	case "browser_annotate":
		return toolBrowserAnnotate(e, args), true
	case "browser_capture_selection":
		return toolBrowserCaptureSelection(e, args), true
	default:
		return engine.ToolOut{}, false
	}
}

func toolFetchWebpage(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	rawURL := strings.TrimSpace(firstStrArg(args, "url"))
	if rawURL == "" {
		return engine.ToolOut{Text: "url is required", Error: true}
	}
	vw, vh := viewportPreset(args)
	timeout := 30 * time.Second
	if ms, ok := jsonv.F64(jsonv.Get(args, "timeout_ms")); ok && ms > 0 {
		d := time.Duration(int64(ms)) * time.Millisecond
		if d < 3*time.Second {
			d = 3 * time.Second
		}
		if d > 60*time.Second {
			d = 60 * time.Second
		}
		timeout = d
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	mgr := browserManager(e)
	b, err := mgr.Fetch(ctx, browser.FetchOptions{
		URL:            rawURL,
		ViewportWidth:  vw,
		ViewportHeight: vh,
		DarkMode:       jsonv.IsTrue(jsonv.Get(args, "dark_mode")),
		Timeout:        timeout,
	})
	if err != nil {
		return engine.ToolOut{Text: fmt.Sprintf("fetch_webpage failed: %v", err), Error: true}
	}

	e.Locked(func() {
		e.Emit(engine.Object(
			"type", "browser_reference_ready",
			"reference_id", b.ID,
			"url", b.FinalURL,
			"title", b.Title,
			"blocked", b.Blocked,
			"block_kind", b.BlockKind,
			"block_reason", b.BlockReason,
			"sections", jsonv.Int(int64(len(b.Sections))),
			"screenshots", jsonv.Int(int64(len(b.Screenshots))),
		))
	})

	if b.Blocked {
		payload := map[string]any{
			"status":       "blocked",
			"reference_id": b.ID,
			"url":          b.FinalURL,
			"block_kind":   b.BlockKind,
			"block_reason": b.BlockReason,
			"overview":     b.Overview,
			"instruction":  "Target blocked automated fetch (anti-bot/auth/challenge). Never retry or bypass it; call browser_open so the user can view or annotate it directly, or ask the user to upload a screenshot.",
		}
		return jsonToolOut(payload, false)
	}

	return engine.ToolOut{Text: b.Overview}
}

func resolveReference(e *engine.Engine, args jsonv.Value) (*browser.ReferenceBundle, error) {
	mgr := browserManager(e)
	refID := firstStrArg(args, "reference_id", "ref_id")
	if refID == "" {
		return mgr.Latest()
	}
	return mgr.Get(refID)
}

func toolGetReferenceTokens(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	b, err := resolveReference(e, args)
	if err != nil {
		return engine.ToolOut{Text: err.Error(), Error: true}
	}
	tokens := b.Tokens
	includeRaw := true
	if v := jsonv.Get(args, "include_raw_css"); v != nil {
		includeRaw = jsonv.IsTrue(v)
	}
	if !includeRaw {
		copied := make([]browser.DTCGColorToken, len(tokens.Colors))
		for i, c := range tokens.Colors {
			c.VarName = ""
			copied[i] = c
		}
		tokens.Colors = copied
	}
	payload := map[string]any{
		"reference_id": b.ID,
		"url":          b.FinalURL,
		"title":        b.Title,
		"tokens":       tokens,
	}
	return jsonToolOut(payload, false)
}

func toolGetReferenceLayout(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	b, err := resolveReference(e, args)
	if err != nil {
		return engine.ToolOut{Text: err.Error(), Error: true}
	}
	section := strings.TrimSpace(firstStrArg(args, "section"))
	maxBytes := 16000
	if md, ok := jsonv.F64(jsonv.Get(args, "max_depth")); ok && md > 0 && md <= 3 {
		maxBytes = int(md) * 4000
	}
	var yamlText string
	if b.LayoutRoot != nil {
		yamlText = browser.StripHiddenAndBuildLayoutYAML(b.LayoutRoot, section, maxBytes)
	} else {
		yamlText = b.LayoutYAML
	}
	if strings.TrimSpace(yamlText) == "" {
		yamlText = browser.QuarantineWebContent("(no visible layout nodes matched filter)")
	}
	return engine.ToolOut{Text: yamlText}
}

func toolGetReferenceScreenshot(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	b, err := resolveReference(e, args)
	if err != nil {
		return engine.ToolOut{Text: err.Error(), Error: true}
	}
	if len(b.Screenshots) == 0 {
		return engine.ToolOut{Text: fmt.Sprintf("reference %q has no captured screenshots", b.ID), Error: true}
	}

	idx := 0
	if n, ok := jsonv.F64(jsonv.Get(args, "section_index")); ok {
		idx = int(n)
	} else if reg := strings.TrimSpace(firstStrArg(args, "region")); reg != "" {
		if parsedIdx, err := strconv.Atoi(reg); err == nil {
			idx = parsedIdx
		} else {
			low := strings.ToLower(reg)
			for i, sc := range b.Screenshots {
				if strings.Contains(strings.ToLower(sc.Name), low) {
					idx = i
					break
				}
			}
		}
	}
	if idx < 0 || idx >= len(b.Screenshots) {
		idx = 0
	}
	shot := b.Screenshots[idx]
	b64 := shot.Base64
	if b64 == "" && len(shot.PNG) > 0 {
		b64 = base64.StdEncoding.EncodeToString(shot.PNG)
	}
	if b64 == "" {
		return engine.ToolOut{Text: fmt.Sprintf("screenshot section %d (%s) is empty", idx, shot.Name), Error: true}
	}
	return engine.ToolOut{
		Text: fmt.Sprintf("Screenshot %d/%d for %s: section=%q box=[%.0f,%.0f,%.0f,%.0f]",
			idx+1, len(b.Screenshots), b.ID, shot.Name, shot.Box[0], shot.Box[1], shot.Box[2], shot.Box[3]),
		Images: []string{b64},
	}
}

func toolBrowserOpen(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	rawURL := strings.TrimSpace(firstStrArg(args, "url"))
	if rawURL == "" {
		return engine.ToolOut{Text: "url is required", Error: true}
	}
	mode := strings.ToLower(strings.TrimSpace(firstStrArg(args, "mode")))
	if mode == "" {
		mode = "inspect"
	}
	annotate := mode != "off"
	mgr := browserManager(e)
	st, err := mgr.Open(context.Background(), rawURL, annotate)
	if err != nil {
		return engine.ToolOut{Text: fmt.Sprintf("browser_open failed: %v", err), Error: true}
	}
	if mode == "area" {
		st, _, _ = mgr.Annotate("area", "", "")
	}
	emitBrowserStatus(e, st)
	return jsonToolOut(st, false)
}

func toolBrowserAnnotate(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	mode := strings.TrimSpace(firstStrArg(args, "mode"))
	selector := strings.TrimSpace(firstStrArg(args, "selector"))
	note := strings.TrimSpace(firstStrArg(args, "note"))
	if mode == "" && selector == "" {
		mode = "inspect"
	}
	st, ann, err := browserManager(e).Annotate(mode, selector, note)
	if err != nil {
		return engine.ToolOut{Text: err.Error(), Error: true}
	}
	emitBrowserStatus(e, st)
	payload := map[string]any{"status": st}
	if ann != nil {
		payload["annotation"] = ann
	}
	out := jsonToolOut(payload, false)
	if ann != nil {
		if ann.CropB64 != "" {
			out.Images = []string{ann.CropB64}
		} else if len(ann.CropPNG) > 0 {
			out.Images = []string{base64.StdEncoding.EncodeToString(ann.CropPNG)}
		}
	}
	return out
}

func toolBrowserCaptureSelection(e *engine.Engine, args jsonv.Value) engine.ToolOut {
	annID := strings.TrimSpace(firstStrArg(args, "annotation_id", "id"))
	selector := strings.TrimSpace(firstStrArg(args, "selector"))
	includeStyles := true
	if v := jsonv.Get(args, "include_styles"); v != nil {
		includeStyles = jsonv.IsTrue(v)
	}
	ann, err := browserManager(e).CaptureSelection(annID, selector, includeStyles)
	if err != nil {
		return engine.ToolOut{Text: err.Error(), Error: true}
	}
	copied := *ann
	copied.Text = browser.QuarantineWebContent(copied.Text)
	out := jsonToolOut(copied, false)
	if ann.CropB64 != "" {
		out.Images = []string{ann.CropB64}
	} else if len(ann.CropPNG) > 0 {
		out.Images = []string{base64.StdEncoding.EncodeToString(ann.CropPNG)}
	}
	return out
}

func firstStrArg(args jsonv.Value, keys ...string) string {
	for _, k := range keys {
		if s := strings.TrimSpace(jsonv.StrOr(jsonv.Get(args, k))); s != "" {
			return s
		}
	}
	return ""
}

func viewportPreset(args jsonv.Value) (int, int) {
	switch strings.ToLower(strings.TrimSpace(firstStrArg(args, "viewport"))) {
	case "mobile":
		return 390, 844
	case "tablet":
		return 834, 1112
	default:
		return 1440, 900
	}
}

func jsonToolOut(v any, isErr bool) engine.ToolOut {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return engine.ToolOut{Text: fmt.Sprintf("marshal result: %v", err), Error: true}
	}
	return engine.ToolOut{Text: string(b), Error: isErr}
}

// browserRefsSummary returns a compact list of cached reference IDs and URLs without taking e.Lock().
func browserRefsSummary(e *engine.Engine) string {
	if e == nil {
		return ""
	}
	browserMgrMu.Lock()
	mgr := browserMgrs[e]
	browserMgrMu.Unlock()
	if mgr == nil {
		return ""
	}
	list := mgr.List()
	if len(list) == 0 {
		return ""
	}
	parts := make([]string, 0, min(len(list), 5))
	for _, b := range list[:min(len(list), 5)] {
		parts = append(parts, fmt.Sprintf("`%s` (%s)", b.ID, b.FinalURL))
	}
	if len(list) > 5 {
		parts = append(parts, fmt.Sprintf("... +%d more", len(list)-5))
	}
	return strings.Join(parts, ", ")
}

func formatAttachedBrowserRefs(e *engine.Engine, refIDs []string) (string, error) {
	if e == nil || len(refIDs) == 0 {
		return "", nil
	}
	mgr := browserManager(e)
	seen := map[string]bool{}
	var blocks []string
	for _, raw := range refIDs {
		id := strings.TrimSpace(raw)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		b, err := mgr.Get(id)
		if err != nil || b == nil {
			return "", fmt.Errorf("Attached web reference %s is no longer available (fetch it again via + Browser -> Fetch Ref or remove its chip).", id)
		}
		ov := strings.TrimSpace(b.Overview)
		if ov == "" {
			ov = browser.BuildOverview(b)
		}
		blocks = append(blocks, fmt.Sprintf("[Attached web reference %s]\n%s", b.ID, ov))
	}
	return strings.Join(blocks, "\n\n"), nil
}
