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
	refOrder     []string // LRU access order (head = oldest accessed, tail = most recently accessed)
	fetchOrder   []string // Fetch recency order (head = oldest fetched, tail = most recently fetched)
	session      *Session
	closeGen     uint64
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

// Put stores b in the bounded LRU reference store and updates fetch recency.
func (m *Manager) Put(b *ReferenceBundle) {
	if b == nil || b.ID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.refs[b.ID]; !exists {
		m.refOrder = append(m.refOrder, b.ID)
	} else {
		for i, oid := range m.refOrder {
			if oid == b.ID {
				m.refOrder = append(append(m.refOrder[:i], m.refOrder[i+1:]...), b.ID)
				break
			}
		}
	}
	for i, fid := range m.fetchOrder {
		if fid == b.ID {
			m.fetchOrder = append(m.fetchOrder[:i], m.fetchOrder[i+1:]...)
			break
		}
	}
	m.fetchOrder = append(m.fetchOrder, b.ID)
	m.refs[b.ID] = b
	for len(m.refOrder) > maxCachedReferences {
		evict := m.refOrder[0]
		m.refOrder = m.refOrder[1:]
		delete(m.refs, evict)
		for i, fid := range m.fetchOrder {
			if fid == evict {
				m.fetchOrder = append(m.fetchOrder[:i], m.fetchOrder[i+1:]...)
				break
			}
		}
	}
}

// Get retrieves a stored ReferenceBundle by opaque reference_id and refreshes LRU eviction recency without changing Latest().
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
	for i, oid := range m.refOrder {
		if oid == id {
			m.refOrder = append(append(m.refOrder[:i], m.refOrder[i+1:]...), id)
			break
		}
	}
	return b, nil
}

// Latest returns the most recently fetched ReferenceBundle, or an error if none exist.
func (m *Manager) Latest() (*ReferenceBundle, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.fetchOrder) - 1; i >= 0; i-- {
		if b, ok := m.refs[m.fetchOrder[i]]; ok && b != nil {
			return b, nil
		}
	}
	return nil, errors.New("no webpage reference fetched yet (call fetch_webpage or click + Browser -> Fetch Ref first)")
}

// List returns cached ReferenceBundles ordered most-recently-fetched first.
func (m *Manager) List() []*ReferenceBundle {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*ReferenceBundle, 0, len(m.fetchOrder))
	for i := len(m.fetchOrder) - 1; i >= 0; i-- {
		if b, ok := m.refs[m.fetchOrder[i]]; ok && b != nil {
			out = append(out, b)
		}
	}
	return out
}

// Open launches or navigates the interactive Chrome/Edge window and optionally activates annotation mode.
func (m *Manager) Open(ctx context.Context, targetURL string, annotate bool) (SessionStatus, error) {
	m.mu.Lock()
	sess := m.session
	dataDir := m.dataDir
	allowLoop := m.allowLoop
	onAnn := m.onAnnotation
	onSt := m.onStatus
	startGen := m.closeGen
	m.mu.Unlock()

	if sess != nil && sess.Status().Open {
		if err := sess.Navigate(targetURL); err != nil {
			return sess.Status(), err
		}
		if annotate {
			_ = sess.SetMode("inspect")
		} else {
			_ = sess.SetMode("off")
		}
		return sess.Status(), nil
	}

	var holder struct {
		mu   sync.Mutex
		sess *Session
	}
	wrappedStatus := func(st SessionStatus) {
		holder.mu.Lock()
		me := holder.sess
		holder.mu.Unlock()
		if me == nil {
			return
		}
		m.mu.Lock()
		cur := m.session
		m.mu.Unlock()
		if cur != nil && cur != me {
			return
		}
		if !st.Open {
			m.mu.Lock()
			if m.session == me {
				m.session = nil
			}
			m.mu.Unlock()
		}
		if onSt != nil {
			onSt(st)
		}
	}

	newSess, err := OpenSession(context.Background(), dataDir, targetURL, allowLoop, onAnn, wrappedStatus)
	if err != nil {
		return SessionStatus{Open: false, Error: err.Error()}, err
	}
	holder.mu.Lock()
	holder.sess = newSess
	holder.mu.Unlock()

	m.mu.Lock()
	if m.closeGen != startGen {
		m.mu.Unlock()
		_ = newSess.Close()
		return SessionStatus{Open: false}, errors.New("browser manager was closed while opening session")
	}
	prev := m.session
	m.session = newSess
	m.mu.Unlock()
	if prev != nil && prev != newSess {
		_ = prev.Close()
	}

	if annotate {
		_ = newSess.SetMode("inspect")
	}
	wrappedStatus(newSess.Status())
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
	m.closeGen++
	sess := m.session
	m.session = nil
	m.mu.Unlock()
	if sess != nil {
		return sess.Close()
	}
	return nil
}
