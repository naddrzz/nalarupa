package engine

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"time"

	"github.com/naddrzz/nalarupa/core-go/doc"
	"github.com/naddrzz/nalarupa/core-go/export"
	"github.com/naddrzz/nalarupa/core-go/history"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
	"github.com/naddrzz/nalarupa/core-go/layout"
	"github.com/naddrzz/nalarupa/core-go/render"
	"github.com/naddrzz/nalarupa/core-go/resolve"
	"github.com/naddrzz/nalarupa/core-go/script"
	"github.com/naddrzz/nalarupa/core-go/typesafe"
	"github.com/naddrzz/nalarupa/core-go/usvg"
)

// MaxTypeSafeRevisions caps automatic visual revision rounds per screen per turn so an agent never loops indefinitely.
const MaxTypeSafeRevisions = 2

// BestScreenSnapshot tracks the best observed visual and deterministic accessibility snapshot of a screen
// within a turn so regressing auto-revisions can roll back monotonically via e.Commit.
type BestScreenSnapshot struct {
	Hash           uint64
	TypeSafeScore  int
	A11yViolations int
	A11yClasses    map[string]bool
	HasA11y        bool
	HasTypeSafe    bool
	Decision       *typesafe.Decision
	ScreenNode     *jsonv.Object
	VarDefs        map[string]jsonv.Value
	CompDefs       map[string]jsonv.Value
}

// ScreenEvalOutcome reports the result of applying a completed screen evaluation under EditGate+Lock.
type ScreenEvalOutcome struct {
	Attempt      int
	MaxRevs      int
	CanRevise    bool
	SameDoc      bool
	HashMismatch bool
	RolledBack   bool
	RollbackNote string
	RestoredHash uint64
}

// ScreenEvalPlan captures everything needed under Engine.Lock to render and evaluate a single finished/edited
// screen completely off-lock (never rendering the whole multi-screen canvas or re-evaluating untouched screens).
type ScreenEvalPlan struct {
	ID           string
	Name         string
	Hash         uint64
	SourceDoc    *doc.Doc
	Tree         *usvg.Tree
	Scale        float64
	ViewX        float64
	ViewY        float64
	Downloads    []string
	Runs         *script.Runs
	CallDoc      *doc.Doc
	CallLibs     []resolve.Lib
	ScreenNode   *jsonv.Object
	VarDefs      map[string]jsonv.Value
	CompDefs     map[string]jsonv.Value
	AuditRoot    *jsonv.Object
	AuditLibs    []resolve.Lib
	AuditFlats   []render.Flat
	CachedRevise *typesafe.Decision
}

// CollectReusableComponents indexes all local `reusable: true` nodes in docRoot by ID so callers hashing
// multiple screens on the same document root only walk the document once.
func CollectReusableComponents(docRoot *jsonv.Object) map[string]jsonv.Value {
	reusableByID := map[string]jsonv.Value{}
	if docRoot == nil {
		return reusableByID
	}
	doc.Walk(jsonv.Items(jsonv.Get(docRoot, "children")), func(n jsonv.Value) {
		if jsonv.IsTrue(jsonv.Get(n, "reusable")) {
			if cid := jsonv.StrOr(jsonv.Get(n, "id")); cid != "" {
				reusableByID[cid] = n
			}
		}
	})
	return reusableByID
}

// ScreenVisualHash computes a deterministic 64-bit visual content hash for a single top-level screen frame,
// ignoring its root canvas placement (`x`, `y`) while folding in any local reusable components and resolved
// `$variables` referenced inside its subtree so edits via tokens or components are accurately detected.
func ScreenVisualHash(docRoot *jsonv.Object, screen jsonv.Value) uint64 {
	return ScreenVisualHashWithComponents(docRoot, screen, CollectReusableComponents(docRoot))
}

// ScreenVisualHashWithComponents computes ScreenVisualHash reusing a prebuilt reusable-component index.
func ScreenVisualHashWithComponents(docRoot *jsonv.Object, screen jsonv.Value, reusableByID map[string]jsonv.Value) uint64 {
	sObj := jsonv.Obj(screen)
	if sObj == nil {
		return 0
	}
	var varsObj, themesObj *jsonv.Object
	if docRoot != nil {
		varsObj = jsonv.Obj(jsonv.Get(docRoot, "variables"))
		themesObj = jsonv.Obj(jsonv.Get(docRoot, "themes"))
	}

	h := fnv.New64a()
	writeStr := func(s string) {
		_, _ = h.Write([]byte(s))
		_, _ = h.Write([]byte{0})
	}
	resolvedCache := map[string][]byte{}
	resolveTokenBytes := func(varName string) ([]byte, bool) {
		if varsObj == nil || varName == "" {
			return nil, false
		}
		if cached, ok := resolvedCache[varName]; ok {
			return cached, cached != nil
		}
		def, exists := varsObj.Get(varName)
		if !exists {
			resolvedCache[varName] = nil
			return nil, false
		}
		res := jsonv.Marshal(resolveVarDefInTable(varsObj, themesObj, def))
		resolvedCache[varName] = res
		return res, true
	}

	var writeVal func(v jsonv.Value, depth int)
	writeVal = func(v jsonv.Value, depth int) {
		if depth > 64 {
			return
		}
		switch x := v.(type) {
		case string:
			if strings.HasPrefix(x, "$") && len(x) > 1 {
				if tokBytes, ok := resolveTokenBytes(x[1:]); ok {
					writeStr("$resolved")
					_, _ = h.Write(tokBytes)
					_, _ = h.Write([]byte{0})
					return
				}
			}
			writeStr(x)
		case *jsonv.Array:
			writeStr("[")
			for _, it := range x.Items {
				writeVal(it, depth+1)
			}
			writeStr("]")
		case *jsonv.Object:
			writeStr("{")
			ks := slices.Clone(x.Keys())
			slices.Sort(ks)
			for _, k := range ks {
				writeStr(k)
				val, _ := x.Get(k)
				if isNonVarNodeKey(k) {
					_, _ = h.Write(jsonv.Marshal(val))
					_, _ = h.Write([]byte{0})
				} else {
					writeVal(val, depth+1)
				}
			}
			writeStr("}")
		default:
			_, _ = h.Write(jsonv.Marshal(v))
			_, _ = h.Write([]byte{0})
		}
	}

	// Hash root properties in deterministic key order, excluding canvas placement `x`/`y` and `placeholder`.
	keys := slices.Clone(sObj.Keys())
	slices.Sort(keys)
	for _, k := range keys {
		if k == "x" || k == "y" || k == "placeholder" {
			continue
		}
		v, _ := sObj.Get(k)
		writeStr(k)
		if isNonVarNodeKey(k) {
			_, _ = h.Write(jsonv.Marshal(v))
			_, _ = h.Write([]byte{0})
		} else {
			writeVal(v, 0)
		}
	}

	if docRoot == nil {
		return h.Sum64()
	}

	visitedRefs := map[string]bool{}
	var refQueue []string
	enqueueRefs := func(node jsonv.Value) {
		doc.Walk([]jsonv.Value{node}, func(n jsonv.Value) {
			if jsonv.StrIs(jsonv.Get(n, "type"), "ref") {
				ref := jsonv.StrOr(jsonv.Get(n, "ref"))
				if ref != "" && !strings.Contains(ref, ":") && !visitedRefs[ref] {
					visitedRefs[ref] = true
					refQueue = append(refQueue, ref)
				}
			}
		})
	}
	enqueueRefs(screen)
	for len(refQueue) > 0 {
		cid := refQueue[0]
		refQueue = refQueue[1:]
		if comp := reusableByID[cid]; comp != nil {
			enqueueRefs(comp)
		}
	}

	var refIDs []string
	for cid := range visitedRefs {
		if reusableByID[cid] != nil {
			refIDs = append(refIDs, cid)
		}
	}
	slices.Sort(refIDs)
	for _, cid := range refIDs {
		writeStr("comp:" + cid)
		writeVal(reusableByID[cid], 0)
	}

	if themesObj != nil && len(resolvedCache) > 0 {
		writeStr("themes")
		_, _ = h.Write(jsonv.Marshal(themesObj))
	}

	return h.Sum64()
}

func splitNameWords(s string) []string {
	return strings.FieldsFunc(strings.ToLower(strings.TrimSpace(s)), func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	})
}

func containsWordSeq(words []string, phrase ...string) bool {
	if len(phrase) == 0 || len(words) < len(phrase) {
		return false
	}
	for i := 0; i+len(phrase) <= len(words); i++ {
		match := true
		for j, p := range phrase {
			if words[i+j] != p {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func isFullScreenDimensions(w, h float64) bool {
	// Mobile portrait screens (e.g. 320×568 iPhone SE up to 430×932+ / scrollable mobile pages)
	if w >= 320 && w <= 600 && h >= 568 {
		return true
	}
	// Tablet, desktop, web pages, 16:9 slide decks (1280×720, 1920×1080), and full social artboards (1080×1080+).
	// Rejects standalone components such as buttons, inputs, navbars (1440×80), banners (1440×360), cards (360×440), and modals (480×340).
	if w >= 720 && h >= 540 {
		return true
	}
	return false
}

func isComponentOnlyFrameName(name string) bool {
	l := strings.ToLower(strings.TrimSpace(name))
	if l == "" {
		return false
	}
	words := splitNameWords(l)
	if len(words) == 0 {
		return false
	}

	// If the name explicitly says Screen / Page / Slide / Dashboard (without being a component preview/kit),
	// keep names like "Login Screen", "Card Checkout Page", or "Sidebar Settings Screen" eligible.
	hasStrongScreenWord := false
	for _, sw := range []string{"screen", "page", "slide", "dashboard", "layar", "halaman", "beranda"} {
		if slices.Contains(words, sw) {
			hasStrongScreenWord = true
			break
		}
	}
	hasComponentBoardModifier := false
	for _, mod := range []string{"preview", "showcase", "specimen", "demo", "variants", "variant", "library", "sheet", "kit"} {
		if slices.Contains(words, mod) {
			hasComponentBoardModifier = true
			break
		}
	}
	if hasStrongScreenWord && !hasComponentBoardModifier {
		return false
	}

	for _, phrase := range [][]string{
		{"ui", "kit"},
		{"design", "system"},
		{"style", "guide"},
		{"nav", "bar"},
		{"navigation", "bar"},
		{"top", "bar"},
	} {
		if containsWordSeq(words, phrase...) {
			return true
		}
	}

	for _, kw := range []string{
		"component", "components", "uikit", "styleguide", "token", "tokens",
		"icon", "icons", "button", "buttons", "badge", "badges", "chip", "chips",
		"input", "inputs", "navbar", "topbar", "header", "footer", "sidebar",
		"card", "cards", "modal", "dialog", "popover", "dropdown", "tooltip",
		"toast", "widget", "widgets", "komponen", "tombol",
	} {
		if len(words) == 1 && words[0] == kw {
			return true
		}
		if words[0] == kw || words[len(words)-1] == kw {
			return true
		}
		if hasComponentBoardModifier && slices.Contains(words, kw) {
			return true
		}
	}
	return false
}

func hasExplicitScreenOrSlideName(name string) bool {
	l := strings.ToLower(strings.TrimSpace(name))
	if l == "" || isComponentOnlyFrameName(l) {
		return false
	}
	if strings.HasPrefix(l, "frame ") || l == "frame" || l == "mobile" || l == "desktop" || l == "canvas" || l == "artboard" {
		return false
	}
	words := splitNameWords(l)
	if len(words) == 0 {
		return false
	}
	// Never treat "* Preview" / "* Showcase" / "* Specimen" boards as explicit screen names.
	for _, mod := range []string{"preview", "showcase", "specimen"} {
		if slices.Contains(words, mod) {
			return false
		}
	}
	if containsWordSeq(words, "sign", "in") || containsWordSeq(words, "sign", "up") {
		return true
	}
	for _, kw := range []string{
		"screen", "page", "slide", "cover", "view", "dashboard", "home", "landing",
		"login", "signin", "signup", "onboarding", "checkout", "pricing", "settings",
		"profile", "analytics", "overview", "feed", "inbox", "cart", "detail",
		"layar", "halaman", "beranda",
	} {
		if slices.Contains(words, kw) {
			return true
		}
	}
	return false
}

func (e *Engine) agentOwnsTopScreen(agentID, topID string) bool {
	if topID == "" {
		return false
	}
	if len(e.Agent.ChildScopes) > 0 {
		if scope := e.Agent.ChildScopes[agentID]; len(scope) > 0 {
			return scope[topID]
		}
		// Main agent: skip screens delegated to active child scopes so only the child evaluates its own screen.
		for _, scope := range e.Agent.ChildScopes {
			if scope[topID] {
				return false
			}
		}
	}
	return true
}

func (e *Engine) isFinishedCandidateScreen(ch jsonv.Value, pens []string) (id, name string, w, h float64, ok bool) {
	if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
		return "", "", 0, 0, false
	}
	if jsonv.IsTrue(jsonv.Get(ch, "placeholder")) {
		return "", "", 0, 0, false
	}
	id = jsonv.StrOr(jsonv.Get(ch, "id"))
	if id == "" || slices.Contains(pens, id) {
		return "", "", 0, 0, false
	}
	kids := jsonv.Items(jsonv.Get(ch, "children"))
	if len(kids) == 0 {
		return "", "", 0, 0, false
	}
	// Skip component-library boards whose top-level children are all reusable components.
	hasNonReusableChild := false
	for _, k := range kids {
		if !jsonv.IsTrue(jsonv.Get(k, "reusable")) {
			hasNonReusableChild = true
			break
		}
	}
	if !hasNonReusableChild {
		return "", "", 0, 0, false
	}

	f := e.Renderer.Find(id)
	if f == nil || !isFullScreenDimensions(f.W, f.H) {
		return "", "", 0, 0, false
	}
	name = f.Name
	if strings.TrimSpace(name) == "" {
		name = id
	}
	if isComponentOnlyFrameName(name) {
		return "", "", 0, 0, false
	}

	// Guard against generic starter frames (e.g. "Frame 1" 1440×900) where the user only asked for 1 isolated small component.
	if !hasExplicitScreenOrSlideName(name) {
		descCount := 0
		doc.Walk(kids, func(n jsonv.Value) {
			if !jsonv.StrIs(jsonv.Get(n, "type"), "group") {
				descCount++
			}
		})
		if descCount <= 4 {
			minX, minY := 1e18, 1e18
			maxX, maxY := -1e18, -1e18
			foundChildBox := false
			for _, k := range kids {
				kidID := jsonv.StrOr(jsonv.Get(k, "id"))
				if kf := e.Renderer.Find(kidID); kf != nil && kf.W > 0 && kf.H > 0 {
					foundChildBox = true
					if kf.X < minX {
						minX = kf.X
					}
					if kf.Y < minY {
						minY = kf.Y
					}
					if kf.X+kf.W > maxX {
						maxX = kf.X + kf.W
					}
					if kf.Y+kf.H > maxY {
						maxY = kf.Y + kf.H
					}
				}
			}
			if foundChildBox {
				spanW := maxX - minX
				spanH := maxY - minY
				frameArea := f.W * f.H
				if frameArea > 0 && (spanW*spanH)/frameArea < 0.15 && spanH/f.H < 0.35 {
					return "", "", 0, 0, false
				}
			}
		}
	}

	return id, name, f.W, f.H, true
}

func cloneLibsList(libs []resolve.Lib) []resolve.Lib {
	if len(libs) == 0 {
		return nil
	}
	out := make([]resolve.Lib, len(libs))
	for i, l := range libs {
		out[i] = resolve.Lib{Alias: l.Alias, Root: jsonv.Clone(l.Root)}
	}
	return out
}

func collectVarRefsInValue(v jsonv.Value, out map[string]bool, depth int) {
	if depth > 64 {
		return
	}
	switch x := v.(type) {
	case string:
		if strings.HasPrefix(x, "$") && len(x) > 1 {
			out[x[1:]] = true
		}
	case *jsonv.Array:
		for _, it := range x.Items {
			collectVarRefsInValue(it, out, depth+1)
		}
	case *jsonv.Object:
		x.Each(func(k string, val jsonv.Value) {
			if isNonVarNodeKey(k) {
				return
			}
			collectVarRefsInValue(val, out, depth+1)
		})
	}
}

func collectScreenDependencies(docRoot *jsonv.Object, screen jsonv.Value, reusableByID map[string]jsonv.Value) (map[string]jsonv.Value, map[string]jsonv.Value) {
	compDefs := map[string]jsonv.Value{}
	var compQueue []string
	enqueueRefs := func(node jsonv.Value) {
		doc.Walk([]jsonv.Value{node}, func(n jsonv.Value) {
			if jsonv.StrIs(jsonv.Get(n, "type"), "ref") {
				ref := jsonv.StrOr(jsonv.Get(n, "ref"))
				if ref != "" && !strings.Contains(ref, ":") {
					if _, seen := compDefs[ref]; !seen && reusableByID[ref] != nil {
						compDefs[ref] = jsonv.Clone(reusableByID[ref])
						compQueue = append(compQueue, ref)
					}
				}
			}
		})
	}
	enqueueRefs(screen)
	for len(compQueue) > 0 {
		cid := compQueue[0]
		compQueue = compQueue[1:]
		enqueueRefs(compDefs[cid])
	}

	varNames := map[string]bool{}
	collectVarRefsInValue(screen, varNames, 0)
	for _, comp := range compDefs {
		collectVarRefsInValue(comp, varNames, 0)
	}

	varDefs := map[string]jsonv.Value{}
	if varsObj := jsonv.Obj(jsonv.Get(docRoot, "variables")); varsObj != nil {
		var varQueue []string
		for vn := range varNames {
			varQueue = append(varQueue, vn)
		}
		for len(varQueue) > 0 {
			vn := varQueue[0]
			varQueue = varQueue[1:]
			if _, seen := varDefs[vn]; seen {
				continue
			}
			if def, ok := varsObj.Get(vn); ok {
				varDefs[vn] = jsonv.Clone(def)
				nested := map[string]bool{}
				collectVarRefsInValue(def, nested, 0)
				for nvn := range nested {
					if _, seen := varDefs[nvn]; !seen {
						varQueue = append(varQueue, nvn)
					}
				}
			}
		}
	}
	return varDefs, compDefs
}

func (e *Engine) buildScreenEvalPlan(
	id, name string,
	hash uint64,
	w, h float64,
	auditRoot *jsonv.Object,
	auditLibs []resolve.Lib,
	reusableByID map[string]jsonv.Value,
) (ScreenEvalPlan, bool) {
	scale := typesafe.IdealRasterScale(w, h)
	e.Assets.Record()
	runs := &script.Runs{}
	tree, view, err := e.exportCtx(e.Doc, e.Libs, runs).NodeTreeWithViewAt(id, scale)
	waits := e.Assets.Recorded()
	if err != nil || tree == nil {
		return ScreenEvalPlan{}, false
	}
	ch := e.Doc.Find(id)
	var screenNode *jsonv.Object
	var varDefs, compDefs map[string]jsonv.Value
	if obj := jsonv.Obj(ch); obj != nil {
		screenNode = cloneRoot(obj)
		varDefs, compDefs = collectScreenDependencies(e.Doc.Root, ch, reusableByID)
	}
	var auditFlats []render.Flat
	if l, ok := e.Renderer.Layers[id]; ok && len(l.Flat) > 0 {
		auditFlats = slices.Clone(l.Flat)
	} else if ch != nil {
		res := resolve.New(e.Doc.Root, e.Libs)
		if rn := res.Resolve(ch); rn != nil {
			layout.Layout(rn, e.Fonts)
			flattenRNodeForAudit(rn, 0, false, &auditFlats)
		}
	}
	plan := ScreenEvalPlan{
		ID:         id,
		Name:       name,
		Hash:       hash,
		SourceDoc:  e.Doc,
		Tree:       tree,
		Scale:      scale,
		ViewX:      view.X,
		ViewY:      view.Y,
		Downloads:  waits,
		Runs:       runs,
		ScreenNode: screenNode,
		VarDefs:    varDefs,
		CompDefs:   compDefs,
		AuditRoot:  auditRoot,
		AuditLibs:  auditLibs,
		AuditFlats: auditFlats,
	}
	if len(waits) > 0 || !runs.IsEmpty() {
		plan.CallDoc, plan.CallLibs = e.snapshot()
	}
	return plan, true
}

// PlanTurnTypeSafeEvaluations plans per-screen visual evaluations ONLY at the end of an agent's turn
// (never mid-build during individual `execute` component/section steps) for any finished screens owned by
// agentID that were newly created or edited in this turn and haven't been evaluated at their latest visual state.
// Must be called under Engine.Lock.
func (e *Engine) PlanTurnTypeSafeEvaluations(agentID string) []ScreenEvalPlan {
	if !e.TypeSafeEnabled() || e.Doc == nil || e.Doc.Root == nil {
		return nil
	}
	pens := e.Agent.PenFrames()
	reusableByID := CollectReusableComponents(e.Doc.Root)

	// If the agent finished its turn while leaving `placeholder: true` on its own finished screen (and no AI Pen
	// is drawing into it), clear the placeholder flag first so the finished screen evaluates cleanly.
	for _, ch := range e.Doc.Children() {
		if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
			continue
		}
		if !jsonv.IsTrue(jsonv.Get(ch, "placeholder")) {
			continue
		}
		topID := jsonv.StrOr(jsonv.Get(ch, "id"))
		if topID == "" || slices.Contains(pens, topID) || !e.agentOwnsTopScreen(agentID, topID) {
			continue
		}
		preHash, hadPreHash := e.Agent.PreTurnScreenHashes[topID]
		hashChanged := hadPreHash && ScreenVisualHashWithComponents(e.Doc.Root, ch, reusableByID) != preHash
		inTurnScope := slices.Contains(e.Agent.TurnNewTopIDs, topID) || e.Agent.TurnEditedPreTop[topID] || hashChanged
		if !inTurnScope {
			continue
		}
		e.ApplyGenerated(topID, Object("placeholder", false), true)
	}
	e.Sync()

	activeMinScore := e.TypeSafeMinScore()
	var auditRoot *jsonv.Object
	var auditLibs []resolve.Lib
	var plans []ScreenEvalPlan
	for _, ch := range e.Doc.Children() {
		topID, name, w, h, ok := e.isFinishedCandidateScreen(ch, pens)
		if !ok || !e.agentOwnsTopScreen(agentID, topID) {
			continue
		}

		hash := ScreenVisualHashWithComponents(e.Doc.Root, ch, reusableByID)
		preHash, hadPreHash := e.Agent.PreTurnScreenHashes[topID]
		if hadPreHash && hash == preHash {
			continue
		}
		hashChangedFromPreTurn := hadPreHash && hash != preHash && !(e.Agent.IsVariationTurn && e.Agent.PreTurnTopIDs[topID])
		inTurnScope := slices.Contains(e.Agent.TurnNewTopIDs, topID) || e.Agent.TurnEditedPreTop[topID] || hashChangedFromPreTurn
		if !inTurnScope {
			continue
		}

		if e.Agent.EvaluatedScreenHashes[topID] == hash {
			prev := e.Agent.LastScreenDecisions[topID]
			if prev != nil && prev.PassScore == activeMinScore {
				// Already evaluated at this exact visual state AND active threshold: if it scored "revise" and the
				// agent tried to end a revision turn without modifying the screen yet, emit a cached revise nudge.
				maxRevs := e.TypeSafeEffectiveMaxRevisions()
				if prev.Verdict == "revise" && maxRevs > 0 && e.Agent.ScreenEvalRevisions[topID] < maxRevs {
					plans = append(plans, ScreenEvalPlan{
						ID:           topID,
						Name:         name,
						Hash:         hash,
						SourceDoc:    e.Doc,
						CachedRevise: prev,
					})
				}
				continue
			}
		}

		if auditRoot == nil {
			auditRoot = cloneRoot(e.Doc.Root)
			auditLibs = cloneLibsList(e.Libs)
		}
		if plan, built := e.buildScreenEvalPlan(topID, name, hash, w, h, auditRoot, auditLibs, reusableByID); built {
			plans = append(plans, plan)
		}
	}
	return plans
}

// RefreshScreenEvalPlan re-checks a pending sibling ScreenEvalPlan after an earlier rollback may have
// mutated shared variables or reusable components. Must be called under Engine.Lock.
func (e *Engine) RefreshScreenEvalPlan(plan ScreenEvalPlan) (ScreenEvalPlan, bool) {
	if plan.SourceDoc != nil && e.Doc != plan.SourceDoc || e.Doc == nil || e.Doc.Root == nil {
		return ScreenEvalPlan{}, true
	}
	ch := e.Doc.Find(plan.ID)
	if ch == nil {
		return ScreenEvalPlan{}, true
	}
	reusableByID := CollectReusableComponents(e.Doc.Root)
	curHash := ScreenVisualHashWithComponents(e.Doc.Root, ch, reusableByID)
	if curHash == plan.Hash {
		return plan, false
	}
	activeMinScore := e.TypeSafeMinScore()
	if e.Agent.EvaluatedScreenHashes[plan.ID] == curHash {
		prev := e.Agent.LastScreenDecisions[plan.ID]
		if prev != nil && prev.PassScore == activeMinScore {
			maxRevs := e.TypeSafeEffectiveMaxRevisions()
			if prev.Verdict == "revise" && maxRevs > 0 && e.Agent.ScreenEvalRevisions[plan.ID] < maxRevs {
				return ScreenEvalPlan{
					ID:           plan.ID,
					Name:         plan.Name,
					Hash:         curHash,
					SourceDoc:    e.Doc,
					CachedRevise: prev,
				}, false
			}
			return ScreenEvalPlan{}, true
		}
	}
	e.Sync()
	w, h := 0.0, 0.0
	if f := e.Renderer.Find(plan.ID); f != nil {
		w, h = f.W, f.H
	} else {
		w, _ = resolve.Num(jsonv.Get(ch, "width"))
		h, _ = resolve.Num(jsonv.Get(ch, "height"))
	}
	if w <= 0 || h <= 0 {
		return ScreenEvalPlan{}, true
	}
	fresh, ok := e.buildScreenEvalPlan(plan.ID, plan.Name, curHash, w, h, cloneRoot(e.Doc.Root), cloneLibsList(e.Libs), reusableByID)
	return fresh, !ok
}

// RasterizeScreenPlan settles any pending asset downloads or script nodes for p and encodes ONLY that single
// screen's visual PNG, updating p.ViewX and p.ViewY if a redraw occurred. Must be called WITHOUT holding Engine.Lock.
func (e *Engine) RasterizeScreenPlan(p *ScreenEvalPlan) ([]byte, error) {
	until := time.Now().Add(settleWait)
	redraw := len(p.Downloads) > 0 || (p.Runs != nil && !p.Runs.IsEmpty())
	if p.Runs != nil && !p.Runs.IsEmpty() {
		p.Runs.Run()
	}
	if len(p.Downloads) > 0 {
		e.WaitDownloads(p.Downloads, until)
	}
	tree := p.Tree
	if p.CallDoc != nil && redraw {
		e.Locked(func() {
			if fresh, view, err := e.exportCtx(p.CallDoc, p.CallLibs, &script.Runs{}).NodeTreeWithViewAt(p.ID, p.Scale); err == nil && fresh != nil {
				tree = fresh
				p.ViewX = view.X
				p.ViewY = view.Y
			}
		})
	}
	return export.EncodeTree(tree, "png", p.Scale, 0)
}

func replaceNodeInRootByID(root *jsonv.Object, targetID string, replacement jsonv.Value) bool {
	var walk func(obj *jsonv.Object) bool
	walk = func(obj *jsonv.Object) bool {
		if obj == nil {
			return false
		}
		kids := jsonv.Arr(jsonv.Get(obj, "children"))
		if kids == nil {
			return false
		}
		for i, k := range kids.Items {
			if jsonv.StrIs(jsonv.Get(k, "id"), targetID) {
				kids.Items[i] = replacement
				return true
			}
		}
		for _, k := range kids.Items {
			if walk(jsonv.Obj(k)) {
				return true
			}
		}
		return false
	}
	return walk(root)
}

func nodeReferencesAnyComp(node jsonv.Value, reusableByID map[string]jsonv.Value, targets map[string]bool) bool {
	if len(targets) == 0 || node == nil {
		return false
	}
	seen := map[string]bool{}
	var q []string
	doc.Walk([]jsonv.Value{node}, func(n jsonv.Value) {
		if jsonv.StrIs(jsonv.Get(n, "type"), "ref") {
			ref := jsonv.StrOr(jsonv.Get(n, "ref"))
			if ref != "" && !strings.Contains(ref, ":") && !seen[ref] {
				seen[ref] = true
				q = append(q, ref)
			}
		}
	})
	for len(q) > 0 {
		cid := q[0]
		q = q[1:]
		if targets[cid] {
			return true
		}
		if comp := reusableByID[cid]; comp != nil {
			doc.Walk([]jsonv.Value{comp}, func(n jsonv.Value) {
				if jsonv.StrIs(jsonv.Get(n, "type"), "ref") {
					ref := jsonv.StrOr(jsonv.Get(n, "ref"))
					if ref != "" && !strings.Contains(ref, ":") && !seen[ref] {
						seen[ref] = true
						q = append(q, ref)
					}
				}
			})
		}
	}
	return false
}

func (e *Engine) restoreScreenToRoot(
	plan ScreenEvalPlan,
	best *BestScreenSnapshot,
	reusableByID map[string]jsonv.Value,
	a11yRegressed bool,
	scoreDropped bool,
	a11yNodeIDs map[string]bool,
	a11yVars map[string]bool,
) (rolledBack bool, restoredHash uint64) {
	if best == nil || best.ScreenNode == nil || e.Doc == nil || e.Doc.Root == nil {
		return false, 0
	}
	curScreen := e.Doc.Find(plan.ID)
	if curScreen == nil {
		return false, 0
	}

	liveVars := jsonv.Obj(jsonv.Get(e.Doc.Root, "variables"))

	// Collect sibling screens' dependency snapshots for conflict checks.
	conflictVar := func(varName string) bool {
		bestVal := best.VarDefs[varName]
		var liveVal jsonv.Value
		if liveVars != nil {
			liveVal, _ = liveVars.Get(varName)
		}
		for _, ch := range e.Doc.Children() {
			if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
				continue
			}
			otherID := jsonv.StrOr(jsonv.Get(ch, "id"))
			if otherID == "" || otherID == plan.ID {
				continue
			}
			otherBest := e.Agent.BestScreenSnapshots[otherID]
			if otherBest == nil {
				continue
			}
			if obVal, ok := otherBest.VarDefs[varName]; ok && !jsonv.Equal(obVal, bestVal) && jsonv.Equal(obVal, liveVal) {
				return true
			}
		}
		return false
	}

	conflictComp := func(compID string) bool {
		bestComp := best.CompDefs[compID]
		liveComp := reusableByID[compID]
		for _, ch := range e.Doc.Children() {
			if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
				continue
			}
			otherID := jsonv.StrOr(jsonv.Get(ch, "id"))
			if otherID == "" || otherID == plan.ID {
				continue
			}
			otherBest := e.Agent.BestScreenSnapshots[otherID]
			if otherBest == nil {
				continue
			}
			if obComp, ok := otherBest.CompDefs[compID]; ok && !jsonv.Equal(obComp, bestComp) && jsonv.Equal(obComp, liveComp) {
				return true
			}
		}
		return false
	}

	restoreVars := map[string]jsonv.Value{}
	blockedVars := map[string]bool{}
	for vn, bestDef := range best.VarDefs {
		var liveDef jsonv.Value
		var ok bool
		if liveVars != nil {
			liveDef, ok = liveVars.Get(vn)
		}
		if !ok || !jsonv.Equal(liveDef, bestDef) {
			if conflictVar(vn) {
				blockedVars[vn] = true
			} else {
				restoreVars[vn] = bestDef
			}
		}
	}

	restoreComps := map[string]jsonv.Value{}
	blockedComps := map[string]bool{}
	for cid, bestComp := range best.CompDefs {
		liveComp := reusableByID[cid]
		if liveComp == nil || !jsonv.Equal(liveComp, bestComp) {
			if conflictComp(cid) {
				blockedComps[cid] = true
			} else {
				restoreComps[cid] = bestComp
			}
		}
	}

	screenChanged := !sameScreenWithoutPlacement(curScreen, best.ScreenNode)
	if !screenChanged && len(restoreVars) == 0 && len(restoreComps) == 0 {
		return false, 0
	}
	if len(blockedVars) > 0 || len(blockedComps) > 0 {
		if scoreDropped && !screenChanged {
			return false, 0
		}
		if a11yRegressed {
			for bv := range blockedVars {
				if a11yVars["$"+bv] || a11yVars[bv] {
					return false, 0
				}
			}
			if len(blockedComps) > 0 {
				for nid := range a11yNodeIDs {
					baseID, _, _ := strings.Cut(nid, "/")
					if target := e.Doc.Find(baseID); target != nil && nodeReferencesAnyComp(target, reusableByID, blockedComps) {
						return false, 0
					}
				}
				if !screenChanged {
					return false, 0
				}
			}
		}
	}

	before := cloneRoot(e.Doc.Root)
	if screenChanged {
		restored := copyScreenWithLivePlacement(best.ScreenNode, curScreen)
		replaceNodeInRootByID(e.Doc.Root, plan.ID, restored)
	}
	if len(restoreVars) > 0 {
		varsObj := jsonv.Obj(jsonv.Get(e.Doc.Root, "variables"))
		if varsObj == nil {
			varsObj = jsonv.NewObject()
			e.Doc.Root.Set("variables", varsObj)
		}
		for vn, def := range restoreVars {
			varsObj.Set(vn, jsonv.Clone(def))
		}
	}
	if len(restoreComps) > 0 {
		// Restore outer components before nested components so restoring a parent restores its children once.
		compIDs := make([]string, 0, len(restoreComps))
		compLens := make(map[string]int, len(restoreComps))
		for cid, comp := range restoreComps {
			compIDs = append(compIDs, cid)
			compLens[cid] = len(jsonv.Marshal(comp))
		}
		slices.SortFunc(compIDs, func(a, b string) int {
			if compLens[a] != compLens[b] {
				return compLens[b] - compLens[a]
			}
			return strings.Compare(a, b)
		})
		for _, cid := range compIDs {
			cloned := jsonv.Clone(restoreComps[cid])
			if !replaceNodeInRootByID(e.Doc.Root, cid, cloned) {
				if e.Doc.Find(cid) == nil {
					if kids := jsonv.Arr(jsonv.Get(e.Doc.Root, "children")); kids != nil {
						kids.Items = slices.Insert(kids.Items, 0, cloned)
					}
				}
			}
		}
	}

	if history.Same(before, e.Doc.Root) {
		return false, 0
	}
	e.Commit(before)

	restoredScreen := e.Doc.Find(plan.ID)
	newReusables := CollectReusableComponents(e.Doc.Root)
	actualHash := ScreenVisualHashWithComponents(e.Doc.Root, restoredScreen, newReusables)
	return true, actualHash
}

// ApplyTypeSafeEvaluationResult records a completed TypeSafe + deterministic a11y evaluation under EditGate+Lock,
// performing monotonic rollback via e.Commit(before) when an auto-revision increases deterministic a11y
// violations, introduces a new violation class, or drops TypeSafe visual score below the turn's prior best.
func copyScreenWithLivePlacement(src, live jsonv.Value) jsonv.Value {
	cloned := jsonv.Clone(src)
	if obj := jsonv.Obj(cloned); obj != nil {
		if lObj := jsonv.Obj(live); lObj != nil {
			if x, ok := lObj.Get("x"); ok {
				obj.Set("x", jsonv.Clone(x))
			}
			if y, ok := lObj.Get("y"); ok {
				obj.Set("y", jsonv.Clone(y))
			}
		}
	}
	return cloned
}

func sameScreenWithoutPlacement(cur, best jsonv.Value) bool {
	return jsonv.Equal(cur, copyScreenWithLivePlacement(best, cur))
}

func (e *Engine) ApplyTypeSafeEvaluationResult(
	plan ScreenEvalPlan,
	dec *typesafe.Decision,
	a11yViolations int,
	a11yClasses map[string]bool,
	hasA11y bool,
	a11yNodeIDs map[string]bool,
	a11yVars map[string]bool,
	consumeRevision bool,
) ScreenEvalOutcome {
	if plan.SourceDoc != nil && e.Doc != plan.SourceDoc || e.Doc == nil || e.Doc.Root == nil {
		return ScreenEvalOutcome{SameDoc: false}
	}
	curScreen := e.Doc.Find(plan.ID)
	if curScreen == nil {
		return ScreenEvalOutcome{SameDoc: false}
	}
	reusableByID := CollectReusableComponents(e.Doc.Root)
	curHash := ScreenVisualHashWithComponents(e.Doc.Root, curScreen, reusableByID)
	if curHash != plan.Hash {
		return ScreenEvalOutcome{SameDoc: true, HashMismatch: true}
	}

	if e.Agent.EvaluatedScreenHashes == nil {
		e.Agent.EvaluatedScreenHashes = map[string]uint64{}
	}
	if e.Agent.LastScreenDecisions == nil {
		e.Agent.LastScreenDecisions = map[string]*typesafe.Decision{}
	}
	if e.Agent.ScreenEvalRevisions == nil {
		e.Agent.ScreenEvalRevisions = map[string]int{}
	}
	if e.Agent.BestScreenSnapshots == nil {
		e.Agent.BestScreenSnapshots = map[string]*BestScreenSnapshot{}
	}

	maxRevs := e.TypeSafeEffectiveMaxRevisions()
	best := e.Agent.BestScreenSnapshots[plan.ID]
	regressed := false
	if best != nil && best.Hash != plan.Hash {
		a11yCountWorse := hasA11y && best.HasA11y && a11yViolations > best.A11yViolations
		a11yNewClass := false
		if hasA11y && best.HasA11y {
			for cls := range a11yClasses {
				if !best.A11yClasses[cls] {
					a11yNewClass = true
					break
				}
			}
		}
		scoreDropped := dec != nil && best.HasTypeSafe && dec.Score < best.TypeSafeScore
		regressed = a11yCountWorse || a11yNewClass || scoreDropped
		if regressed {
			rolled, restoredHash := e.restoreScreenToRoot(plan, best, reusableByID, a11yCountWorse || a11yNewClass, scoreDropped, a11yNodeIDs, a11yVars)
			if rolled {
				if restoredHash == best.Hash {
					e.Agent.EvaluatedScreenHashes[plan.ID] = restoredHash
					if best.Decision != nil {
						e.Agent.LastScreenDecisions[plan.ID] = best.Decision
					}
				} else {
					delete(e.Agent.EvaluatedScreenHashes, plan.ID)
					delete(e.Agent.LastScreenDecisions, plan.ID)
				}
				// Recompute sibling decision validity if shared dependencies changed.
				newReusables := CollectReusableComponents(e.Doc.Root)
				for _, ch := range e.Doc.Children() {
					if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
						continue
					}
					otherID := jsonv.StrOr(jsonv.Get(ch, "id"))
					if otherID == "" || otherID == plan.ID {
						continue
					}
					if prevH, ok := e.Agent.EvaluatedScreenHashes[otherID]; ok {
						if ScreenVisualHashWithComponents(e.Doc.Root, ch, newReusables) != prevH {
							delete(e.Agent.EvaluatedScreenHashes, otherID)
							delete(e.Agent.LastScreenDecisions, otherID)
						}
					}
				}
				cur := e.Agent.ScreenEvalRevisions[plan.ID]
				if restoredHash != best.Hash {
					canRev := dec != nil && dec.Verdict != "pass" && maxRevs > 0 && cur < maxRevs
					if canRev && consumeRevision {
						cur++
						e.Agent.ScreenEvalRevisions[plan.ID] = cur
					}
					note := fmt.Sprintf("Partially restored %q (%s) because a shared variable or component is in use by another screen.", plan.Name, plan.ID)
					return ScreenEvalOutcome{
						Attempt:      cur,
						MaxRevs:      maxRevs,
						CanRevise:    canRev,
						SameDoc:      true,
						RolledBack:   true,
						RollbackNote: note,
						RestoredHash: restoredHash,
					}
				}
				note := fmt.Sprintf("Rolled back %q (%s) to turn best (score %d/100) after revision regression.", plan.Name, plan.ID, best.TypeSafeScore)
				return ScreenEvalOutcome{
					Attempt:      cur,
					MaxRevs:      maxRevs,
					CanRevise:    false,
					SameDoc:      true,
					RolledBack:   true,
					RollbackNote: note,
					RestoredHash: restoredHash,
				}
			}
		}
	}

	// Update best snapshot only when not regressed (blocked rollback preserves the prior turn best).
	snapScreen := plan.ScreenNode
	if snapScreen == nil {
		snapScreen = cloneRoot(jsonv.Obj(curScreen))
	}
	varDefs, compDefs := plan.VarDefs, plan.CompDefs
	if varDefs == nil && compDefs == nil {
		varDefs, compDefs = collectScreenDependencies(e.Doc.Root, curScreen, reusableByID)
	}
	clsCopy := make(map[string]bool, len(a11yClasses))
	for k, v := range a11yClasses {
		if v {
			clsCopy[k] = true
		}
	}
	nextBest := &BestScreenSnapshot{
		Hash:           plan.Hash,
		A11yViolations: a11yViolations,
		A11yClasses:    clsCopy,
		HasA11y:        hasA11y,
		Decision:       dec,
		ScreenNode:     snapScreen,
		VarDefs:        varDefs,
		CompDefs:       compDefs,
	}
	if dec != nil {
		nextBest.TypeSafeScore = dec.Score
		nextBest.HasTypeSafe = true
	}
	if !regressed && (best == nil || best.Hash != plan.Hash || (!best.HasTypeSafe && nextBest.HasTypeSafe) || (dec != nil && dec.Score >= best.TypeSafeScore)) {
		e.Agent.BestScreenSnapshots[plan.ID] = nextBest
	}

	e.Agent.EvaluatedScreenHashes[plan.ID] = plan.Hash
	e.Agent.LastScreenDecisions[plan.ID] = dec
	cur := e.Agent.ScreenEvalRevisions[plan.ID]
	if dec == nil || dec.Verdict == "pass" || maxRevs <= 0 || cur >= maxRevs {
		return ScreenEvalOutcome{Attempt: cur, MaxRevs: maxRevs, CanRevise: false, SameDoc: true}
	}
	if consumeRevision {
		cur++
		e.Agent.ScreenEvalRevisions[plan.ID] = cur
	}
	return ScreenEvalOutcome{Attempt: cur, MaxRevs: maxRevs, CanRevise: true, SameDoc: true}
}

// RecordScreenEvaluation stores a completed TypeSafe decision for screenID at hash if sourceDoc still matches e.Doc,
// returning the current auto-revision attempt, configured max attempts, whether auto-revision should run, and whether
// sourceDoc is still the active document. Must be called under Engine.Lock.
func (e *Engine) RecordScreenEvaluation(sourceDoc *doc.Doc, screenID string, hash uint64, dec *typesafe.Decision, consumeRevision bool) (attempt int, maxRevs int, canRevise bool, sameDoc bool) {
	if sourceDoc != nil && e.Doc != sourceDoc {
		return 0, 0, false, false
	}
	if e.Agent.EvaluatedScreenHashes == nil {
		e.Agent.EvaluatedScreenHashes = map[string]uint64{}
	}
	if e.Agent.LastScreenDecisions == nil {
		e.Agent.LastScreenDecisions = map[string]*typesafe.Decision{}
	}
	if e.Agent.ScreenEvalRevisions == nil {
		e.Agent.ScreenEvalRevisions = map[string]int{}
	}
	e.Agent.EvaluatedScreenHashes[screenID] = hash
	e.Agent.LastScreenDecisions[screenID] = dec
	maxRevs = e.TypeSafeEffectiveMaxRevisions()
	cur := e.Agent.ScreenEvalRevisions[screenID]
	if dec == nil || dec.Verdict == "pass" || maxRevs <= 0 || cur >= maxRevs {
		return cur, maxRevs, false, true
	}
	if consumeRevision {
		cur++
		e.Agent.ScreenEvalRevisions[screenID] = cur
	}
	return cur, maxRevs, true, true
}

// ConsumeCachedRevise increments the revision counter for a cached revise nudge if sourceDoc still matches e.Doc
// and auto-revision budget remains. Under Engine.Lock.
func (e *Engine) ConsumeCachedRevise(sourceDoc *doc.Doc, screenID string) (attempt int, maxRevs int, canRevise bool) {
	if sourceDoc != nil && e.Doc != sourceDoc {
		return 0, 0, false
	}
	if e.Agent.ScreenEvalRevisions == nil {
		e.Agent.ScreenEvalRevisions = map[string]int{}
	}
	maxRevs = e.TypeSafeEffectiveMaxRevisions()
	cur := e.Agent.ScreenEvalRevisions[screenID]
	if maxRevs <= 0 || cur >= maxRevs {
		return cur, maxRevs, false
	}
	cur++
	e.Agent.ScreenEvalRevisions[screenID] = cur
	return cur, maxRevs, true
}
