package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func utf8Valid(s string) bool { return utf8.ValidString(s) }

func TestAgentBrowserFriendlyToolLabels(t *testing.T) {
	tools := []string{
		"fetch_webpage",
		"get_reference_tokens",
		"get_reference_layout",
		"get_reference_screenshot",
		"browser_open",
		"browser_annotate",
		"browser_capture_selection",
	}
	for _, name := range tools {
		runLbl := friendlyToolLabel(name, true)
		doneLbl := friendlyToolLabel(name, false)
		if runLbl == "" || runLbl == name {
			t.Errorf("expected friendly running label for %q, got %q", name, runLbl)
		}
		if doneLbl == "" || doneLbl == name || doneLbl == runLbl {
			t.Errorf("expected distinct completed label for %q, got run=%q done=%q", name, runLbl, doneLbl)
		}
	}
}

func TestAgentBrowserPollEventsAndAnnotationAttachment(t *testing.T) {
	a := NewNalarupaApp(t.TempDir())
	a.Init()
	defer a.Close()

	// Encode a valid 4x4 PNG for browser_annotation image attachment check.
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 37, G: 99, B: 235, A: 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	imgB64 := base64.StdEncoding.EncodeToString(pngBuf.Bytes())

	a.ApplyPollResult(PollResult{
		Events: []map[string]any{
			{
				"type":       "browser_status",
				"open":       true,
				"annotating": true,
				"mode":       "inspect",
				"url":        "https://example.com",
			},
			{
				"type":         "browser_reference_ready",
				"reference_id": "ref_ab12",
				"url":          "https://example.com",
				"sections":     float64(3),
				"blocked":      false,
			},
			{
				"type":      "browser_annotation",
				"selector":  ".hero-cta",
				"note":      "Primary CTA styling",
				"image_b64": imgB64,
			},
		},
	}, 100)

	if !a.AgentUI.BrowserSessionOpen || !a.AgentUI.BrowserAnnotating {
		t.Fatalf("expected BrowserSessionOpen && BrowserAnnotating, got open=%v ann=%v", a.AgentUI.BrowserSessionOpen, a.AgentUI.BrowserAnnotating)
	}
	if a.AgentUI.BrowserLastRefID != "ref_ab12" {
		t.Fatalf("expected BrowserLastRefID=ref_ab12, got %q", a.AgentUI.BrowserLastRefID)
	}
	if len(a.AgentUI.PendingBrowserRefs) != 1 || a.AgentUI.PendingBrowserRefs[0].ID != "ref_ab12" || !a.hasPendingAttachments() {
		t.Fatalf("expected PendingBrowserRefs to contain ref_ab12 and count as pending attachment, got %+v", a.AgentUI.PendingBrowserRefs)
	}
	if len(a.AgentUI.PendingImages) != 1 {
		t.Fatalf("expected 1 attached image from browser_annotation, got %d", len(a.AgentUI.PendingImages))
	}
	if !strings.Contains(a.AgentUI.Draft, ".hero-cta") || !strings.Contains(a.AgentUI.Draft, "Primary CTA styling") {
		t.Fatalf("expected annotation selector & note appended to composer Draft, got %q", a.AgentUI.Draft)
	}
	lbl := formatPendingBrowserRefLabel(PendingBrowserRef{ID: "ref_utf8", URL: "https://пример-домен-очень-длинный.example.com"})
	if !strings.Contains(lbl, "… (ref_utf8)") || !utf8Valid(lbl) {
		t.Fatalf("expected rune-safe UTF-8 label truncation, got %q", lbl)
	}

	// Blocked reference_ready shows guidance status without clearing open state.
	a.ApplyPollResult(PollResult{
		Events: []map[string]any{{
			"type":         "browser_reference_ready",
			"reference_id": "ref_blk",
			"url":          "https://example.com/login",
			"blocked":      true,
			"block_reason": "HTTP 403 challenge",
		}},
	}, 200)
	if a.AgentUI.BrowserBusy {
		t.Fatal("expected BrowserBusy=false after browser_reference_ready")
	}
}

func TestAgentBrowserPopoverAccessibilityAudit(t *testing.T) {
	a, tt := newTestApp(t, ui.TesterOptions{})

	if err := tt.Click("New slide deck: 16:9 slides with tokens"); err != nil {
		t.Fatalf("open editor from home: %v", err)
	}

	if err := tt.Click("Attach browser reference or annotate webpage"); err != nil {
		t.Fatalf("click + Browser button: %v", err)
	}
	if !a.AgentUI.BrowserPopoverOpen {
		t.Fatal("expected BrowserPopoverOpen=true after clicking + Browser button")
	}
	assertAllInteractiveControlsNamed(t, tt, "Editor (Browser popover closed session)")

	// Verify active session controls inside popover and web reference chips satisfy accessibility naming.
	a.AgentUI.BrowserSessionOpen = true
	a.AgentUI.BrowserAnnotating = true
	a.AgentUI.BrowserStatusText = "Annotating (inspect): click elements in browser"
	a.addPendingBrowserRef(PendingBrowserRef{ID: "ref_ui99", URL: "https://example.com"})
	tt.Frame()
	assertAllInteractiveControlsNamed(t, tt, "Editor (Browser popover active session + ref chip)")
}
