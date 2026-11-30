package browser

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/domsnapshot"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	"github.com/naddrzz/nalarupa/core-go/a11y"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
)

// FetchOptions configures one headless webpage design reference capture.
type FetchOptions struct {
	URL            string
	ViewportWidth  int
	ViewportHeight int
	DarkMode       bool
	Timeout        time.Duration
	AllowLoopback  bool // Test-only: permits 127.0.0.1/::1 httptest servers.
	ExecPath       string
}

var snapshotComputedStyles = []string{
	"color",
	"background-color",
	"border-top-color",
	"border-top-width",
	"font-family",
	"font-size",
	"font-weight",
	"line-height",
	"letter-spacing",
	"padding-top",
	"padding-left",
	"gap",
	"border-radius",
	"box-shadow",
	"display",
	"visibility",
	"opacity",
}

var cssVarDeclRe = regexp.MustCompile(`(--[a-zA-Z0-9_-]+)\s*:\s*([^;}{]+?)(?:;|\s*(?:}|$))`)

type transferBudget struct {
	mu        sync.Mutex
	remaining int64
}

func newTransferBudget(total int64) *transferBudget {
	return &transferBudget{remaining: total}
}

func (b *transferBudget) Reserve(limit int64) (int64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.remaining <= 0 {
		return 0, false
	}
	n := limit
	if n <= 0 || n > b.remaining {
		n = b.remaining
	}
	b.remaining -= n
	return n, true
}

func (b *transferBudget) ReleaseUnused(unused int64) {
	if unused <= 0 {
		return
	}
	b.mu.Lock()
	b.remaining += unused
	b.mu.Unlock()
}

// FindBrowserExecutable locates installed Chrome or Edge on the host (excluding default profile usage).
func FindBrowserExecutable() string {
	candidates := []string{"chrome", "google-chrome", "chromium", "msedge"}
	if runtime.GOOS == "windows" {
		winPaths := []string{
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		}
		for _, p := range winPaths {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	for _, name := range candidates {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func newRefID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return "ref_" + hex.EncodeToString(b[:])
}

// FetchWebpage renders url headless via air-gapped CDP (pipe transport + Windows Job Object +
// Go net.Dialer.Control SSRF guard), returning a compacted 3-layer Hybrid IR bundle.
func FetchWebpage(ctx context.Context, opts FetchOptions) (*ReferenceBundle, error) {
	if _, err := ValidateURL(opts.URL, opts.AllowLoopback); err != nil {
		return nil, err
	}
	if opts.ViewportWidth <= 0 {
		opts.ViewportWidth = 1440
	}
	if opts.ViewportHeight <= 0 {
		opts.ViewportHeight = 900
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	execPath := strings.TrimSpace(opts.ExecPath)
	if execPath == "" {
		execPath = FindBrowserExecutable()
	}
	if execPath == "" {
		return nil, errors.New("no Chrome or Microsoft Edge executable found on PATH or standard install paths")
	}

	runCtx, runCancel := context.WithTimeout(ctx, timeout)
	defer runCancel()

	// Try pipe transport first; fall back cleanly to loopback WebSocket if older Chrome/Edge ESR fails pipe launch.
	bundle, err := fetchWithTransport(runCtx, opts, execPath, false)
	if err != nil && runCtx.Err() == nil && shouldFallbackToWebSocket(err) {
		return fetchWithTransport(runCtx, opts, execPath, true)
	}
	return bundle, err
}

func shouldFallbackToWebSocket(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "pipe") || strings.Contains(msg, "exit status") || strings.Contains(msg, "failed to start")
}

func fetchWithTransport(ctx context.Context, opts FetchOptions, execPath string, useWS bool) (*ReferenceBundle, error) {
	profileDir, err := os.MkdirTemp("", "nalarupa-fetch-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(profileDir) }()

	job, err := NewProcessJob()
	if err != nil {
		return nil, err
	}
	defer func() { _ = job.Close() }()

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(execPath),
		chromedp.UserDataDir(profileDir),
		chromedp.Flag("headless", "new"),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("mute-audio", true),
		chromedp.Flag("disable-features", "FedCm,WebTransport"),
		chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
		chromedp.Flag("enforce-webrtc-ip-permission-check", true),
		chromedp.Flag("window-size", fmt.Sprintf("%d,%d", opts.ViewportWidth, opts.ViewportHeight)),
	)
	if useWS {
		allocOpts = append(allocOpts, remote.WebSocket)
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer allocCancel()

	tabCtx, tabCancel := chromedp.NewContext(allocCtx)
	defer tabCancel()

	baseClient := NewSafeHTTPClient(SafeHTTPOpts{AllowLoopback: opts.AllowLoopback, Timeout: 12 * time.Second})
	// Expose each redirect hop back to Chromium so relative URLs and frame URLs resolve against the committed destination.
	httpClient := &http.Client{
		Transport: baseClient.Transport,
		Timeout:   baseClient.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	var (
		mu             sync.Mutex
		topFrameID     cdp.FrameID
		docStatus      int
		docHeaders     http.Header
		docFinalURL    string
		primaryErr     error
		truncNotes     []string
		sheetIDs       []cdp.StyleSheetID
		loadDone       = make(chan struct{}, 1)
		budget         = newTransferBudget(MaxTotalFetchBytes)
		redirCount     atomic.Int32
		sem            = make(chan struct{}, 6)
	)

	if err := chromedp.Listen(tabCtx, func(ev any) {
		switch e := ev.(type) {
		case *page.EventLoadEventFired:
			select {
			case loadDone <- struct{}{}:
			default:
			}
		case *css.EventStyleSheetAdded:
			if e.Header != nil && !e.Header.IsInline && e.Header.Length > 0 && e.Header.Length <= 256*1024 {
				mu.Lock()
				if len(sheetIDs) < 12 {
					sheetIDs = append(sheetIDs, e.Header.StyleSheetID)
				}
				mu.Unlock()
			}
		case *fetch.EventRequestPaused:
			go handlePausedFetch(tabCtx, httpClient, opts.AllowLoopback, sem, budget, &redirCount, e, func(st int, hdr http.Header, finalURL string, fetchErr error, note string) {
				mu.Lock()
				defer mu.Unlock()
				if note != "" && len(truncNotes) < 8 {
					truncNotes = append(truncNotes, note)
				}
				if e.ResourceType == network.ResourceTypeDocument {
					if topFrameID != "" && e.FrameID != "" && e.FrameID != topFrameID {
						return
					}
					if st > 0 {
						docStatus = st
						docHeaders = hdr
					}
					if finalURL != "" {
						docFinalURL = finalURL
					}
					if fetchErr != nil {
						primaryErr = fetchErr
					}
				}
			})
		}
	}); err != nil {
		return nil, err
	}
	// Listen started the browser process; bind Chromium to the Windows Job Object immediately.
	if cctx := chromedp.FromContext(tabCtx); cctx != nil && cctx.Browser != nil && cctx.Browser.Process() != nil {
		if err := job.AssignPID(cctx.Browser.Process().Pid); err != nil {
			return nil, fmt.Errorf("assign browser process to job: %w", err)
		}
	}

	// Enable domains and configure air-gapped CDP before navigating.
	if _, err := chromedp.Call(tabCtx, page.Enable, page.EnableParams{}); err != nil {
		return nil, err
	}
	_, _ = chromedp.Call(tabCtx, dom.Enable, dom.EnableParams{})
	_, _ = chromedp.Call(tabCtx, css.Enable, cdp.Empty{})
	if _, err := chromedp.Call(tabCtx, network.EmulateNetworkConditionsByRule, network.EmulateNetworkConditionsByRuleParams{
		MatchedNetworkConditions: []*network.Conditions{{
			URLPattern:         "",
			Offline:            true,
			Latency:            0,
			DownloadThroughput: -1,
			UploadThroughput:   -1,
		}},
	}); err != nil {
		return nil, fmt.Errorf("enable air-gap offline rule: %w", err)
	}
	if _, err := chromedp.Call(tabCtx, fetch.Enable, fetch.EnableParams{
		Patterns: []*fetch.RequestPattern{{URLPattern: "*", RequestStage: fetch.RequestStageRequest}},
	}); err != nil {
		return nil, err
	}
	_, _ = chromedp.Call(tabCtx, emulation.SetDeviceMetricsOverride, emulation.SetDeviceMetricsOverrideParams{
		Width:             int64(opts.ViewportWidth),
		Height:            int64(opts.ViewportHeight),
		DeviceScaleFactor: 1,
		Mobile:            opts.ViewportWidth <= 440,
	})
	if opts.DarkMode {
		_, _ = chromedp.Call(tabCtx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}},
		})
	}

	navRes, err := chromedp.Call(tabCtx, page.Navigate, page.NavigateParams{URL: opts.URL})
	if err != nil {
		return nil, err
	}
	if navRes.FrameID != "" {
		mu.Lock()
		topFrameID = navRes.FrameID
		mu.Unlock()
	}
	if navRes.ErrorText != "" {
		mu.Lock()
		pErr := primaryErr
		mu.Unlock()
		if pErr != nil {
			return nil, pErr
		}
		return nil, fmt.Errorf("navigation failed: %s", navRes.ErrorText)
	}

	// Wait for load event or brief fallback settle.
	loadTimer := time.NewTimer(15 * time.Second)
	select {
	case <-loadDone:
		loadTimer.Stop()
	case <-loadTimer.C:
	case <-ctx.Done():
		loadTimer.Stop()
		return nil, ctx.Err()
	}

	mu.Lock()
	pErr := primaryErr
	status := docStatus
	hdrs := docHeaders
	finalURL := docFinalURL
	recordedSheets := append([]cdp.StyleSheetID(nil), sheetIDs...)
	notes := append([]string(nil), truncNotes...)
	mu.Unlock()

	if pErr != nil && status == 0 {
		return nil, pErr
	}
	if finalURL == "" {
		finalURL = opts.URL
	}

	// Allow late fonts/hydration brief settle without holding any Engine lock.
	select {
	case <-time.After(350 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	var domProbe struct {
		Title   string
		Body    string
		HTML    string
		ScrollW float64
		ScrollH float64
	}
	if evalRes, err := evalJS(tabCtx, `(() => ({
		title: document.title || "",
		body: (document.body && document.body.innerText || "").slice(0, 2000),
		html: (document.documentElement && document.documentElement.outerHTML || "").slice(0, 16384),
		scrollW: Math.max(document.documentElement ? document.documentElement.scrollWidth : 0, window.innerWidth),
		scrollH: Math.max(document.documentElement ? document.documentElement.scrollHeight : 0, window.innerHeight)
	}))()`); err == nil && evalRes.Result != nil && evalRes.Result.Value != nil {
		if parsed, err := jsonv.Parse(evalRes.Result.Value); err == nil {
			domProbe.Title = jsonv.StrOr(jsonv.Get(parsed, "title"))
			domProbe.Body = jsonv.StrOr(jsonv.Get(parsed, "body"))
			domProbe.HTML = jsonv.StrOr(jsonv.Get(parsed, "html"))
			domProbe.ScrollW, _ = jsonv.F64(jsonv.Get(parsed, "scrollW"))
			domProbe.ScrollH, _ = jsonv.F64(jsonv.Get(parsed, "scrollH"))
		}
	}

	bundle := &ReferenceBundle{
		ID:         newRefID(),
		URL:        opts.URL,
		FinalURL:   finalURL,
		Title:      domProbe.Title,
		Viewport:   [2]int{opts.ViewportWidth, opts.ViewportHeight},
		DarkMode:   opts.DarkMode,
		FetchedAt:  time.Now(),
		HTTPStatus: status,
	}

	if blocked, kind, reason := DetectInterstitial(status, hdrs, domProbe.Title, domProbe.Body, domProbe.HTML); blocked {
		bundle.Blocked = true
		bundle.BlockKind = kind
		bundle.BlockReason = reason
		bundle.Overview = BuildOverview(bundle)
		return bundle, nil
	}

	// Collect declared --* CSS variables across fetched stylesheets via CDP (CORS-free).
	cssVars := map[string]string{}
	for _, sid := range recordedSheets {
		if stRes, err := chromedp.Call(tabCtx, css.GetStyleSheetText, css.GetStyleSheetTextParams{StyleSheetID: sid}); err == nil {
			for _, m := range cssVarDeclRe.FindAllStringSubmatch(stRes.Text, 128) {
				if len(m) == 3 {
					k, v := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
					if k != "" && v != "" {
						cssVars[k] = v
					}
				}
			}
		}
	}

	// Extract full snapshot via DOMSnapshot.captureSnapshot.
	tTrue := true
	snap, err := chromedp.Call(tabCtx, domsnapshot.CaptureSnapshot, domsnapshot.CaptureSnapshotParams{
		ComputedStyles:                 snapshotComputedStyles,
		IncludePaintOrder:              &tTrue,
		IncludeDOMRects:                &tTrue,
		IncludeBlendedBackgroundColors: &tTrue,
		IncludeTextColorOpacities:      &tTrue,
	})
	if err == nil && len(snap.Documents) > 0 {
		layoutRoot, sections, samples, fonts, spacing, radii, shadows := buildIRFromSnapshot(tabCtx, &snap, cssVars, opts.ViewportWidth, opts.ViewportHeight, opts.DarkMode)
		bundle.LayoutRoot = layoutRoot
		bundle.Sections = sections
		colors, pairs := DistillColors(samples, cssVars)
		bundle.Tokens = DTCGTokenSet{
			Colors:     colors,
			Pairs:      pairs,
			Spacing:    spacing,
			Radii:      radii,
			Shadows:    shadows,
			Fonts:      fonts,
			Typography: extractTypographyTokens(samples),
		}
		bundle.LayoutYAML = StripHiddenAndBuildLayoutYAML(layoutRoot, "", 16000)
	} else {
		notes = append(notes, "DOM snapshot layer unavailable")
	}

	// Capture clean sectioned viewport PNG screenshots (never draw SoM overlays).
	totalH := domProbe.ScrollH
	if totalH < float64(opts.ViewportHeight) {
		totalH = float64(opts.ViewportHeight)
	}
	bundle.Screenshots = captureSectionScreenshots(tabCtx, opts.ViewportWidth, opts.ViewportHeight, totalH, bundle.Sections)
	if len(bundle.Screenshots) == 0 {
		notes = append(notes, "screenshot layer unavailable")
	}
	if bundle.LayoutRoot == nil && len(bundle.Screenshots) == 0 {
		return nil, errors.New("webpage capture produced neither layout snapshot nor screenshots")
	}
	if len(notes) > 0 {
		bundle.TruncatedNote = strings.Join(notes, "; ")
	}
	bundle.Overview = BuildOverview(bundle)
	return bundle, nil
}

func handlePausedFetch(
	tabCtx context.Context,
	client *http.Client,
	allowLoopback bool,
	sem chan struct{},
	budget *transferBudget,
	redirCount *atomic.Int32,
	ev *fetch.EventRequestPaused,
	recordPrimary func(int, http.Header, string, error, string),
) {
	fail := func() {
		_, _ = chromedp.Call(tabCtx, fetch.FailRequest, fetch.FailRequestParams{
			RequestID:   ev.RequestID,
			ErrorReason: network.ErrorReasonBlockedByClient,
		})
	}
	if ev.Request == nil {
		fail()
		return
	}
	if !isAllowedResourceType(ev.ResourceType) {
		fail()
		return
	}
	if _, err := ValidateURL(ev.Request.URL, allowLoopback); err != nil {
		recordPrimary(0, nil, ev.Request.URL, err, "")
		fail()
		return
	}
	method := strings.ToUpper(strings.TrimSpace(ev.Request.Method))
	if method != http.MethodGet && method != http.MethodHead {
		fail()
		return
	}

	select {
	case sem <- struct{}{}:
		defer func() { <-sem }()
	case <-tabCtx.Done():
		fail()
		return
	}

	reserved, ok := budget.Reserve(MaxSubresourceBytes)
	if !ok {
		recordPrimary(0, nil, ev.Request.URL, errors.New("total page transfer budget exceeded"), "total page transfer budget exhausted")
		fail()
		return
	}
	var usedBytes int64
	defer func() {
		budget.ReleaseUnused(reserved - usedBytes)
	}()

	reqHeaders := map[string]string{}
	for k, v := range ev.Request.Headers {
		if strings.EqualFold(k, "accept-encoding") {
			continue
		}
		if s, ok := v.(string); ok {
			reqHeaders[k] = s
		}
	}
	reqCtx, cancel := context.WithTimeout(tabCtx, 12*time.Second)
	defer cancel()

	status, hdr, body, finalURL, truncated, err := SafeDo(reqCtx, client, method, ev.Request.URL, reqHeaders, reserved, allowLoopback)
	usedBytes = int64(len(body))
	if err != nil {
		recordPrimary(0, nil, ev.Request.URL, err, "")
		fail()
		return
	}
	if truncated {
		msg := fmt.Sprintf("rejected oversized %s (%s > %d bytes)", ev.ResourceType, ev.Request.URL, reserved)
		recordPrimary(0, nil, ev.Request.URL, errors.New(msg), msg)
		fail()
		return
	}

	// Preserve redirect hops so Chromium resolves relative URLs against the committed destination.
	if status >= 300 && status < 400 && hdr != nil {
		if loc := strings.TrimSpace(hdr.Get("Location")); loc != "" {
			if redirCount.Add(1) > 10 {
				recordPrimary(status, hdr, ev.Request.URL, errors.New("too many redirects"), "redirect limit exceeded")
				fail()
				return
			}
			baseU, bErr := url.Parse(ev.Request.URL)
			relU, rErr := url.Parse(loc)
			if bErr != nil || rErr != nil {
				recordPrimary(status, hdr, ev.Request.URL, errors.New("invalid redirect URL"), "")
				fail()
				return
			}
			nextURL := baseU.ResolveReference(relU).String()
			if _, vErr := ValidateURL(nextURL, allowLoopback); vErr != nil {
				recordPrimary(status, hdr, nextURL, vErr, "")
				fail()
				return
			}
		}
	}

	recordPrimary(status, hdr, finalURL, nil, "")

	var respHeaders []*fetch.HeaderEntry
	for k, vals := range hdr {
		kl := strings.ToLower(k)
		if kl == "transfer-encoding" || kl == "content-encoding" || kl == "content-length" || kl == "connection" {
			continue
		}
		for _, v := range vals {
			respHeaders = append(respHeaders, &fetch.HeaderEntry{Name: k, Value: v})
		}
	}
	if _, err := chromedp.Call(tabCtx, fetch.FulfillRequest, fetch.FulfillRequestParams{
		RequestID:       ev.RequestID,
		ResponseCode:    int64(status),
		ResponseHeaders: respHeaders,
		Body:            body,
	}); err != nil {
		fail()
	}
}

func isAllowedResourceType(rt network.ResourceType) bool {
	switch rt {
	case network.ResourceTypeDocument,
		network.ResourceTypeStylesheet,
		network.ResourceTypeImage,
		network.ResourceTypeFont,
		network.ResourceTypeScript,
		network.ResourceTypeXHR,
		network.ResourceTypeFetch:
		return true
	default:
		return false
	}
}

func captureSectionScreenshots(ctx context.Context, vw, vh int, totalH float64, sections []SectionSummary) []SectionScreenshot {
	maxShots := 4
	if len(sections) == 0 {
		maxY := math.Min(totalH, float64(vh)*float64(maxShots))
		var shots []SectionScreenshot
		for i := 0; i < maxShots; i++ {
			y := float64(i * vh)
			if i > 0 && y >= maxY-20 {
				break
			}
			ch := math.Min(float64(vh), totalH-y)
			if ch <= 40 && i > 0 {
				break
			}
			if ch <= 0 {
				ch = float64(vh)
			}
			pngBytes := captureClipPNG(ctx, 0, y, float64(vw), ch)
			if len(pngBytes) == 0 {
				break
			}
			shots = append(shots, SectionScreenshot{
				Name:   fmt.Sprintf("viewport-%d", i),
				Box:    [4]float64{0, y, float64(vw), ch},
				PNG:    pngBytes,
				Base64: base64.StdEncoding.EncodeToString(pngBytes),
			})
		}
		return shots
	}

	var shots []SectionScreenshot
	// Capture full top hero viewport first, then distinct major sections below it (max 4).
	heroH := math.Min(float64(vh), totalH)
	if heroPNG := captureClipPNG(ctx, 0, 0, float64(vw), heroH); len(heroPNG) > 0 {
		shots = append(shots, SectionScreenshot{
			Name:   "above-the-fold",
			Box:    [4]float64{0, 0, float64(vw), heroH},
			PNG:    heroPNG,
			Base64: base64.StdEncoding.EncodeToString(heroPNG),
		})
	}
	for _, sec := range sections {
		if len(shots) >= maxShots {
			break
		}
		if sec.Box[3] < 80 || (sec.Box[1] < heroH*0.5 && len(shots) > 0) {
			continue
		}
		clipH := math.Min(float64(vh), math.Max(120, sec.Box[3]))
		pngBytes := captureClipPNG(ctx, 0, sec.Box[1], float64(vw), clipH)
		if len(pngBytes) == 0 {
			continue
		}
		shots = append(shots, SectionScreenshot{
			Name:   sec.Name,
			Box:    [4]float64{0, sec.Box[1], float64(vw), clipH},
			PNG:    pngBytes,
			Base64: base64.StdEncoding.EncodeToString(pngBytes),
		})
	}
	return shots
}

func captureClipPNG(ctx context.Context, x, y, w, h float64) []byte {
	tTrue := true
	res, err := chromedp.Call(ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{
		Format:                page.CaptureScreenshotFormatPng,
		FromSurface:           &tTrue,
		CaptureBeyondViewport: &tTrue,
		Clip: &page.Viewport{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
			Scale:  1,
		},
	})
	if err != nil {
		return nil
	}
	return res.Data
}

func buildIRFromSnapshot(
	ctx context.Context,
	snap *domsnapshot.CaptureSnapshotResult,
	cssVars map[string]string,
	vw, vh int,
	darkMode bool,
) (
	root *LayoutNode,
	sections []SectionSummary,
	samples []ColorSample,
	fonts []string,
	spacing []DTCGDimensionToken,
	radii []DTCGDimensionToken,
	shadows []DTCGShadowToken,
) {
	strAt := func(idx domsnapshot.StringIndex) string {
		i := int(idx)
		if i < 0 || i >= len(snap.Strings) {
			return ""
		}
		return snap.Strings[i]
	}

	styleIndex := map[string]int{}
	for i, name := range snapshotComputedStyles {
		styleIndex[name] = i
	}

	fontCount := map[string]int{}
	spaceCount := map[string]int{}
	radiusCount := map[string]int{}
	shadowCount := map[string]int{}

	defaultGround := [3]float64{1, 1, 1}
	if darkMode {
		defaultGround = [3]float64{0x12 / 255.0, 0x12 / 255.0, 0x12 / 255.0}
	}
	var buildDoc func(docIdx int, offsetX, offsetY float64, baseBG [3]float64, depth int) *LayoutNode
	buildDoc = func(docIdx int, offsetX, offsetY float64, baseBG [3]float64, depth int) *LayoutNode {
		if docIdx < 0 || docIdx >= len(snap.Documents) || depth > 4 {
			return nil
		}
		ds := snap.Documents[docIdx]
		if ds.Nodes == nil || ds.Layout == nil {
			return nil
		}
		nodes := ds.Nodes
		layout := ds.Layout

		layoutByNode := make(map[int]int, len(layout.NodeIndex))
		for li, ni := range layout.NodeIndex {
			layoutByNode[int(ni)] = li
		}

		// Query CSS.getPlatformFontsForNode on the root body/document once if available.
		if docIdx == 0 && len(nodes.BackendNodeID) > 0 {
			for i := range nodes.NodeName {
				if strings.EqualFold(strAt(nodes.NodeName[i]), "BODY") {
					if pushed, err := chromedp.Call(ctx, dom.PushNodesByBackendIDsToFrontend, dom.PushNodesByBackendIDsToFrontendParams{
						BackendNodeIDs: []cdp.BackendNodeID{nodes.BackendNodeID[i]},
					}); err == nil && len(pushed.NodeIDs) > 0 {
						if pf, err := chromedp.Call(ctx, css.GetPlatformFontsForNode, css.GetPlatformFontsForNodeParams{
							NodeID: pushed.NodeIDs[0],
						}); err == nil {
							for _, fu := range pf.Fonts {
								if fu.FamilyName != "" {
									fontCount[fu.FamilyName] += max(1, int(fu.GlyphCount))
								}
							}
						}
					}
					break
				}
			}
		}

		contentDocMap := map[int]int{}
		if nodes.ContentDocumentIndex != nil {
			for k, ni := range nodes.ContentDocumentIndex.Index {
				if k < len(nodes.ContentDocumentIndex.Value) {
					contentDocMap[int(ni)] = int(nodes.ContentDocumentIndex.Value[k])
				}
			}
		}

		count := len(nodes.NodeName)
		built := make([]*LayoutNode, count)
		effBGs := make([][3]float64, count)
		for i := range effBGs {
			effBGs[i] = baseBG
		}
		var roots []*LayoutNode

		readStyle := func(li int, prop string) string {
			pi, ok := styleIndex[prop]
			if !ok || li < 0 || li >= len(layout.Styles) || pi >= len(layout.Styles[li]) {
				return ""
			}
			return strAt(domsnapshot.StringIndex(layout.Styles[li][pi]))
		}

		for ni := 0; ni < count; ni++ {
			name := strAt(nodes.NodeName[ni])
			textVal := ""
			if nodes.NodeType != nil && ni < len(nodes.NodeType) && nodes.NodeType[ni] == 3 {
				textVal = strings.TrimSpace(strAt(nodes.NodeValue[ni]))
			}
			li, hasLayout := layoutByNode[ni]

			ln := &LayoutNode{
				Tag:     strings.ToLower(name),
				Text:    textVal,
				Opacity: 1,
			}
			if hasLayout && li < len(layout.Bounds) && len(layout.Bounds[li]) >= 4 {
				b := layout.Bounds[li]
				ln.Box = [4]float64{
					b[0] - ds.ScrollOffsetX + offsetX,
					b[1] - ds.ScrollOffsetY + offsetY,
					b[2],
					b[3],
				}
				disp := readStyle(li, "display")
				vis := readStyle(li, "visibility")
				opStr := readStyle(li, "opacity")
				if strings.EqualFold(disp, "none") || strings.EqualFold(vis, "hidden") {
					ln.Hidden = true
				}
				if opVal, err := strconv.ParseFloat(opStr, 64); err == nil {
					ln.Opacity = opVal
				}
				bgCol := readStyle(li, "background-color")
				fgCol := readStyle(li, "color")
				bdCol := readStyle(li, "border-top-color")
				bdW := readStyle(li, "border-top-width")
				fontFam := cleanPrimaryFont(readStyle(li, "font-family"))
				fontSz, _ := parsePx(readStyle(li, "font-size"))
				ln.Font = fontFam
				ln.FontSize = fontSz

				if fontFam != "" && !ln.Hidden && ln.Opacity > 0.01 && ln.Box[2] > 0 && ln.Box[3] > 0 {
					fontCount[fontFam]++
				}
				for _, sk := range []string{"padding-top", "padding-left", "gap"} {
					if v, ok := parsePx(readStyle(li, sk)); ok && v > 0 && v <= 200 {
						k := fmt.Sprintf("%.0fpx", math.Round(v))
						spaceCount[k]++
					}
				}
				if rStr := readStyle(li, "border-radius"); rStr != "" && rStr != "0px" {
					if v, ok := parsePx(rStr); ok && v > 0 && v <= 999 {
						k := fmt.Sprintf("%.0fpx", math.Round(v))
						radiusCount[k]++
					}
				}
				if shStr := readStyle(li, "box-shadow"); shStr != "" && shStr != "none" {
					shadowCount[shStr]++
				}

				parentBG := baseBG
				if nodes.ParentIndex != nil && ni < len(nodes.ParentIndex) {
					pi := int(nodes.ParentIndex[ni])
					if pi >= 0 && pi < len(effBGs) {
						parentBG = effBGs[pi]
					}
				}
				nodeBG := parentBG
				ctxHint := classifyContextHint(ln.Tag, nodes.Attributes, ni, snap.Strings)
				if rgba, ok := ParseCSSColor(bgCol); ok && rgba[3] > 0.01 {
					nodeBG = a11y.CompositeOverOpaque(rgba, parentBG)
					ln.BGColor = a11y.FormatHex(nodeBG)
					area := math.Min(10, (ln.Box[2]*ln.Box[3])/10000.0+1)
					samples = append(samples, ColorSample{
						Color:       ln.BGColor,
						Context:     ctxHint,
						AreaWeight:  area,
						Occurrences: 1,
					})
				}
				effBGs[ni] = nodeBG
				pairedBG := a11y.FormatHex(nodeBG)
				if fgCol != "" && !ln.Hidden && ln.Opacity > 0.01 {
					if rgba, ok := ParseCSSColor(fgCol); ok && rgba[3] > 0.01 {
						effFG := a11y.CompositeOverOpaque(rgba, nodeBG)
						ln.TextColor = a11y.FormatHex(effFG)
						samples = append(samples, ColorSample{
							Color:       ln.TextColor,
							PairedBG:    pairedBG,
							Context:     "text",
							IsText:      true,
							FontSize:    fontSz,
							Occurrences: 1,
						})
					}
				}
				if bw, ok := parsePx(bdW); ok && bw > 0 && bdCol != "" {
					if rgba, ok := ParseCSSColor(bdCol); ok && rgba[3] > 0.01 {
						effBD := a11y.CompositeOverOpaque(rgba, nodeBG)
						ln.Border = a11y.FormatHex(effBD)
						samples = append(samples, ColorSample{
							Color:       ln.Border,
							PairedBG:    pairedBG,
							Context:     "border",
							IsBorder:    true,
							Occurrences: 1,
						})
					}
				}

				if isMajorSectionTag(ln.Tag) && ln.Box[2] >= 200 && ln.Box[3] >= 40 && !ln.Hidden && len(sections) < 12 {
					sections = append(sections, SectionSummary{
						Name: fmt.Sprintf("%s-%d", ln.Tag, len(sections)+1),
						Tag:  ln.Tag,
						Box:  ln.Box,
					})
				}
			} else if nodes.ParentIndex != nil && ni < len(nodes.ParentIndex) {
				pi := int(nodes.ParentIndex[ni])
				if pi >= 0 && pi < len(effBGs) {
					effBGs[ni] = effBGs[pi]
				}
			}

			// Propagate visible text into parent container for cleaner compact layout YAML.
			if textVal != "" && nodes.ParentIndex != nil && ni < len(nodes.ParentIndex) {
				pi := int(nodes.ParentIndex[ni])
				if pi >= 0 && pi < len(built) && built[pi] != nil {
					if !built[pi].Hidden && built[pi].Opacity > 0.01 {
						if built[pi].Text == "" {
							built[pi].Text = textVal
						} else if len(built[pi].Text) < 100 {
							built[pi].Text += " " + textVal
						}
						continue
					}
				}
			}

			built[ni] = ln
			if nodes.ParentIndex != nil && ni < len(nodes.ParentIndex) {
				pi := int(nodes.ParentIndex[ni])
				if pi >= 0 && pi < len(built) && built[pi] != nil {
					built[pi].Children = append(built[pi].Children, ln)
				} else {
					roots = append(roots, ln)
				}
			} else {
				roots = append(roots, ln)
			}

			if childDocIdx, ok := contentDocMap[ni]; ok {
				if frameRoot := buildDoc(childDocIdx, ln.Box[0], ln.Box[1], effBGs[ni], depth+1); frameRoot != nil {
					ln.Children = append(ln.Children, frameRoot)
				}
			}
		}

		if len(roots) == 1 {
			return roots[0]
		}
		if len(roots) > 1 {
			return &LayoutNode{
				Tag:      "document",
				Box:      [4]float64{offsetX, offsetY, float64(vw), float64(vh)},
				Opacity:  1,
				Children: roots,
			}
		}
		return nil
	}

	root = buildDoc(0, 0, 0, defaultGround, 0)
	_ = cssVars

	for f := range fontCount {
		fonts = append(fonts, f)
	}
	sort.Slice(fonts, func(i, j int) bool {
		if fontCount[fonts[i]] != fontCount[fonts[j]] {
			return fontCount[fonts[i]] > fontCount[fonts[j]]
		}
		return fonts[i] < fonts[j]
	})

	spacing = topDimensions("spacing", spaceCount, 8)
	radii = topDimensions("radius", radiusCount, 6)
	shadows = topShadows(shadowCount, 4)
	return root, sections, samples, fonts, spacing, radii, shadows
}

func topDimensions(prefix string, counts map[string]int, limit int) []DTCGDimensionToken {
	var keys []string
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	var out []DTCGDimensionToken
	for i, k := range keys {
		if i >= limit {
			break
		}
		val, _ := parsePx(k)
		out = append(out, DTCGDimensionToken{
			Name:  fmt.Sprintf("%s.%d", prefix, i+1),
			Type:  "dimension",
			Value: map[string]any{"value": math.Round(val*100) / 100, "unit": "px"},
			Count: counts[k],
		})
	}
	return out
}

func topShadows(counts map[string]int, limit int) []DTCGShadowToken {
	var keys []string
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	var out []DTCGShadowToken
	for i, k := range keys {
		if i >= limit {
			break
		}
		out = append(out, DTCGShadowToken{
			Name:  fmt.Sprintf("shadow.%d", i+1),
			Type:  "shadow",
			Value: k,
			Count: counts[k],
		})
	}
	return out
}

func extractTypographyTokens(samples []ColorSample) []DTCGTypographyToken {
	_ = samples
	return nil
}

func cleanPrimaryFont(s string) string {
	first, _, _ := strings.Cut(s, ",")
	return strings.Trim(strings.TrimSpace(first), `"'`)
}

func parsePx(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if !strings.HasSuffix(s, "px") {
		return 0, false
	}
	f, err := strconv.ParseFloat(strings.TrimSuffix(s, "px"), 64)
	return f, err == nil
}

func isMajorSectionTag(tag string) bool {
	switch tag {
	case "header", "nav", "main", "section", "article", "aside", "footer":
		return true
	}
	return false
}

func classifyContextHint(tag string, attrs []domsnapshot.ArrayOfStrings, ni int, strs []string) string {
	if ni >= 0 && ni < len(attrs) {
		arr := attrs[ni]
		for i := 0; i+1 < len(arr); i += 2 {
			kIdx, vIdx := int(arr[i]), int(arr[i+1])
			if kIdx < 0 || kIdx >= len(strs) || vIdx < 0 || vIdx >= len(strs) {
				continue
			}
			k := strings.ToLower(strs[kIdx])
			v := strings.ToLower(strs[vIdx])
			if k == "class" || k == "id" {
				switch {
				case strings.Contains(v, "logo") || strings.Contains(v, "brand"):
					return "logo"
				case strings.Contains(v, "cta") || strings.Contains(v, "primary"):
					return "cta"
				}
			}
		}
	}
	if tag == "button" || tag == "a" {
		return "cta"
	}
	return "surface"
}
