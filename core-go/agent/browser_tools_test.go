package agent

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/naddrzz/nalarupa/core-go/browser"
	"github.com/naddrzz/nalarupa/core-go/engine"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
)

func TestBrowserToolsSSRFAndBlockedChallenge(t *testing.T) {
	e := engine.New(t.TempDir())
	Attach(e)
	defer func() { _ = Shutdown(e) }()

	// SSRF targets must be rejected immediately off-lock.
	for _, badURL := range []string{"http://127.0.0.1:8080/secret", "http://169.254.169.254/latest/meta-data", "file:///etc/passwd"} {
		args, _ := jsonv.Parse([]byte(`{"url":"` + badURL + `"}`))
		out := e.CallTool("fetch_webpage", args)
		if !out.Error {
			t.Fatalf("expected SSRF refusal for %s, got %+v", badURL, out)
		}
	}

	// Blocked challenge returns structured guidance to use browser_open (never retries/bypasses).
	mgr := browserManager(e)
	mgr.FetchFn = func(_ context.Context, opts browser.FetchOptions) (*browser.ReferenceBundle, error) {
		return &browser.ReferenceBundle{
			ID:          "ref_blocked1",
			URL:         opts.URL,
			FinalURL:    opts.URL,
			HTTPStatus:  403,
			Blocked:     true,
			BlockKind:   "cloudflare",
			BlockReason: "HTTP 403 challenge (cf-mitigated=challenge)",
		}, nil
	}
	args, _ := jsonv.Parse([]byte(`{"url":"https://example.com"}`))
	out := e.CallTool("fetch_webpage", args)
	if out.Error {
		t.Fatalf("blocked result should return structured guidance, not tool panic/error: %s", out.Text)
	}
	if !strings.Contains(out.Text, `"status": "blocked"`) || !strings.Contains(out.Text, "browser_open") {
		t.Fatalf("expected blocked status and browser_open hint, got:\n%s", out.Text)
	}
}

func TestBrowserToolsRunOffLockAndServeSlices(t *testing.T) {
	e := engine.New(t.TempDir())
	Attach(e)
	defer func() { _ = Shutdown(e) }()

	mgr := browserManager(e)
	mgr.FetchFn = func(_ context.Context, _ browser.FetchOptions) (*browser.ReferenceBundle, error) {
		return &browser.ReferenceBundle{
			ID:       "ref_demo1",
			URL:      "https://example.com",
			FinalURL: "https://example.com",
			Title:    "Demo Site",
			Viewport: [2]int{1440, 900},
			Overview: "# Web Reference ref_demo1",
			Tokens: browser.DTCGTokenSet{
				Colors: []browser.DTCGColorToken{{
					Name:       "color.primary",
					Type:       "color",
					Confidence: "high",
					VarName:    "--brand-primary",
					Value:      browser.DTCGColorValue{ColorSpace: "srgb", Hex: "#1d4ed8"},
				}},
				Fonts: []string{"Inter"},
			},
			LayoutRoot: &browser.LayoutNode{
				Tag:     "main",
				Role:    "main",
				Section: "hero",
				Box:     [4]float64{0, 0, 1440, 600},
				Opacity: 1,
				Children: []*browser.LayoutNode{{
					Tag:     "h1",
					Text:    "Design Fast",
					Box:     [4]float64{80, 120, 480, 56},
					Opacity: 1,
				}},
			},
			Screenshots: []browser.SectionScreenshot{{
				Name:   "hero",
				Box:    [4]float64{0, 0, 1440, 600},
				Base64: base64.StdEncoding.EncodeToString([]byte("fakepng")),
			}},
		}, nil
	}

	// Simulate an async tool invoking Fetch while the Engine lock is held by a slow UI caller:
	// Note that fetch_webpage's Emit waits until Unlock(), whereas mgr.Fetch itself runs off-lock.
	// Here we test get_reference_tokens / get_reference_layout / get_reference_screenshot while e.Lock() is held.
	fetchArgs, _ := jsonv.Parse([]byte(`{"url":"https://example.com"}`))
	if out := e.CallTool("fetch_webpage", fetchArgs); out.Error || !strings.Contains(out.Text, "ref_demo1") {
		t.Fatalf("unexpected fetch output: %+v", out)
	}

	e.Lock()
	done := make(chan engine.ToolOut, 3)
	go func() {
		a1, _ := jsonv.Parse([]byte(`{"reference_id":"ref_demo1","include_raw_css":false}`))
		done <- e.CallTool("get_reference_tokens", a1)
		a2, _ := jsonv.Parse([]byte(`{"reference_id":"ref_demo1","section":"hero"}`))
		done <- e.CallTool("get_reference_layout", a2)
		a3, _ := jsonv.Parse([]byte(`{"reference_id":"ref_demo1","section_index":0}`))
		done <- e.CallTool("get_reference_screenshot", a3)
	}()

	var outs []engine.ToolOut
	timeout := time.After(2 * time.Second)
	for len(outs) < 3 {
		select {
		case o := <-done:
			outs = append(outs, o)
		case <-timeout:
			e.Unlock()
			t.Fatal("slice tools blocked on held e.Lock()!")
		}
	}
	e.Unlock()

	if outs[0].Error || !strings.Contains(outs[0].Text, "#1d4ed8") || strings.Contains(outs[0].Text, "--brand-primary") {
		t.Fatalf("unexpected tokens output (include_raw_css=false): %s", outs[0].Text)
	}
	if outs[1].Error || !strings.Contains(outs[1].Text, browser.UntrustedWebStart) || !strings.Contains(outs[1].Text, "Design Fast") {
		t.Fatalf("unexpected layout YAML output: %s", outs[1].Text)
	}
	if outs[2].Error || len(outs[2].Images) != 1 {
		t.Fatalf("expected 1 image from get_reference_screenshot, got %+v", outs[2])
	}

	// Unlocked commands work and Shutdown cleans up manager entry.
	emptyObj, _ := jsonv.Parse([]byte(`{}`))
	if tokLatest := e.CallTool("get_reference_tokens", emptyObj); tokLatest.Error || !strings.Contains(tokLatest.Text, "ref_demo1") {
		t.Fatalf("expected omitted reference_id to fall back to latest ref_demo1, got %+v", tokLatest)
	}
	if layLatest := e.CallTool("get_reference_layout", emptyObj); layLatest.Error || !strings.Contains(layLatest.Text, "Design Fast") {
		t.Fatalf("expected omitted reference_id layout fallback to latest ref_demo1, got %+v", layLatest)
	}
	if shotLatest := e.CallTool("get_reference_screenshot", emptyObj); shotLatest.Error || len(shotLatest.Images) != 1 {
		t.Fatalf("expected omitted reference_id screenshot fallback to latest ref_demo1, got %+v", shotLatest)
	}
	if stateOut := e.CallTool("get_editor_state", nil); stateOut.Error || !strings.Contains(stateOut.Text, "ref_demo1") || !strings.Contains(stateOut.Text, "- Web references:") {
		t.Fatalf("expected get_editor_state to expose active web reference IDs without deadlock, got %+v", stateOut)
	}
	if attached, err := formatAttachedBrowserRefs(e, []string{"ref_demo1"}); err != nil || !strings.Contains(attached, "[Attached web reference ref_demo1]") {
		t.Fatalf("expected formatAttachedBrowserRefs to build attached reference block, got %q err=%v", attached, err)
	}
	if _, err := formatAttachedBrowserRefs(e, []string{"ref_missing_id"}); err == nil {
		t.Fatal("expected formatAttachedBrowserRefs to fail explicitly on missing ref_id instead of silently dropping it")
	}

	stReq, _ := jsonv.Parse([]byte(`{"cmd":"browser_status"}`))
	stVal, err := e.Dispatch(stReq)
	if err != nil || jsonv.IsTrue(jsonv.Get(stVal, "open")) {
		t.Fatalf("unexpected browser_status: val=%s err=%v", jsonv.Marshal(stVal), err)
	}
	if err := Shutdown(e); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	browserMgrMu.Lock()
	_, stillPresent := browserMgrs[e]
	browserMgrMu.Unlock()
	if stillPresent {
		t.Fatal("expected Shutdown to remove Engine from browserMgrs")
	}
	if noRef := e.CallTool("get_reference_screenshot", emptyObj); !noRef.Error || !strings.Contains(noRef.Text, "no webpage reference fetched yet") {
		t.Fatalf("expected helpful error when calling slice tool with no fetched refs, got %+v", noRef)
	}
}
