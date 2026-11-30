package browser

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const maxCachedReferences = 12

// Manager coordinates reference captures (LRU bounded) and the active interactive browser session.
type Manager struct {
	mu           sync.Mutex
	dataDir      string
	refs         map[string]*ReferenceBundle
	refOrder     []string
	session      *Session
	allowLoop    bool
	onAnnotation func(Annotation)
	onStatus     func(SessionStatus)
	// Test seam: overrides headless Chromium launch in unit tests when set.
	FetchFn func(context.Context, FetchOptions) (*ReferenceBundle, error)
}

// NewManager creates a Manager rooted at dataDir.
func NewManager(dataDir string, onAnnotation func(Annotation), onStatus func(SessionStatus)) *Manager {
	return &Manager{
		dataDir:      dataDir,
		refs:         map[string]*ReferenceBundle{},
		onAnnotation: onAnnotation,
		onStatus:     onStatus,
	}
}

// SetAllowLoopback configures loopback access for local integration tests.
func (m *Manager) SetAllowLoopback(v bool) {
	m.mu.Lock()
	m.allowLoop = v
	m.mu.Unlock()
}

// Fetch runs an air-gapped webpage capture off any engine lock and stores the ReferenceBundle under its opaque handle.
func (m *Manager) Fetch(ctx context.Context, opts FetchOptions) (*ReferenceBundle, error) {
	m.mu.Lock()
	allowLoop := opts.AllowLoopback || m.allowLoop
	fetchFn := m.FetchFn
	m.mu.Unlock()
	opts.AllowLoopback = allowLoop

	if fetchFn == nil {
		fetchFn = FetchWebpage
	}
	b, err := fetchFn(ctx, opts)
	if err != nil {
		return nil, err
	}
	if b.ID == "" {
		b.ID = newRefID()
	}
	if b.Overview == "" {
		b.Overview = BuildOverview(b)
	}
	m.Put(b)
	return b, nil
}

// Put stores b in the bounded LRU reference store.
func (m *Manager) Put(b *ReferenceBundle) {
	if b == nil || b.ID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.refs[b.ID]; !exists {
		m.refOrder = append(m.refOrder, b.ID)
	}
	m.refs[b.ID] = b
	for len(m.refOrder) > maxCachedReferences {
		evict := m.refOrder[0]
		m.refOrder = m.refOrder[1:]
		delete(m.refs, evict)
	}
}

// Get retrieves a stored ReferenceBundle by opaque reference_id.
func (m *Manager) Get(refID string) (*ReferenceBundle, error) {
	id := strings.TrimSpace(refID)
	if id == "" {
		return nil, errors.New("reference_id is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.refs[id]
	if !ok {
		return nil, fmt.Errorf("unknown reference_id %q (fetch_webpage first)", id)
	}
	return b, nil
}

// Open launches or navigates the interactive Chrome/Edge window and optionally activates annotation mode.
func (m *Manager) Open(ctx context.Context, targetURL string, annotate bool) (SessionStatus, error) {
	m.mu.Lock()
	sess := m.session
	dataDir := m.dataDir
	allowLoop := m.allowLoop
	onAnn := m.onAnnotation
	onSt := m.onStatus
	m.mu.Unlock()

	if sess != nil && sess.Status().Open {
		if err := sess.Navigate(targetURL); err != nil {
			return sess.Status(), err
		}
		if annotate {
			_ = sess.SetMode("inspect")
		}
		return sess.Status(), nil
	}

	newSess, err := OpenSession(context.Background(), dataDir, targetURL, allowLoop, onAnn, onSt)
	if err != nil {
		return SessionStatus{Open: false, Error: err.Error()}, err
	}
	m.mu.Lock()
	m.session = newSess
	m.mu.Unlock()
	if annotate {
		_ = newSess.SetMode("inspect")
	}
	return newSess.Status(), nil
}

// Annotate toggles annotation mode or pins a CSS selector note in the open interactive session.
func (m *Manager) Annotate(mode, selector, note string) (SessionStatus, *Annotation, error) {
	m.mu.Lock()
	sess := m.session
	m.mu.Unlock()
	if sess == nil || !sess.Status().Open {
		return SessionStatus{Open: false}, nil, errors.New("no interactive browser session is open (call browser_open first)")
	}
	if strings.TrimSpace(selector) != "" {
		ann, err := sess.PinSelector(selector, note)
		return sess.Status(), ann, err
	}
	err := sess.SetMode(mode)
	return sess.Status(), nil, err
}

// CaptureSelection reads an annotation or captures a selector crop from the live interactive browser session.
func (m *Manager) CaptureSelection(annotationID, selector string, includeStyles bool) (*Annotation, error) {
	m.mu.Lock()
	sess := m.session
	m.mu.Unlock()
	if sess == nil || !sess.Status().Open {
		return nil, errors.New("no interactive browser session is open")
	}
	return sess.CaptureSelection(annotationID, selector, includeStyles)
}

// Status reports interactive browser state and cached reference count.
func (m *Manager) Status() SessionStatus {
	m.mu.Lock()
	sess := m.session
	m.mu.Unlock()
	if sess == nil {
		return SessionStatus{Open: false}
	}
	return sess.Status()
}

// Close shuts down any active interactive browser window cleanly.
func (m *Manager) Close() error {
	m.mu.Lock()
	sess := m.session
	m.session = nil
	m.mu.Unlock()
	if sess != nil {
		return sess.Close()
	}
	return nil
}
