package main

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/naddrzz/nalarupa/core-go/engine"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
)

func (a *NalarupaApp) viewBrowserRefPopover(c *ui.Context, anchor ui.Element) {
	bp := AnimatedPopover(c, anchor, &a.AgentUI.BrowserPopoverOpen, 0, 1, func() {
		ui.Column(c.Key("attach-browser-menu")).Width(276).Padding(8).Gap(6).Background(C.Panel2).Radius(8).Children(func() {
			ui.Text(c, "Web reference & browser").FontSize(10.5).FontWeight(600).TextColor(C.Muted).Padding(0, 2)

			ui.TextInput(c.Key("browser-url-input"), &a.AgentUI.BrowserURLInput).
				FillWidth().
				Height(28).
				Padding(0, 8).
				Radius(5).
				Background(C.Panel).
				Border(1, C.Field).
				TextColor(C.Text).
				Placeholder("https://example.com").
				PlaceholderColor(C.Ghost).
				FontSize(11).
				Label("Reference webpage URL")

			ui.Row(c.Key("browser-action-row")).FillWidth().Gap(6).Children(func() {
				fetchBtn := ui.ButtonBase(c.Key("browser-fetch-btn")).
					Grow(1).
					Height(26).
					Padding(0, 8).
					Radius(5).
					Row().
					Gap(5).
					Center().
					Disabled(a.AgentUI.BrowserBusy).
					Label("Fetch webpage reference").
					Tooltip("Capture design tokens, layout YAML, and clean screenshots in an isolated browser").
					Cursor(ui.CursorPointer)
				if fetchBtn.Hovered() && !a.AgentUI.BrowserBusy {
					fetchBtn.Background(C.Raised).Border(1, C.Accent)
				} else {
					fetchBtn.Background(C.Panel).Border(1, C.Border)
				}
				fetchBtn.Children(func() {
					ui.Icon(c, IconSVG("globe")).FontSize(11).TextColor(C.Accent).Shrink(0)
					ui.Text(c, "Fetch Ref").FontSize(11).FontWeight(500).TextColor(C.Text).MaxLines(1)
				})
				if fetchBtn.Clicked() && !a.AgentUI.BrowserBusy {
					u := strings.TrimSpace(a.AgentUI.BrowserURLInput)
					if u == "" {
						a.ShowToast("Enter a public https:// URL first.", true)
					} else {
						a.AgentUI.BrowserBusy = true
						a.AgentUI.BrowserStatusText = "Fetching webpage reference…"
						a.AgentUI.BrowserPopoverOpen = false
						a.dispatchBrowserAsync("browser_fetch", map[string]any{"url": u})
					}
				}

				openBtn := ui.ButtonBase(c.Key("browser-open-btn")).
					Grow(1).
					Height(26).
					Padding(0, 8).
					Radius(5).
					Row().
					Gap(5).
					Center().
					Disabled(a.AgentUI.BrowserBusy).
					Label("Open browser for annotation").
					Tooltip("Open an interactive Chromium/Edge window to inspect and annotate elements directly").
					Cursor(ui.CursorPointer)
				if openBtn.Hovered() && !a.AgentUI.BrowserBusy {
					openBtn.Background(C.AccentSoft).Border(1, C.Accent)
				} else {
					openBtn.Background(C.Panel).Border(1, C.Border)
				}
				openBtn.Children(func() {
					ui.Icon(c, IconSVG("cursor")).FontSize(11).TextColor(C.Accent).Shrink(0)
					ui.Text(c, "Open & Annotate").FontSize(11).FontWeight(500).TextColor(C.Text).MaxLines(1)
				})
				if openBtn.Clicked() && !a.AgentUI.BrowserBusy {
					u := strings.TrimSpace(a.AgentUI.BrowserURLInput)
					if u == "" {
						u = strings.TrimSpace(a.AgentUI.BrowserCurrentURL)
					}
					if u == "" {
						a.ShowToast("Enter a URL to open in the browser.", true)
					} else {
						a.AgentUI.BrowserBusy = true
						a.AgentUI.BrowserStatusText = "Opening browser window…"
						a.AgentUI.BrowserPopoverOpen = false
						a.dispatchBrowserAsync("browser_open", map[string]any{"url": u, "mode": "inspect"})
					}
				}
			})

			if a.AgentUI.BrowserSessionOpen {
				ui.Row(c.Key("browser-session-row")).FillWidth().Gap(6).Children(func() {
					toggleLabel := "Start Inspect"
					nextMode := "inspect"
					if a.AgentUI.BrowserAnnotating {
						toggleLabel = "Stop Inspect"
						nextMode = "off"
					}
					toggleBtn := ui.ButtonBase(c.Key("browser-toggle-annotate-btn")).
						Grow(1).
						Height(24).
						Padding(0, 8).
						Radius(5).
						Center().
						Label("Toggle browser annotation mode").
						Cursor(ui.CursorPointer)
					if toggleBtn.Hovered() || a.AgentUI.BrowserAnnotating {
						toggleBtn.Background(C.AccentSoft).Border(1, C.Accent)
					} else {
						toggleBtn.Background(C.Panel).Border(1, C.Border)
					}
					toggleBtn.Children(func() {
						ui.Text(c, toggleLabel).FontSize(10.5).FontWeight(500).TextColor(C.Text).MaxLines(1)
					})
					if toggleBtn.Clicked() {
						a.dispatchBrowserAsync("browser_annotate", map[string]any{"mode": nextMode})
					}

					closeBtn := ui.ButtonBase(c.Key("browser-close-btn")).
						Height(24).
						Padding(0, 8).
						Radius(5).
						Center().
						Label("Close browser session").
						Cursor(ui.CursorPointer)
					if closeBtn.Hovered() {
						closeBtn.Background(C.Danger).Border(1, C.Danger)
					} else {
						closeBtn.Background(C.Panel).Border(1, C.Border)
					}
					closeBtn.Children(func() {
						ui.Text(c, "Close").FontSize(10.5).FontWeight(500).TextColor(C.Text).MaxLines(1)
					})
					if closeBtn.Clicked() {
						a.AgentUI.BrowserPopoverOpen = false
						a.dispatchBrowserAsync("browser_close", nil)
					}
				})
			}

			if st := strings.TrimSpace(a.AgentUI.BrowserStatusText); st != "" {
				ui.Text(c, st).FontSize(10).TextColor(C.Muted).Wrap().Padding(2, 2)
			} else if ref := strings.TrimSpace(a.AgentUI.BrowserLastRefID); ref != "" {
				ui.Text(c, "Latest reference: "+ref).FontSize(10).TextColor(C.Muted).MaxLines(1).Padding(2, 2)
			}
		})
	})
	if bp.Dismissed() {
		a.AgentUI.BrowserBtnHandle.Focus()
	}
}

func (a *NalarupaApp) dispatchBrowserAsync(cmd string, args map[string]any) {
	if a.Bridge == nil {
		return
	}
	bridge := a.Bridge
	win := a.Window
	a.bgWG.Add(1)
	go func() {
		defer a.bgWG.Done()
		if err := bridge.Call(cmd, args, nil); err != nil {
			var open, annotating bool
			var mode, urlStr string
			if stRaw, stErr := bridge.CallRaw("browser_status", nil); stErr == nil {
				open = jsonv.IsTrue(jsonv.Get(stRaw, "open"))
				annotating = jsonv.IsTrue(jsonv.Get(stRaw, "annotating"))
				mode = jsonv.StrOr(jsonv.Get(stRaw, "mode"))
				urlStr = jsonv.StrOr(jsonv.Get(stRaw, "url"))
			}
			if eng := bridge.Engine(); eng != nil {
				eng.Locked(func() {
					eng.Emit(engine.Object("type", "toast", "text", err.Error(), "error", true))
					eng.Emit(engine.Object(
						"type", "browser_status",
						"open", open,
						"annotating", annotating,
						"mode", mode,
						"url", urlStr,
						"error", err.Error(),
					))
				})
			}
		}
		if win != nil && !win.IsDestroyed() {
			win.Update(func() {})
		}
	}()
}

func (a *NalarupaApp) onBrowserStatusEvent(ev map[string]any) {
	open, _ := ev["open"].(bool)
	annotating, _ := ev["annotating"].(bool)
	mode, _ := ev["mode"].(string)
	urlStr, _ := ev["url"].(string)
	errStr, _ := ev["error"].(string)

	a.AgentUI.BrowserBusy = false
	a.AgentUI.BrowserSessionOpen = open
	a.AgentUI.BrowserAnnotating = annotating
	if urlStr != "" {
		a.AgentUI.BrowserCurrentURL = urlStr
		if strings.TrimSpace(a.AgentUI.BrowserURLInput) == "" {
			a.AgentUI.BrowserURLInput = urlStr
		}
	}
	switch {
	case errStr != "":
		a.AgentUI.BrowserStatusText = "Browser error: " + errStr
	case open && annotating:
		a.AgentUI.BrowserStatusText = fmt.Sprintf("Annotating (%s): click elements in browser", mode)
	case open:
		a.AgentUI.BrowserStatusText = "Browser open (annotation paused)"
	default:
		a.AgentUI.BrowserStatusText = "Browser closed"
	}
}

// PendingBrowserRef is a fetched webpage reference staged as context for the next agent prompt.
type PendingBrowserRef struct {
	ID    string
	URL   string
	Title string
}

func (a *NalarupaApp) addPendingBrowserRef(ref PendingBrowserRef) {
	if ref.ID == "" {
		return
	}
	filtered := a.AgentUI.PendingBrowserRefs[:0]
	for _, existing := range a.AgentUI.PendingBrowserRefs {
		if existing.ID != ref.ID {
			filtered = append(filtered, existing)
		}
	}
	a.AgentUI.PendingBrowserRefs = append(filtered, ref)
	if len(a.AgentUI.PendingBrowserRefs) > 4 {
		a.AgentUI.PendingBrowserRefs = a.AgentUI.PendingBrowserRefs[len(a.AgentUI.PendingBrowserRefs)-4:]
	}
}

func (a *NalarupaApp) removePendingBrowserRefAt(idx int) {
	if idx < 0 || idx >= len(a.AgentUI.PendingBrowserRefs) {
		return
	}
	a.AgentUI.PendingBrowserRefs = append(a.AgentUI.PendingBrowserRefs[:idx], a.AgentUI.PendingBrowserRefs[idx+1:]...)
}

func formatPendingBrowserRefLabel(ref PendingBrowserRef) string {
	host := ""
	if u, err := url.Parse(strings.TrimSpace(ref.URL)); err == nil && u.Host != "" {
		host = u.Host
	}
	if host != "" {
		if r := []rune(host); len(r) > 22 {
			host = string(r[:22]) + "…"
		}
		return fmt.Sprintf("%s (%s)", host, ref.ID)
	}
	return ref.ID
}

func (a *NalarupaApp) onBrowserReferenceReadyEvent(ev map[string]any) {
	refID, _ := ev["reference_id"].(string)
	urlStr, _ := ev["url"].(string)
	title, _ := ev["title"].(string)
	blocked, _ := ev["blocked"].(bool)
	reason, _ := ev["block_reason"].(string)
	sections := intVal(ev["sections"])

	a.AgentUI.BrowserBusy = false
	if refID != "" {
		a.AgentUI.BrowserLastRefID = refID
	}
	if urlStr != "" {
		a.AgentUI.BrowserCurrentURL = urlStr
	}
	if blocked {
		msg := "Page blocked automated fetch — use Open & Annotate."
		if reason != "" {
			msg = "Blocked (" + reason + ") — use Open & Annotate."
		}
		a.AgentUI.BrowserStatusText = msg
		a.ShowToast(msg, true)
		return
	}
	a.addPendingBrowserRef(PendingBrowserRef{ID: refID, URL: urlStr, Title: title})
	a.AgentUI.BrowserStatusText = fmt.Sprintf("Ready: %s (%d sections)", refID, sections)
	a.ShowToast("Web reference attached: "+refID, false)
}

func (a *NalarupaApp) onBrowserAnnotationEvent(ev map[string]any) {
	selector, _ := ev["selector"].(string)
	note, _ := ev["note"].(string)
	imgB64, _ := ev["image_b64"].(string)

	if imgB64 != "" {
		if raw, err := base64.StdEncoding.DecodeString(imgB64); err == nil && len(raw) > 0 {
			name := "browser-annotation.png"
			if selector != "" {
				clean := strings.NewReplacer("#", "", ".", "-", " ", "-", "/", "-").Replace(selector)
				if len(clean) > 28 {
					clean = clean[:28]
				}
				name = "browser-" + clean + ".png"
			}
			a.AttachImageBytes(name, raw)
		}
	}

	label := selector
	if label == "" {
		label = "region"
	}
	ctxLine := fmt.Sprintf("[Browser selection: %s]", label)
	if note != "" {
		ctxLine = fmt.Sprintf("[Browser selection: %s — %s]", label, note)
		a.AgentUI.BrowserStatusText = fmt.Sprintf("Pinned %s: %s", label, note)
	} else {
		a.AgentUI.BrowserStatusText = fmt.Sprintf("Captured %s", label)
	}
	if !strings.Contains(a.AgentUI.Draft, ctxLine) {
		if strings.TrimSpace(a.AgentUI.Draft) == "" {
			a.AgentUI.Draft = ctxLine
		} else {
			a.AgentUI.Draft = strings.TrimRight(a.AgentUI.Draft, "\n") + "\n" + ctxLine
		}
	}
	a.ShowToast("Captured browser selection: "+label, false)
}

func intVal(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
