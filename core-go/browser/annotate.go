package browser

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	stdruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/overlay"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
)

// Annotation captures one user-selected element or visual region with notes & cropped PNG.
type Annotation struct {
	ID        string            `json:"id"`
	URL       string            `json:"url"`
	Title     string            `json:"title,omitempty"`
	Selector  string            `json:"selector"`
	Tag       string            `json:"tag,omitempty"`
	Text      string            `json:"text,omitempty"`
	Note      string            `json:"note,omitempty"`
	Box       [4]float64        `json:"box"`
	Styles    map[string]string `json:"styles,omitempty"`
	CropPNG   []byte            `json:"-"`
	CropB64   string            `json:"-"`
	CreatedAt time.Time         `json:"created_at"`
}

// SessionStatus summarizes the live interactive browser window state.
type SessionStatus struct {
	Open            bool   `json:"open"`
	Annotating      bool   `json:"annotating"`
	Mode            string `json:"mode,omitempty"`
	CurrentURL      string `json:"url,omitempty"`
	Title           string `json:"title,omitempty"`
	AnnotationCount int    `json:"annotation_count"`
	Error           string `json:"error,omitempty"`
}

// Session manages one interactive VisibleWindow Chrome/Edge session for direct visual annotation.
type Session struct {
	mu             sync.Mutex
	pubMu          sync.Mutex
	allocCancel    context.CancelFunc
	tabCtx         context.Context
	tabCancel      context.CancelFunc
	job            *ProcessJob
	tempProfileDir string
	mode           string // "off" | "inspect" | "area" | "pin"
	currentURL     string
	title          string
	topFrameID     cdp.FrameID
	overlayCtxID   runtime.ExecutionContextID
	annotations    []Annotation
	closed         bool
	allowLoop      bool
	onAnnotation   func(Annotation)
	onStatus       func(SessionStatus)
}

const overlayWorldName = "__nalarupa_overlay_world"

func newAnnID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return "ann_" + hex.EncodeToString(b[:])
}

// OpenSession launches a visible, KeepOpen Chrome/Edge window backed by a persistent workspace profile
// (<dataDir>/browser-profile) and wires CDP Overlay + Trusted-Types-safe closed Shadow DOM pins.
func OpenSession(
	parentCtx context.Context,
	dataDir string,
	targetURL string,
	allowLoopback bool,
	onAnnotation func(Annotation),
	onStatus func(SessionStatus),
) (*Session, error) {
	if _, err := ValidateURL(targetURL, allowLoopback); err != nil {
		return nil, err
	}
	execPath := FindBrowserExecutable()
	if execPath == "" {
		return nil, errors.New("no Chrome or Microsoft Edge executable found on PATH or standard install paths")
	}

	var tempProfileDir string
	profileDir := filepath.Join(strings.TrimSpace(dataDir), "browser-profile")
	if strings.TrimSpace(dataDir) == "" {
		var err error
		profileDir, err = os.MkdirTemp("", "nalarupa-browser-profile-*")
		if err != nil {
			return nil, err
		}
		tempProfileDir = profileDir
	} else {
		if err := os.MkdirAll(profileDir, 0o700); err != nil {
			return nil, err
		}
		if stdruntime.GOOS != "windows" {
			_ = os.Chmod(profileDir, 0o700)
			if st, err := os.Stat(profileDir); err != nil || st.Mode().Perm()&0o077 != 0 {
				return nil, fmt.Errorf("browser profile directory %q must be owner-only", profileDir)
			}
		}
	}

	job, err := NewProcessJob()
	if err != nil {
		if tempProfileDir != "" {
			_ = os.RemoveAll(tempProfileDir)
		}
		return nil, err
	}

	// VisibleWindow + remote.WebSocket without KeepOpen ensures allocCancel terminates Chrome on all OSes.
	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(execPath),
		chromedp.UserDataDir(profileDir),
		chromedp.VisibleWindow,
		remote.WebSocket,
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(parentCtx, allocOpts...)
	tabCtx, tabCancel := chromedp.NewContext(allocCtx)

	s := &Session{
		allocCancel:    allocCancel,
		tabCtx:         tabCtx,
		tabCancel:      tabCancel,
		job:            job,
		tempProfileDir: tempProfileDir,
		mode:           "off",
		currentURL:     targetURL,
		allowLoop:      allowLoopback,
		onAnnotation:   onAnnotation,
		onStatus:       onStatus,
	}

	if err := chromedp.Listen(tabCtx, func(ev any) {
		switch e := ev.(type) {
		case *overlay.EventInspectNodeRequested:
			go s.handleInspectNode(e.BackendNodeID)
		case *overlay.EventScreenshotRequested:
			go s.handleAreaScreenshot(e.Viewport)
		case *runtime.EventBindingCalled:
			if e.Name == "__nalarupaEmitAnnotation" {
				if oid := s.getOverlayCtxID(); oid != 0 && e.ExecutionContextID == oid {
					go s.handleOverlayBinding(e.Payload)
				}
			}
		case *page.EventLoadEventFired:
			go s.onPageLoaded()
		case *page.EventFrameNavigated:
			if e.Frame != nil && e.Frame.ParentID == "" && e.Frame.URL != "" {
				s.mu.Lock()
				if e.Frame.ID != "" {
					s.topFrameID = e.Frame.ID
				}
				s.overlayCtxID = 0
				s.currentURL = e.Frame.URL
				s.mu.Unlock()
				s.emitStatus()
			}
		}
	}); err != nil {
		tabCancel()
		allocCancel()
		_ = job.Close()
		if tempProfileDir != "" {
			_ = os.RemoveAll(tempProfileDir)
		}
		return nil, err
	}
	if cctx := chromedp.FromContext(tabCtx); cctx != nil && cctx.Browser != nil && cctx.Browser.Process() != nil {
		if err := job.AssignPID(cctx.Browser.Process().Pid); err != nil {
			tabCancel()
			allocCancel()
			_ = job.Close()
			if tempProfileDir != "" {
				_ = os.RemoveAll(tempProfileDir)
			}
			return nil, fmt.Errorf("assign browser process to job: %w", err)
		}
	}

	go func() {
		<-tabCtx.Done()
		_ = s.Close()
	}()

	_, _ = chromedp.Call(tabCtx, dom.Enable, dom.EnableParams{})
	_, _ = chromedp.Call(tabCtx, css.Enable, cdp.Empty{})
	_, _ = chromedp.Call(tabCtx, overlay.Enable, cdp.Empty{})
	_, _ = chromedp.Call(tabCtx, page.Enable, page.EnableParams{})
	_, _ = chromedp.Call(tabCtx, runtime.Enable, cdp.Empty{})
	_, _ = chromedp.Call(tabCtx, runtime.AddBinding, runtime.AddBindingParams{
		Name:                 "__nalarupaEmitAnnotation",
		ExecutionContextName: overlayWorldName,
	})

	navRes, err := chromedp.Call(tabCtx, page.Navigate, page.NavigateParams{URL: targetURL})
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	if navRes.ErrorText != "" {
		_ = s.Close()
		return nil, fmt.Errorf("navigate %s: %s", targetURL, navRes.ErrorText)
	}
	if navRes.FrameID != "" {
		s.mu.Lock()
		s.topFrameID = navRes.FrameID
		s.mu.Unlock()
	}
	s.emitStatus()
	return s, nil
}

// Status returns a snapshot of the session state.
func (s *Session) Status() SessionStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return SessionStatus{
		Open:            !s.closed,
		Annotating:      !s.closed && s.mode != "off",
		Mode:            s.mode,
		CurrentURL:      s.currentURL,
		Title:           s.title,
		AnnotationCount: len(s.annotations),
	}
}

func (s *Session) emitStatus() {
	if s.onStatus != nil {
		s.onStatus(s.Status())
	}
}

// Annotations returns a copy of collected annotations.
func (s *Session) Annotations() []Annotation {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Annotation, len(s.annotations))
	copy(out, s.annotations)
	return out
}

// SetMode switches the CDP Overlay inspect mode and refreshes the injected Shadow DOM toolbar state.
func (s *Session) SetMode(mode string) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errors.New("browser session is closed")
	}
	ctx := s.tabCtx
	s.mu.Unlock()

	var inspectMode overlay.InspectMode
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "inspect", "element":
		mode = "inspect"
		inspectMode = overlay.InspectModeSearchForNode
	case "area", "region":
		mode = "area"
		inspectMode = overlay.InspectModeCaptureAreaScreenshot
	case "pin":
		mode = "pin"
		inspectMode = overlay.InspectModeNone
	case "off", "":
		mode = "off"
		inspectMode = overlay.InspectModeNone
	default:
		return fmt.Errorf("unknown annotation mode %q (use inspect, area, pin, or off)", mode)
	}

	if _, err := chromedp.Call(ctx, overlay.SetInspectMode, overlay.SetInspectModeParams{
		Mode: inspectMode,
		HighlightConfig: &overlay.HighlightConfig{
			ShowInfo:         true,
			ContentColor:     &cdp.RGBA{R: 96, G: 125, B: 255, A: 0.25},
			BorderColor:      &cdp.RGBA{R: 96, G: 125, B: 255, A: 0.9},
			PaddingColor:     &cdp.RGBA{R: 34, G: 197, B: 94, A: 0.15},
			MarginColor:      &cdp.RGBA{R: 251, G: 191, B: 36, A: 0.15},
			ColorFormat:      overlay.ColorFormatHex,
			ContrastAlgorithm: overlay.ContrastAlgorithmAa,
		},
	}); err != nil {
		return err
	}

	s.mu.Lock()
	s.mode = mode
	s.mu.Unlock()
	s.evalOverlay(ctx, overlaySetModeJS(mode))
	s.emitStatus()
	return nil
}

// Navigate points the live browser window to targetURL.
func (s *Session) Navigate(targetURL string) error {
	if _, err := ValidateURL(targetURL, s.allowLoop); err != nil {
		return err
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errors.New("browser session is closed")
	}
	ctx := s.tabCtx
	s.mu.Unlock()
	navRes, err := chromedp.Call(ctx, page.Navigate, page.NavigateParams{URL: targetURL})
	if err != nil {
		return err
	}
	if navRes.ErrorText != "" {
		return fmt.Errorf("navigate %s: %s", targetURL, navRes.ErrorText)
	}
	s.mu.Lock()
	if navRes.FrameID != "" {
		s.topFrameID = navRes.FrameID
	}
	if s.currentURL == "" {
		s.currentURL = targetURL
	}
	s.mu.Unlock()
	s.emitStatus()
	return nil
}

// PinSelector highlights selector in the closed Shadow DOM overlay and records a note annotation.
func (s *Session) PinSelector(selector, note string) (*Annotation, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, errors.New("browser session is closed")
	}
	ctx := s.tabCtx
	s.mu.Unlock()

	if strings.TrimSpace(selector) == "" {
		return nil, errors.New("selector is required for PinSelector")
	}
	res, err := evalJS(ctx, fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return null;
		const r = el.getBoundingClientRect();
		const cs = getComputedStyle(el);
		return {
			tag: el.tagName.toLowerCase(),
			text: (el.innerText || el.textContent || "").trim().slice(0, 400),
			box: [r.x, r.y, r.width, r.height],
			styles: {
				color: cs.color,
				backgroundColor: cs.backgroundColor,
				fontFamily: cs.fontFamily,
				fontSize: cs.fontSize,
				fontWeight: cs.fontWeight,
				borderRadius: cs.borderRadius
			}
		};
	})()`, jsonv.Marshal(selector)))
	if err != nil {
		return nil, err
	}
	if res.Result == nil || res.Result.Value == nil || string(res.Result.Value) == "null" {
		return nil, fmt.Errorf("selector %q matched no element", selector)
	}
	parsed, err := jsonv.Parse(res.Result.Value)
	if err != nil {
		return nil, err
	}
	boxArr := jsonv.Items(jsonv.Get(parsed, "box"))
	if len(boxArr) != 4 {
		return nil, errors.New("invalid element box")
	}
	var box [4]float64
	for i := 0; i < 4; i++ {
		box[i], _ = jsonv.F64(boxArr[i])
	}
	styles := map[string]string{}
	if stObj := jsonv.Obj(jsonv.Get(parsed, "styles")); stObj != nil {
		stObj.Each(func(k string, v jsonv.Value) {
			if sv, ok := jsonv.Str(v); ok {
				styles[k] = sv
			}
		})
	}
	sx, sy := scrollOffsets(ctx)
	crop := captureViewportClip(ctx, box[0]+sx, box[1]+sy, math.Max(16, box[2]), math.Max(16, box[3]))

	s.mu.Lock()
	urlStr, title := s.currentURL, s.title
	s.mu.Unlock()

	ann := Annotation{
		ID:        newAnnID(),
		URL:       urlStr,
		Title:     title,
		Selector:  selector,
		Tag:       jsonv.StrOr(jsonv.Get(parsed, "tag")),
		Text:      QuarantineWebContent(jsonv.StrOr(jsonv.Get(parsed, "text"))),
		Note:      note,
		Box:       box,
		Styles:    styles,
		CropPNG:   crop,
		CreatedAt: time.Now(),
	}
	if len(crop) > 0 {
		ann.CropB64 = base64.StdEncoding.EncodeToString(crop)
	}
	s.recordAnnotation(ann)
	s.evalOverlay(ctx, overlayAddPinJS(ann.Selector, ann.Note, len(s.Annotations())))
	return &ann, nil
}

// CaptureSelection retrieves an existing annotation by ID (or newest), or captures selector on demand.
func (s *Session) CaptureSelection(annotationID, selector string, includeStyles bool) (*Annotation, error) {
	if strings.TrimSpace(selector) != "" {
		ann, err := s.PinSelector(selector, "")
		if err != nil {
			return nil, err
		}
		if !includeStyles {
			cp := *ann
			cp.Styles = nil
			return &cp, nil
		}
		return ann, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("browser session is closed")
	}
	if len(s.annotations) == 0 {
		return nil, errors.New("no browser annotations captured yet; use browser_annotate or click an element in the browser")
	}
	var match *Annotation
	if strings.TrimSpace(annotationID) == "" {
		cp := s.annotations[len(s.annotations)-1]
		match = &cp
	} else {
		for i := len(s.annotations) - 1; i >= 0; i-- {
			if s.annotations[i].ID == annotationID {
				cp := s.annotations[i]
				match = &cp
				break
			}
		}
	}
	if match == nil {
		return nil, fmt.Errorf("annotation %q not found", annotationID)
	}
	if !includeStyles {
		match.Styles = nil
	}
	return match, nil
}

// Close closes the Chrome/Edge session and its ProcessJob cleanly.
func (s *Session) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.mode = "off"
	tabCancel := s.tabCancel
	allocCancel := s.allocCancel
	job := s.job
	tempDir := s.tempProfileDir
	s.mu.Unlock()

	if tabCancel != nil {
		tabCancel()
	}
	if allocCancel != nil {
		allocCancel()
	}
	var err error
	if job != nil {
		err = job.Close()
	}
	if tempDir != "" {
		_ = os.RemoveAll(tempDir)
	}
	// Wait for any in-flight accepted annotation callback to finish before emitting closed status.
	s.pubMu.Lock()
	s.pubMu.Unlock()
	s.emitStatus()
	return err
}

func (s *Session) recordAnnotation(ann Annotation) {
	s.pubMu.Lock()
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		s.pubMu.Unlock()
		return
	}
	s.annotations = append(s.annotations, ann)
	if len(s.annotations) > 32 {
		s.annotations = s.annotations[len(s.annotations)-32:]
	}
	cb := s.onAnnotation
	s.mu.Unlock()
	if cb != nil {
		cb(ann)
	}
	s.pubMu.Unlock()
	s.emitStatus()
}

func (s *Session) getOverlayCtxID() runtime.ExecutionContextID {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.overlayCtxID
}

func (s *Session) ensureOverlayWorld(ctx context.Context) runtime.ExecutionContextID {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return 0
	}
	oid := s.overlayCtxID
	fid := s.topFrameID
	s.mu.Unlock()
	if oid != 0 {
		return oid
	}
	if fid == "" {
		if ft, err := chromedp.Call(ctx, page.GetFrameTree, cdp.Empty{}); err == nil && ft.FrameTree != nil && ft.FrameTree.Frame != nil {
			fid = ft.FrameTree.Frame.ID
		}
	}
	if fid == "" {
		return 0
	}
	res, err := chromedp.Call(ctx, page.CreateIsolatedWorld, page.CreateIsolatedWorldParams{
		FrameID:   fid,
		WorldName: overlayWorldName,
	})
	if err != nil || res.ExecutionContextID == 0 {
		return 0
	}
	s.mu.Lock()
	if !s.closed {
		if s.topFrameID == "" {
			s.topFrameID = fid
		}
		if s.overlayCtxID == 0 {
			s.overlayCtxID = res.ExecutionContextID
		}
		oid = s.overlayCtxID
	}
	s.mu.Unlock()
	return oid
}

func (s *Session) evalOverlay(ctx context.Context, expr string) {
	oid := s.ensureOverlayWorld(ctx)
	if oid == 0 {
		return
	}
	_, _ = evalJSInContext(ctx, oid, expr)
}

func (s *Session) onPageLoaded() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	ctx := s.tabCtx
	mode := s.mode
	s.mu.Unlock()

	if titleRes, err := evalJS(ctx, `({url: location.href, title: document.title})`); err == nil && titleRes.Result != nil && titleRes.Result.Value != nil {
		if parsed, err := jsonv.Parse(titleRes.Result.Value); err == nil {
			s.mu.Lock()
			if u := jsonv.StrOr(jsonv.Get(parsed, "url")); u != "" {
				s.currentURL = u
			}
			s.title = jsonv.StrOr(jsonv.Get(parsed, "title"))
			s.mu.Unlock()
		}
	}
	s.evalOverlay(ctx, overlayInjectJS(mode))
	s.emitStatus()
}

func (s *Session) handleInspectNode(backendID cdp.BackendNodeID) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	ctx := s.tabCtx
	urlStr, title := s.currentURL, s.title
	s.mu.Unlock()

	pushed, err := chromedp.Call(ctx, dom.PushNodesByBackendIDsToFrontend, dom.PushNodesByBackendIDsToFrontendParams{
		BackendNodeIDs: []cdp.BackendNodeID{backendID},
	})
	if err != nil || len(pushed.NodeIDs) == 0 {
		return
	}
	nodeID := pushed.NodeIDs[0]

	var box [4]float64
	if bm, err := chromedp.Call(ctx, dom.GetBoxModel, dom.GetBoxModelParams{NodeID: nodeID}); err == nil && bm.Model != nil && len(bm.Model.Border) >= 4 {
		q := bm.Model.Border
		box = [4]float64{q[0], q[1], float64(bm.Model.Width), float64(bm.Model.Height)}
	}
	// Resolve remote object so we can read selector, text, and computed styles cleanly.
	var selector, tag, text string
	styles := map[string]string{}
	if resObj, err := chromedp.Call(ctx, dom.ResolveNode, dom.ResolveNodeParams{BackendNodeID: backendID}); err == nil && resObj.Object != nil {
		if cf, err := chromedp.Call(ctx, runtime.CallFunctionOn, runtime.CallFunctionOnParams{
			ObjectID:      resObj.Object.ObjectID,
			ReturnByValue: ptrBool(true),
			FunctionDeclaration: `function() {
				const el = this;
				function sel(n) {
					if (!n || n.nodeType !== 1) return "";
					if (n.id) return "#" + CSS.escape(n.id);
					let p = n.tagName.toLowerCase();
					if (n.classList && n.classList.length) {
						p += "." + Array.from(n.classList).slice(0, 2).map(c => CSS.escape(c)).join(".");
					}
					return p;
				}
				const cs = getComputedStyle(el);
				const r = el.getBoundingClientRect();
				return {
					selector: sel(el),
					tag: el.tagName.toLowerCase(),
					text: (el.innerText || el.textContent || "").trim().slice(0, 400),
					rect: [r.x, r.y, r.width, r.height],
					styles: {
						color: cs.color,
						backgroundColor: cs.backgroundColor,
						fontFamily: cs.fontFamily,
						fontSize: cs.fontSize,
						fontWeight: cs.fontWeight,
						borderRadius: cs.borderRadius
					}
				};
			}`,
		}); err == nil && cf.Result != nil && cf.Result.Value != nil {
			if parsed, err := jsonv.Parse(cf.Result.Value); err == nil {
				selector = jsonv.StrOr(jsonv.Get(parsed, "selector"))
				tag = jsonv.StrOr(jsonv.Get(parsed, "tag"))
				text = jsonv.StrOr(jsonv.Get(parsed, "text"))
				if arr := jsonv.Items(jsonv.Get(parsed, "rect")); len(arr) == 4 && box[2] <= 0 {
					for i := 0; i < 4; i++ {
						box[i], _ = jsonv.F64(arr[i])
					}
				}
				if stObj := jsonv.Obj(jsonv.Get(parsed, "styles")); stObj != nil {
					stObj.Each(func(k string, v jsonv.Value) {
						if sv, ok := jsonv.Str(v); ok {
							styles[k] = sv
						}
					})
				}
			}
		}
	}

	// Adjust scroll offset for CaptureScreenshot Clip (document coordinates).
	sx, sy := scrollOffsets(ctx)
	crop := captureViewportClip(ctx, box[0]+sx, box[1]+sy, math.Max(16, box[2]), math.Max(16, box[3]))

	ann := Annotation{
		ID:        newAnnID(),
		URL:       urlStr,
		Title:     title,
		Selector:  selector,
		Tag:       tag,
		Text:      QuarantineWebContent(text),
		Box:       box,
		Styles:    styles,
		CropPNG:   crop,
		CreatedAt: time.Now(),
	}
	if len(crop) > 0 {
		ann.CropB64 = base64.StdEncoding.EncodeToString(crop)
	}
	s.recordAnnotation(ann)
	s.evalOverlay(ctx, overlayAddPinJS(ann.Selector, ann.Note, len(s.Annotations())))
}

func (s *Session) handleAreaScreenshot(vp *page.Viewport) {
	if vp == nil || vp.Width <= 0 || vp.Height <= 0 {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	ctx := s.tabCtx
	urlStr, title := s.currentURL, s.title
	s.mu.Unlock()

	sx, sy := scrollOffsets(ctx)
	crop := captureViewportClip(ctx, vp.X+sx, vp.Y+sy, vp.Width, vp.Height)
	ann := Annotation{
		ID:        newAnnID(),
		URL:       urlStr,
		Title:     title,
		Selector:  "area-selection",
		Tag:       "region",
		Box:       [4]float64{vp.X, vp.Y, vp.Width, vp.Height},
		CropPNG:   crop,
		CreatedAt: time.Now(),
	}
	if len(crop) > 0 {
		ann.CropB64 = base64.StdEncoding.EncodeToString(crop)
	}
	s.recordAnnotation(ann)
}

func (s *Session) handleOverlayBinding(payload string) {
	v, err := jsonv.Parse([]byte(payload))
	if err != nil {
		return
	}
	kind := jsonv.StrOr(jsonv.Get(v, "kind"))
	switch kind {
	case "mode":
		_ = s.SetMode(jsonv.StrOr(jsonv.Get(v, "mode")))
	case "clear":
		s.mu.Lock()
		s.annotations = nil
		ctx := s.tabCtx
		closed := s.closed
		s.mu.Unlock()
		if !closed && ctx != nil {
			s.evalOverlay(ctx, `window.__nalarupaClearPins && window.__nalarupaClearPins();`)
		}
		s.emitStatus()
	case "note":
		sel := jsonv.StrOr(jsonv.Get(v, "selector"))
		note := jsonv.StrOr(jsonv.Get(v, "note"))
		if sel != "" {
			_, _ = s.PinSelector(sel, note)
		}
	}
}

func scrollOffsets(ctx context.Context) (float64, float64) {
	lm, err := chromedp.Call(ctx, page.GetLayoutMetrics, cdp.Empty{})
	if err != nil || lm.CSSLayoutViewport == nil {
		return 0, 0
	}
	return float64(lm.CSSLayoutViewport.PageX), float64(lm.CSSLayoutViewport.PageY)
}

func captureViewportClip(ctx context.Context, x, y, w, h float64) []byte {
	if w <= 0 || h <= 0 {
		return nil
	}
	tTrue := true
	scale := 1.0
	if lm, err := chromedp.Call(ctx, page.GetLayoutMetrics, cdp.Empty{}); err == nil && lm.CSSVisualViewport != nil && lm.CSSVisualViewport.Scale > 0 {
		scale = lm.CSSVisualViewport.Scale
	}
	res, err := chromedp.Call(ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{
		Format:                page.CaptureScreenshotFormatPng,
		FromSurface:           &tTrue,
		CaptureBeyondViewport: &tTrue,
		Clip: &page.Viewport{
			X:      math.Max(0, x),
			Y:      math.Max(0, y),
			Width:  w,
			Height: h,
			Scale:  scale,
		},
	})
	if err != nil {
		return nil
	}
	return res.Data
}

func evalJS(ctx context.Context, expr string) (runtime.EvaluateResult, error) {
	return evalJSInContext(ctx, 0, expr)
}

func evalJSInContext(ctx context.Context, ctxID runtime.ExecutionContextID, expr string) (runtime.EvaluateResult, error) {
	tTrue := true
	return chromedp.Call(ctx, runtime.Evaluate, runtime.EvaluateParams{
		Expression:                  expr,
		ContextID:                   ctxID,
		ReturnByValue:               &tTrue,
		AllowUnsafeEvalBlockedByCSP: &tTrue,
	})
}

func ptrBool(b bool) *bool { return &b }

// overlayInjectJS mounts a Playwright-inspired <x-nalarupa-glass popover="manual"> element with closed ShadowRoot,
// adoptedStyleSheets (zero innerHTML for strict Trusted Types CSP compatibility), 500ms top-layer re-promotion,
// and 3-phase rAF rect synchronization.
func overlayInjectJS(initialMode string) string {
	return fmt.Sprintf(`(() => {
		if (window.__nalarupaOverlayMounted) {
			window.__nalarupaSetMode && window.__nalarupaSetMode(%s);
			return;
		}
		window.__nalarupaOverlayMounted = true;
		const sheet = new CSSStyleSheet();
		sheet.replaceSync(%s);
		class NalarupaGlass extends HTMLElement {}
		if (!customElements.get("x-nalarupa-glass")) {
			customElements.define("x-nalarupa-glass", NalarupaGlass);
		}
		const host = document.createElement("x-nalarupa-glass");
		host.setAttribute("popover", "manual");
		host.style.cssText = "all:initial;position:fixed;inset:0;width:100vw;height:100vh;margin:0;padding:0;border:0;background:transparent;pointer-events:none;overflow:visible;z-index:2147483647;";
		const shadow = host.attachShadow({mode: "closed"});
		shadow.adoptedStyleSheets = [sheet];

		const root = document.createElement("div");
		root.className = "nr-root";
		const bar = document.createElement("div");
		bar.className = "nr-bar";

		function makeBtn(label, kind, payload) {
			const b = document.createElement("button");
			b.type = "button";
			b.className = "nr-btn";
			b.textContent = label;
			b.addEventListener("click", (ev) => {
				ev.stopPropagation();
				if (window.__nalarupaEmitAnnotation) {
					window.__nalarupaEmitAnnotation(JSON.stringify(Object.assign({kind}, payload)));
				}
			});
			return b;
		}
		const pickBtn = makeBtn("Pick Element", "mode", {mode: "inspect"});
		const areaBtn = makeBtn("Capture Area", "mode", {mode: "area"});
		const stopBtn = makeBtn("Stop Picking", "mode", {mode: "off"});
		const clrBtn = makeBtn("Clear Pins", "clear", {});
		bar.append(pickBtn, areaBtn, stopBtn, clrBtn);

		const pinsLayer = document.createElement("div");
		pinsLayer.className = "nr-pins";
		root.append(pinsLayer, bar);
		shadow.append(root);
		document.documentElement.appendChild(host);

		const pins = [];
		window.__nalarupaClearPins = () => {
			pins.length = 0;
			pinsLayer.replaceChildren();
		};
		clrBtn.addEventListener("click", () => {
			window.__nalarupaClearPins();
		});
		function promote() {
			try {
				if (host.matches(":popover-open")) host.hidePopover();
				host.showPopover();
			} catch (_) {}
		}
		promote();
		setInterval(promote, 500);

		function syncPins() {
			const rects = [];
			for (const p of pins) {
				const el = p.selector ? document.querySelector(p.selector) : null;
				rects.push(el ? el.getBoundingClientRect() : null);
			}
			for (let i = 0; i < pins.length; i++) {
				const r = rects[i], p = pins[i];
				if (!r || (r.width === 0 && r.height === 0)) {
					p.badge.style.display = "none";
					continue;
				}
				const k = r.left.toFixed(1) + "," + r.top.toFixed(1) + "," + r.width.toFixed(1) + "," + r.height.toFixed(1);
				if (k !== p.last) {
					p.last = k;
					p.badge.style.display = "flex";
					p.badge.style.transform = "translate(" + r.left + "px," + r.top + "px)";
					p.badge.style.width = r.width + "px";
					p.badge.style.height = r.height + "px";
				}
			}
		}
		let scheduled = false;
		function tick() {
			if (scheduled) return;
			scheduled = true;
			requestAnimationFrame(() => { scheduled = false; syncPins(); });
		}
		window.addEventListener("scroll", tick, true);
		window.addEventListener("resize", tick);

		window.__nalarupaAddPin = (selector, note, index) => {
			const badge = document.createElement("div");
			badge.className = "nr-pin-box";
			const tag = document.createElement("span");
			tag.className = "nr-pin-tag";
			tag.textContent = "#" + index + (note ? " " + note : "");
			badge.appendChild(tag);
			pinsLayer.appendChild(badge);
			pins.push({selector, badge, last: ""});
			syncPins();
		};
		window.__nalarupaSetMode = (m) => {
			pickBtn.dataset.active = m === "inspect" ? "1" : "0";
			areaBtn.dataset.active = m === "area" ? "1" : "0";
		};
		window.__nalarupaSetMode(%s);
	})()`,
		jsonv.Marshal(initialMode),
		jsonv.Marshal(`.nr-root{position:fixed;inset:0;pointer-events:none;font-family:system-ui,-apple-system,sans-serif}
.nr-bar{position:fixed;bottom:16px;right:16px;display:flex;gap:6px;padding:6px;border-radius:10px;background:rgba(17,24,39,0.94);border:1px solid rgba(255,255,255,0.16);box-shadow:0 8px 24px rgba(0,0,0,0.35);pointer-events:auto}
.nr-btn{appearance:none;border:1px solid rgba(255,255,255,0.14);background:#1f2937;color:#f9fafb;font-size:12px;font-weight:500;padding:5px 10px;border-radius:6px;cursor:pointer}
.nr-btn:hover{background:#374151}
.nr-btn[data-active="1"]{background:#4f46e5;border-color:#818cf8}
.nr-pin-box{position:fixed;left:0;top:0;border:2px solid #607dff;background:rgba(96,125,255,0.08);border-radius:4px;pointer-events:none;display:flex;align-items:flex-start}
.nr-pin-tag{background:#607dff;color:#fff;font-size:11px;font-weight:600;padding:2px 6px;border-radius:0 0 4px 0}`),
		jsonv.Marshal(initialMode),
	)
}

func overlaySetModeJS(mode string) string {
	return fmt.Sprintf(`window.__nalarupaSetMode && window.__nalarupaSetMode(%s);`, jsonv.Marshal(mode))
}

func overlayAddPinJS(selector, note string, index int) string {
	return fmt.Sprintf(`window.__nalarupaAddPin && window.__nalarupaAddPin(%s, %s, %d);`, jsonv.Marshal(selector), jsonv.Marshal(note), index)
}
