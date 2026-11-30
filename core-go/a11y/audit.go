package a11y

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/naddrzz/nalarupa/core-go/doc"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
	"github.com/naddrzz/nalarupa/core-go/layout"
	"github.com/naddrzz/nalarupa/core-go/render"
	"github.com/naddrzz/nalarupa/core-go/resolve"
	"github.com/naddrzz/nalarupa/core-go/svg"
)

// Class identifies a deterministic accessibility violation category.
type Class string

const (
	ClassTextContrast    Class = "text_contrast"
	ClassDarkHeadroom    Class = "dark_headroom"
	ClassGradientScrim   Class = "gradient_scrim"
	ClassNonTextContrast Class = "non_text_contrast"
	ClassTargetSize      Class = "target_size"
	ClassTypographyFloor Class = "typography_floor"
	ClassInputAnatomy    Class = "input_anatomy"
)

// Finding is one deterministic accessibility issue (possibly grouped across nodes sharing a $variable).
type Finding struct {
	Class         Class
	ScreenID      string
	NodeID        string
	NodeIDs       []string
	VarName       string
	VarScope      string
	BGVarName     string
	BGHex         string
	ThemeKey      string
	MeasuredRatio float64
	RequiredRatio float64
	SuggestedHex  string
	Message       string
}

// Report holds deterministic accessibility findings across one screen or document.
type Report struct {
	Findings []Finding
}

// Messages returns deduplicated single-line issue descriptions in deterministic order.
func (r Report) Messages() []string {
	if len(r.Findings) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(r.Findings))
	out := make([]string, 0, len(r.Findings))
	for _, f := range r.Findings {
		if f.Message == "" || seen[f.Message] {
			continue
		}
		seen[f.Message] = true
		out = append(out, f.Message)
	}
	return out
}

// ViolationCount returns the total node-level violation occurrences across findings.
func (r Report) ViolationCount() int {
	total := 0
	for _, f := range r.Findings {
		if n := len(f.NodeIDs); n > 1 {
			total += n
		} else {
			total++
		}
	}
	return total
}

// ClassSet returns the distinct violation classes present as strings.
func (r Report) ClassSet() map[string]bool {
	if len(r.Findings) == 0 {
		return nil
	}
	out := make(map[string]bool, len(r.Findings))
	for _, f := range r.Findings {
		out[string(f.Class)] = true
	}
	return out
}

// CoveredContrastIDs returns node IDs whose text contrast or dark headroom is covered by a11y findings.
func (r Report) CoveredContrastIDs() map[string]bool {
	out := map[string]bool{}
	for _, f := range r.Findings {
		if f.Class == ClassTextContrast || f.Class == ClassDarkHeadroom || f.Class == ClassGradientScrim {
			for _, id := range f.NodeIDs {
				out[id] = true
			}
			if f.NodeID != "" {
				out[f.NodeID] = true
			}
		}
	}
	return out
}

// CoveredTypographyIDs returns node IDs whose typography floor is covered by a11y findings.
func (r Report) CoveredTypographyIDs() map[string]bool {
	out := map[string]bool{}
	for _, f := range r.Findings {
		if f.Class == ClassTypographyFloor {
			for _, id := range f.NodeIDs {
				out[id] = true
			}
			if f.NodeID != "" {
				out[f.NodeID] = true
			}
		}
	}
	return out
}

// Audit runs deterministic pure-Go accessibility checks across all screens in flatsByTop
// using root + libs for $variable and component resolution.
func Audit(root *jsonv.Object, libs []resolve.Lib, flatsByTop map[string][]render.Flat) Report {
	if root == nil || len(flatsByTop) == 0 {
		return Report{}
	}
	topIDs := make([]string, 0, len(flatsByTop))
	topRawByID := map[string]jsonv.Value{}
	for _, ch := range jsonv.Items(jsonv.Get(root, "children")) {
		if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
			continue
		}
		id := jsonv.StrOr(jsonv.Get(ch, "id"))
		if id != "" && len(flatsByTop[id]) > 0 {
			topIDs = append(topIDs, id)
			topRawByID[id] = ch
		}
	}
	if len(topIDs) == 0 {
		return Report{}
	}

	rawIdx := buildRawIndex(root, libs)
	res := resolve.New(root, libs)
	var all []Finding
	for _, topID := range topIDs {
		fs := auditScreenWithResolver(root, res, rawIdx, topRawByID[topID], topID, flatsByTop[topID], nil, 0, 0, 0, false)
		all = append(all, fs...)
	}
	return Report{Findings: clusterFindings(all)}
}

// AuditScreen runs deterministic accessibility checks on a single screen, optionally sampling
// screenImg at rasterScale (translated by SVG viewOrigin X, Y when provided, defaulting to flats[0].X/Y).
func AuditScreen(root *jsonv.Object, libs []resolve.Lib, screenID string, flats []render.Flat, screenImg image.Image, rasterScale float64, viewOrigin ...float64) Report {
	if root == nil || screenID == "" || len(flats) == 0 {
		return Report{}
	}
	var topRaw jsonv.Value
	for _, ch := range jsonv.Items(jsonv.Get(root, "children")) {
		if jsonv.StrIs(jsonv.Get(ch, "id"), screenID) {
			topRaw = ch
			break
		}
	}
	if topRaw == nil {
		return Report{}
	}
	rawIdx := buildRawIndex(root, libs)
	res := resolve.New(root, libs)
	vx, vy := flats[0].X, flats[0].Y
	if len(viewOrigin) >= 2 {
		vx, vy = viewOrigin[0], viewOrigin[1]
	}
	fs := auditScreenWithResolver(root, res, rawIdx, topRaw, screenID, flats, screenImg, rasterScale, vx, vy, true)
	return Report{Findings: clusterFindings(fs)}
}

func auditScreenWithResolver(
	root *jsonv.Object,
	res *resolve.Resolver,
	rawIdx *rawIndex,
	topRaw jsonv.Value,
	screenID string,
	flats []render.Flat,
	screenImg image.Image,
	rasterScale, viewX, viewY float64,
	explicitOrigin bool,
) []Finding {
	if topRaw == nil || len(flats) == 0 {
		return nil
	}
	rn := res.Resolve(topRaw)
	if rn == nil {
		return nil
	}
	flatByID := make(map[string]render.Flat, len(flats))
	for _, fl := range flats {
		flatByID[fl.ID] = fl
	}
	hydrateBoxesFromFlats(rn, flatByID)
	if rn.W <= 0 || rn.H <= 0 {
		return nil
	}

	if screenImg != nil && rasterScale <= 0 {
		b := screenImg.Bounds()
		if !b.Empty() && rn.W > 0 {
			rasterScale = float64(b.Dx()) / rn.W
		}
	}
	if !explicitOrigin {
		viewX, viewY = rn.X, rn.Y
	}

	rawMeta := map[string]rawNodeMeta{}
	collectRawMeta(rawIdx, topRaw, "", "", defaultThemes(root), rawMeta, 0)

	isMobileScreen := rn.W > 0 && rn.W <= 440 && rn.H >= 480

	ctx := &auditCtx{
		screenID:       screenID,
		isMobileScreen: isMobileScreen,
		rawMeta:        rawMeta,
		flatByID:       flatByID,
		screenImg:      screenImg,
		rasterScale:    rasterScale,
		viewX:          viewX,
		viewY:          viewY,
	}

	ctx.walkNode(rn, nil, bgLayer{}, nil, false, false)
	return ctx.findings
}

func hydrateBoxesFromFlats(rn *resolve.RNode, flatByID map[string]render.Flat) {
	if rn == nil {
		return
	}
	if fl, ok := flatByID[rn.ID]; ok {
		rn.X, rn.Y, rn.W, rn.H = fl.X, fl.Y, fl.W, fl.H
	}
	for _, k := range rn.Kids {
		hydrateBoxesFromFlats(k, flatByID)
	}
}

// ── Raw AST variable & theme metadata ───────────────────────────────────────

type rawNodeMeta struct {
	fillVar        string
	fillVarScope   string
	strokeVar      string
	strokeVarScope string
	themeKey       string
	fixedHeight    bool
}

type rawIndex struct {
	nodes map[string]jsonv.Value
	vars  map[string]*jsonv.Object
}

func buildRawIndex(root jsonv.Value, libs []resolve.Lib) *rawIndex {
	idx := &rawIndex{
		nodes: map[string]jsonv.Value{},
		vars:  map[string]*jsonv.Object{},
	}
	if v := jsonv.Obj(jsonv.Get(root, "variables")); v != nil {
		idx.vars[""] = v
	}
	doc.Walk(jsonv.Items(jsonv.Get(root, "children")), func(n jsonv.Value) {
		if id, ok := jsonv.Str(jsonv.Get(n, "id")); ok && id != "" {
			idx.nodes[id] = n
		}
	})
	for _, l := range libs {
		if v := jsonv.Obj(jsonv.Get(l.Root, "variables")); v != nil {
			idx.vars[l.Alias] = v
		}
		doc.Walk(jsonv.Items(jsonv.Get(l.Root, "children")), func(n jsonv.Value) {
			if id, ok := jsonv.Str(jsonv.Get(n, "id")); ok && id != "" {
				idx.nodes[l.Alias+":"+id] = n
			}
		})
	}
	return idx
}

type themePair struct{ axis, val string }

func defaultThemes(root jsonv.Value) []themePair {
	var out []themePair
	if t := jsonv.Obj(jsonv.Get(root, "themes")); t != nil {
		t.Each(func(axis string, vals jsonv.Value) {
			items := jsonv.Items(vals)
			if len(items) == 0 {
				return
			}
			if s, ok := jsonv.Str(items[0]); ok {
				out = append(out, themePair{axis, s})
			}
		})
	}
	return out
}

func mergeThemePairs(theme []themePair, node jsonv.Value) []themePair {
	t := jsonv.Obj(jsonv.Get(node, "theme"))
	if t == nil {
		return theme
	}
	out := append([]themePair(nil), theme...)
	t.Each(func(axis string, v jsonv.Value) {
		val := jsonv.StrOr(v)
		for i := range out {
			if out[i].axis == axis {
				out[i].val = val
				return
			}
		}
		out = append(out, themePair{axis, val})
	})
	return out
}

func formatThemeKey(theme []themePair) string {
	if len(theme) == 0 {
		return ""
	}
	parts := make([]string, len(theme))
	for i, tp := range theme {
		parts[i] = tp.axis + "=" + tp.val
	}
	slices.Sort(parts)
	return strings.Join(parts, ";")
}

func extractVarRef(v jsonv.Value) string {
	if v == nil {
		return ""
	}
	if s, ok := jsonv.Str(v); ok {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "$") && len(s) > 1 {
			return s
		}
		return ""
	}
	if arr := jsonv.Arr(v); arr != nil {
		for i := len(arr.Items) - 1; i >= 0; i-- {
			it := arr.Items[i]
			if jsonv.IsFalse(jsonv.Get(it, "enabled")) {
				continue
			}
			if ref := extractVarRef(it); ref != "" {
				return ref
			}
			// If topmost enabled fill is a literal color, it overrides any variable beneath.
			if _, isFlat := svg.Flat(it); isFlat {
				return ""
			}
		}
		return ""
	}
	if obj := jsonv.Obj(v); obj != nil {
		if jsonv.IsFalse(jsonv.Get(obj, "enabled")) {
			return ""
		}
		ty := strings.ToLower(strings.TrimSpace(jsonv.StrOr(jsonv.Get(obj, "type"))))
		if ty == "" || ty == "color" || ty == "solid" {
			if ref := extractVarRef(jsonv.Get(obj, "color")); ref != "" {
				return ref
			}
			if ref := extractVarRef(jsonv.Get(obj, "value")); ref != "" {
				return ref
			}
		}
	}
	return ""
}

func scopedRefKey(scope, r string) string {
	if scope == "" || strings.Contains(r, ":") {
		return r
	}
	return scope + ":" + r
}

func scopeTagValue(v jsonv.Value, scope string) jsonv.Value {
	switch x := v.(type) {
	case string:
		if strings.HasPrefix(x, "$") && len(x) > 1 {
			return "\x00scope:" + scope + "\x00" + x
		}
		return x
	case *jsonv.Array:
		out := make([]jsonv.Value, len(x.Items))
		for i, it := range x.Items {
			out[i] = scopeTagValue(it, scope)
		}
		return &jsonv.Array{Items: out}
	case *jsonv.Object:
		out := jsonv.NewObject()
		x.Each(func(k string, it jsonv.Value) {
			out.Set(k, scopeTagValue(it, scope))
		})
		return out
	}
	return jsonv.Clone(v)
}

func unwrapScopedVar(raw, defaultScope string) (varName, varScope string) {
	if strings.HasPrefix(raw, "\x00scope:") {
		rest := strings.TrimPrefix(raw, "\x00scope:")
		if sc, v, ok := strings.Cut(rest, "\x00"); ok {
			return v, sc
		}
	}
	if strings.HasPrefix(raw, "$") && len(raw) > 1 {
		return raw, defaultScope
	}
	return "", ""
}

func extractScopedVarRef(v jsonv.Value, defaultScope string) (string, string) {
	if v == nil {
		return "", ""
	}
	if s, ok := jsonv.Str(v); ok {
		s = strings.TrimSpace(s)
		if vn, sc := unwrapScopedVar(s, defaultScope); vn != "" {
			return vn, sc
		}
		return "", ""
	}
	if arr := jsonv.Arr(v); arr != nil {
		for i := len(arr.Items) - 1; i >= 0; i-- {
			it := arr.Items[i]
			if jsonv.IsFalse(jsonv.Get(it, "enabled")) {
				continue
			}
			if vn, sc := extractScopedVarRef(it, defaultScope); vn != "" {
				return vn, sc
			}
			if _, isFlat := svg.Flat(it); isFlat {
				return "", ""
			}
		}
		return "", ""
	}
	if obj := jsonv.Obj(v); obj != nil {
		if jsonv.IsFalse(jsonv.Get(obj, "enabled")) {
			return "", ""
		}
		ty := strings.ToLower(strings.TrimSpace(jsonv.StrOr(jsonv.Get(obj, "type"))))
		if ty == "" || ty == "color" || ty == "solid" {
			if vn, sc := extractScopedVarRef(jsonv.Get(obj, "color"), defaultScope); vn != "" {
				return vn, sc
			}
			if vn, sc := extractScopedVarRef(jsonv.Get(obj, "value"), defaultScope); vn != "" {
				return vn, sc
			}
		}
	}
	return "", ""
}

func expandRawRef(idx *rawIndex, node jsonv.Value, scope string, depth int) (jsonv.Value, string, bool) {
	if depth > 16 {
		return nil, "", false
	}
	ref, ok := jsonv.Str(jsonv.Get(node, "ref"))
	if !ok {
		return nil, "", false
	}
	key := scopedRefKey(scope, ref)
	comp, ok := idx.nodes[key]
	if !ok {
		return nil, "", false
	}
	compScope := ""
	if a, _, has := strings.Cut(key, ":"); has {
		compScope = a
	}
	var merged jsonv.Value
	var mergedScope string
	if jsonv.StrIs(jsonv.Get(comp, "type"), "ref") {
		if merged, mergedScope, ok = expandRawRef(idx, comp, compScope, depth+1); !ok {
			return nil, "", false
		}
	} else {
		merged, mergedScope = jsonv.Clone(comp), compScope
	}
	m := jsonv.Obj(merged)
	inst := jsonv.Obj(node)
	if m == nil || inst == nil {
		return nil, "", false
	}
	outerVal := func(v jsonv.Value) jsonv.Value {
		if mergedScope == scope {
			return jsonv.Clone(v)
		}
		return scopeTagValue(v, scope)
	}
	inst.Each(func(k string, v jsonv.Value) {
		switch k {
		case "id", "type", "ref", "descendants", "reusable":
		default:
			if t := jsonv.Obj(jsonv.Get(m, "theme")); k == "theme" && t != nil {
				mergeRawInto(t, v)
				return
			}
			m.Set(k, outerVal(v))
		}
	})
	m.Set("reusable", false)
	if desc := jsonv.Obj(jsonv.Get(node, "descendants")); desc != nil {
		desc.Each(func(k string, over jsonv.Value) {
			applyRawOverride(m, k, outerVal(over))
		})
	}
	return m, mergedScope, true
}

func applyRawOverride(root *jsonv.Object, key string, over jsonv.Value) {
	head, rest, hasRest := strings.Cut(key, "/")
	parent, i := findRawDesc(root, head)
	if parent == nil {
		return
	}
	target := jsonv.Obj(parent.Items[i])
	switch {
	case hasRest && target != nil && jsonv.StrIs(jsonv.Get(target, "type"), "ref"):
		desc := jsonv.Obj(jsonv.Get(target, "descendants"))
		if desc == nil {
			desc = jsonv.NewObject()
			target.Set("descendants", desc)
		}
		slot, ok := desc.Get(rest)
		if !ok {
			slot = jsonv.NewObject()
			desc.Set(rest, slot)
		}
		if s := jsonv.Obj(slot); s != nil {
			mergeRawInto(s, over)
		}
	case hasRest:
		if target != nil {
			applyRawOverride(target, rest, over)
		}
	case jsonv.Obj(over) != nil && jsonv.Obj(over).Has("type"):
		id := jsonv.Get(parent.Items[i], "id")
		repl := jsonv.Obj(jsonv.Clone(over))
		repl.Set("id", jsonv.Clone(id))
		parent.Items[i] = repl
	default:
		if target != nil {
			mergeRawInto(target, over)
		}
	}
}

func findRawDesc(node jsonv.Value, id string) (*jsonv.Array, int) {
	kids := jsonv.Arr(jsonv.Get(node, "children"))
	if kids == nil {
		return nil, 0
	}
	for i, k := range kids.Items {
		if jsonv.StrIs(jsonv.Get(k, "id"), id) {
			return kids, i
		}
	}
	for _, k := range kids.Items {
		if a, i := findRawDesc(k, id); a != nil {
			return a, i
		}
	}
	return nil, 0
}

func mergeRawInto(target *jsonv.Object, over jsonv.Value) {
	if o := jsonv.Obj(over); o != nil {
		o.Each(func(k string, v jsonv.Value) { target.Set(k, jsonv.Clone(v)) })
	}
}

func collectRawMeta(idx *rawIndex, node jsonv.Value, prefix, scope string, parentTheme []themePair, out map[string]rawNodeMeta, depth int) {
	if depth > 64 {
		return
	}
	obj := jsonv.Obj(node)
	if obj == nil {
		return
	}
	if jsonv.IsFalse(jsonv.Get(obj, "enabled")) {
		return
	}
	theme := mergeThemePairs(parentTheme, node)
	ownID := jsonv.StrOr(jsonv.Get(node, "id"))
	path := ownID
	if prefix != "" {
		path = prefix + "/" + ownID
	}
	wasRef := jsonv.StrIs(jsonv.Get(node, "type"), "ref")
	childPrefix := prefix
	if wasRef {
		childPrefix = path
		merged, mergedScope, ok := expandRawRef(idx, node, scope, 0)
		if !ok {
			return
		}
		theme = mergeThemePairs(theme, merged)
		node, scope = merged, mergedScope
		obj = jsonv.Obj(node)
		if obj == nil || jsonv.IsFalse(jsonv.Get(obj, "enabled")) {
			return
		}
	}

	fillV, _ := obj.Get("fill")
	strokeV, _ := obj.Get("stroke")
	fVar, fScope := extractScopedVarRef(fillV, scope)
	sVar, sScope := extractScopedVarRef(strokeV, scope)

	hVal, hasH := obj.Get("height")
	_, fixedH := resolve.Num(hVal)
	if !hasH {
		fixedH = false
	}

	out[path] = rawNodeMeta{
		fillVar:        fVar,
		fillVarScope:   fScope,
		strokeVar:      sVar,
		strokeVarScope: sScope,
		themeKey:       formatThemeKey(theme),
		fixedHeight:    fixedH,
	}

	for _, k := range jsonv.Items(jsonv.Get(node, "children")) {
		collectRawMeta(idx, k, childPrefix, scope, theme, out, depth+1)
	}
}

// ── Compositing & Backdrop Propagation ──────────────────────────────────────

type bgSample struct {
	rgba [4]float64
}

type bgPartial struct {
	box     svg.Rect
	layer   bgLayer
	groupOp float64 // > 0 when layer holds an isolated partial group to resolve against itself before scaling by groupOp
}

type bgLayer struct {
	samples      []bgSample
	scrimSamples []bgSample
	partials     []bgPartial
	hasImage     bool
	hasGrad      bool
	hasShader    bool
	sourceBox    *svg.Rect
	sourceID     string
	sourceName   string
	sourceVar    string
}

type isoLayer struct {
	opacity float64
	under   bgLayer
}

func (b bgLayer) clone() bgLayer {
	out := b
	out.samples = slices.Clone(b.samples)
	out.scrimSamples = slices.Clone(b.scrimSamples)
	if len(b.partials) > 0 {
		out.partials = make([]bgPartial, len(b.partials))
		for i, p := range b.partials {
			out.partials[i] = bgPartial{box: p.box, layer: p.layer.clone(), groupOp: p.groupOp}
		}
	}
	if b.sourceBox != nil {
		cp := *b.sourceBox
		out.sourceBox = &cp
	}
	return out
}

func (b bgLayer) allOpaque() bool {
	if len(b.samples) == 0 {
		return false
	}
	for _, s := range b.samples {
		if s.rgba[3] < 0.999 {
			return false
		}
	}
	return true
}

func (b bgLayer) representativeHex() string {
	if len(b.samples) == 0 {
		return ""
	}
	return FormatHex([3]float64{b.samples[0].rgba[0], b.samples[0].rgba[1], b.samples[0].rgba[2]})
}

func compactBgSamples(samples []bgSample, maxN int) []bgSample {
	if len(samples) <= maxN {
		return samples
	}
	sorted := slices.Clone(samples)
	sort.SliceStable(sorted, func(i, j int) bool {
		li := RelativeLuminance([3]float64{sorted[i].rgba[0], sorted[i].rgba[1], sorted[i].rgba[2]})
		lj := RelativeLuminance([3]float64{sorted[j].rgba[0], sorted[j].rgba[1], sorted[j].rgba[2]})
		if li != lj {
			return li < lj
		}
		return sorted[i].rgba[3] < sorted[j].rgba[3]
	})
	out := make([]bgSample, 0, maxN)
	out = append(out, sorted[0])
	if maxN > 2 {
		step := float64(len(sorted)-1) / float64(maxN-1)
		for k := 1; k < maxN-1; k++ {
			idx := int(math.Round(float64(k) * step))
			if idx >= len(sorted) {
				idx = len(sorted) - 1
			}
			out = append(out, sorted[idx])
		}
	}
	out = append(out, sorted[len(sorted)-1])
	return out
}

func updateScrimSamples(out bgLayer, fg [4]float64) bgLayer {
	if !(out.hasImage || out.hasGrad || out.hasShader) || fg[3] <= 0 {
		return out
	}
	if len(out.scrimSamples) == 0 {
		out.scrimSamples = []bgSample{{rgba: fg}}
		return out
	}
	next := make([]bgSample, 0, len(out.scrimSamples))
	for _, s := range out.scrimSamples {
		next = append(next, bgSample{rgba: CompositeOver(fg, s.rgba)})
	}
	out.scrimSamples = compactBgSamples(next, 12)
	return out
}

func applyPaintSampleToBg(under bgLayer, fg [4]float64, fgVar string) bgLayer {
	if fg[3] <= 0 {
		return under
	}
	if fg[3] >= 0.999 {
		return bgLayer{
			samples:   []bgSample{{rgba: [4]float64{fg[0], fg[1], fg[2], 1}}},
			sourceVar: fgVar,
		}
	}
	if len(under.samples) == 0 {
		out := under.clone()
		out.samples = []bgSample{{rgba: fg}}
		return updateScrimSamples(out, fg)
	}
	out := under.clone()
	out.samples = make([]bgSample, 0, len(under.samples))
	for _, s := range under.samples {
		out.samples = append(out.samples, bgSample{rgba: CompositeOver(fg, s.rgba)})
	}
	out.samples = compactBgSamples(out.samples, 12)
	out = updateScrimSamples(out, fg)
	// Translucent overlay does not replace sourceVar of solid card beneath unless under had none.
	if out.sourceVar == "" {
		out.sourceVar = fgVar
	}
	return out
}

func parseGradientStops(obj *jsonv.Object) [][4]float64 {
	if obj == nil {
		return nil
	}
	opacity := 1.0
	if op, ok := resolve.Num(jsonv.Get(obj, "opacity")); ok {
		opacity = clamp01(op)
	}
	if opacity <= 0 {
		return nil
	}
	colors := jsonv.Arr(jsonv.Get(obj, "colors"))
	if colors == nil {
		return nil
	}
	var out [][4]float64
	for _, c := range colors.Items {
		cs, ok := jsonv.Str(jsonv.Get(c, "color"))
		if !ok {
			continue
		}
		rgba, ok := ParseHex(cs)
		if !ok {
			continue
		}
		rgba[3] *= opacity
		out = append(out, rgba)
	}
	return out
}

func applyNodeFillsToBg(under bgLayer, n *resolve.RNode, meta rawNodeMeta) bgLayer {
	if n == nil {
		return under
	}
	fillV, _ := n.P.Get("fill")
	fills := svg.Fills(fillV)
	if len(fills) == 0 {
		return under
	}
	cur := under.clone()
	nodeBox := svg.Rect{X: n.X, Y: n.Y, W: n.W, H: n.H}

	for _, fv := range fills {
		if m, _ := jsonv.Str(jsonv.Get(fv, "blendMode")); svg.BlendMode(m) != "" {
			return bgLayer{}
		}
		if c, ok := svg.Flat(fv); ok {
			if c[3] <= 0 {
				continue
			}
			fVar := ""
			if meta.fillVarScope == "" {
				fVar = meta.fillVar
			}
			if c[3] < 0.999 && len(cur.partials) > 0 {
				cur = appendPartialUnder(cur, nodeBox, bgLayer{
					samples:   []bgSample{{rgba: c}},
					sourceVar: fVar,
				})
				continue
			}
			cur = applyPaintSampleToBg(cur, c, fVar)
			continue
		}
		obj := jsonv.Obj(fv)
		if obj == nil {
			continue
		}
		ty := strings.ToLower(strings.TrimSpace(jsonv.StrOr(jsonv.Get(obj, "type"))))
		switch ty {
		case "gradient":
			stops := parseGradientStops(obj)
			if len(stops) == 0 {
				continue
			}
			if len(cur.partials) > 0 {
				var gSamples []bgSample
				for _, st := range stops {
					if st[3] > 0 {
						gSamples = append(gSamples, bgSample{rgba: st})
					}
				}
				if len(gSamples) == 0 {
					continue
				}
				cp := nodeBox
				cur = appendPartialUnder(cur, nodeBox, bgLayer{
					samples:    compactBgSamples(gSamples, 12),
					hasGrad:    true,
					sourceBox:  &cp,
					sourceID:   n.ID,
					sourceName: n.Name(),
				})
				continue
			}
			var combined []bgSample
			for _, st := range stops {
				if st[3] <= 0 {
					continue
				}
				if len(cur.samples) == 0 {
					combined = append(combined, bgSample{rgba: st})
				} else {
					for _, prev := range cur.samples {
						combined = append(combined, bgSample{rgba: CompositeOver(st, prev.rgba)})
					}
				}
			}
			if len(combined) == 0 {
				continue
			}
			cur.samples = compactBgSamples(combined, 12)
			if cur.hasImage || cur.hasShader {
				var nextScrim []bgSample
				for _, st := range stops {
					if st[3] <= 0 {
						continue
					}
					if len(cur.scrimSamples) == 0 {
						nextScrim = append(nextScrim, bgSample{rgba: st})
					} else {
						for _, prev := range cur.scrimSamples {
							nextScrim = append(nextScrim, bgSample{rgba: CompositeOver(st, prev.rgba)})
						}
					}
				}
				if len(nextScrim) > 0 {
					cur.scrimSamples = compactBgSamples(nextScrim, 12)
				}
			} else {
				cur.scrimSamples = nil
			}
			cur.hasGrad = true
			cp := nodeBox
			cur.sourceBox = &cp
			cur.sourceID = n.ID
			cur.sourceName = n.Name()
			cur.sourceVar = ""
		case "image", "mesh_gradient", "shader":
			op := 1.0
			if v, ok := resolve.Num(jsonv.Get(obj, "opacity")); ok {
				op = clamp01(v)
			}
			if op <= 0 {
				continue
			}
			if len(cur.partials) > 0 {
				cp := nodeBox
				ml := bgLayer{
					samples:    []bgSample{{rgba: [4]float64{0, 0, 0, op}}},
					sourceBox:  &cp,
					sourceID:   n.ID,
					sourceName: n.Name(),
				}
				if ty == "image" {
					ml.hasImage = true
				} else {
					ml.hasShader = true
				}
				cur = appendPartialUnder(cur, nodeBox, ml)
				continue
			}
			if ty == "image" {
				cur.hasImage = true
			} else {
				cur.hasShader = true
			}
			cur.scrimSamples = nil
			cp := nodeBox
			cur.sourceBox = &cp
			cur.sourceID = n.ID
			cur.sourceName = n.Name()
			cur.sourceVar = ""
			if len(cur.samples) == 0 {
				cur.samples = []bgSample{{rgba: [4]float64{0, 0, 0, op}}}
			}
		}
	}
	return cur
}

func uprightNode(n *resolve.RNode) bool {
	rot, _ := n.F("rotation")
	return rot == 0 && !n.B("flipX") && !n.B("flipY")
}

func rectsOverlap(a, b svg.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func rectCovers(outer, inner svg.Rect) bool {
	return outer.X <= inner.X+0.5 && outer.Y <= inner.Y+0.5 &&
		inner.X+inner.W <= outer.X+outer.W+0.5 && inner.Y+inner.H <= outer.Y+outer.H+0.5
}

func scaleBgLayerOpacity(l bgLayer, op float64) bgLayer {
	out := l.clone()
	for i := range out.samples {
		out.samples[i].rgba[3] *= op
	}
	for i := range out.scrimSamples {
		out.scrimSamples[i].rgba[3] *= op
	}
	return out
}

func intersectRect(a, b svg.Rect) (svg.Rect, bool) {
	x0 := math.Max(a.X, b.X)
	y0 := math.Max(a.Y, b.Y)
	x1 := math.Min(a.X+a.W, b.X+b.W)
	y1 := math.Min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return svg.Rect{}, false
	}
	return svg.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, true
}

func appendPartialUnder(dst bgLayer, box svg.Rect, l bgLayer) bgLayer {
	if len(l.samples) == 0 && !l.hasImage && !l.hasGrad && !l.hasShader {
		return dst
	}
	if len(dst.partials) >= 64 {
		return dst
	}
	dst.partials = append(dst.partials, bgPartial{box: box, layer: l.clone()})
	return dst
}

func appendPartialEntry(dst bgLayer, p bgPartial) bgLayer {
	if p.groupOp <= 0 && len(p.layer.samples) == 0 && !p.layer.hasImage && !p.layer.hasGrad && !p.layer.hasShader {
		return dst
	}
	if p.groupOp > 0 && len(p.layer.samples) == 0 && len(p.layer.partials) == 0 && !p.layer.hasImage && !p.layer.hasGrad && !p.layer.hasShader {
		return dst
	}
	if len(dst.partials) >= 64 {
		return dst
	}
	dst.partials = append(dst.partials, bgPartial{box: p.box, layer: p.layer.clone(), groupOp: p.groupOp})
	return dst
}

func collectPartialUnder(node *resolve.RNode, targetBox svg.Rect, rawMeta map[string]rawNodeMeta, clipBox *svg.Rect, out bgLayer) bgLayer {
	if node == nil || node.Type == "text" {
		return out
	}
	op, hasOp := node.F("opacity")
	if !hasOp {
		op = 1
	}
	if op <= 0 {
		return out
	}
	box := svg.Rect{X: node.X, Y: node.Y, W: node.W, H: node.H}
	clippedOut := false
	if clipBox != nil {
		if clipped, ok := intersectRect(box, *clipBox); ok {
			box = clipped
		} else {
			clippedOut = true
		}
	}
	isBounded := node.Type != "group" && (node.B("clip") || len(node.Kids) == 0)
	if isBounded && (clippedOut || !rectsOverlap(box, targetBox)) {
		return out
	}
	nextClip := clipBox
	if !clippedOut && node.Type == "frame" && node.B("clip") {
		c := box
		nextClip = &c
	}
	meta := rawMeta[node.ID]

	var ownLayer bgLayer
	hasOwn := false
	if !clippedOut && rectsOverlap(box, targetBox) {
		fv, _ := node.P.Get("fill")
		if len(svg.Fills(fv)) > 0 {
			ownLayer = applyNodeFillsToBg(bgLayer{}, node, meta)
			if ownLayer.sourceBox != nil && clipBox != nil {
				if cSrc, ok := intersectRect(*ownLayer.sourceBox, *clipBox); ok {
					ownLayer.sourceBox = &cSrc
				}
			}
			hasOwn = len(ownLayer.samples) > 0 || ownLayer.hasImage || ownLayer.hasGrad || ownLayer.hasShader
		}
	}

	if op < 1 && len(node.Kids) > 0 {
		grp := bgLayer{}
		if hasOwn {
			grp = appendPartialUnder(grp, box, ownLayer)
		}
		for _, ck := range node.Kids {
			grp = collectPartialUnder(ck, targetBox, rawMeta, nextClip, grp)
		}
		if len(grp.partials) == 0 {
			return out
		}
		grpBox := targetBox
		if isBounded && !clippedOut {
			grpBox = box
		}
		return appendPartialEntry(out, bgPartial{box: grpBox, layer: grp, groupOp: op})
	}

	if hasOwn {
		if op < 1 {
			ownLayer = scaleBgLayerOpacity(ownLayer, op)
		}
		out = appendPartialUnder(out, box, ownLayer)
	}
	for _, ck := range node.Kids {
		out = collectPartialUnder(ck, targetBox, rawMeta, nextClip, out)
	}
	return out
}

func mergePartialLayer(base bgLayer, p bgPartial, targetBox svg.Rect) bgLayer {
	out := base.clone()
	if rectCovers(p.box, targetBox) {
		if len(p.layer.samples) == 1 && p.layer.samples[0].rgba[3] >= 0.999 &&
			!p.layer.hasImage && !p.layer.hasGrad && !p.layer.hasShader {
			return bgLayer{
				samples:   slices.Clone(p.layer.samples),
				sourceVar: p.layer.sourceVar,
			}
		}
		if len(p.layer.samples) > 0 {
			var next []bgSample
			for _, ls := range p.layer.samples {
				if len(out.samples) == 0 {
					next = append(next, ls)
				} else {
					for _, bs := range out.samples {
						next = append(next, bgSample{rgba: CompositeOver(ls.rgba, bs.rgba)})
					}
				}
			}
			out.samples = compactBgSamples(next, 12)
		}
		if p.layer.hasImage || p.layer.hasGrad || p.layer.hasShader {
			if p.layer.hasImage {
				out.hasImage = true
			}
			if p.layer.hasGrad {
				out.hasGrad = true
			}
			if p.layer.hasShader {
				out.hasShader = true
			}
			out.scrimSamples = slices.Clone(p.layer.scrimSamples)
			if p.layer.sourceBox != nil {
				cp := *p.layer.sourceBox
				out.sourceBox = &cp
				out.sourceID = p.layer.sourceID
				out.sourceName = p.layer.sourceName
			}
		} else if out.hasImage || out.hasGrad || out.hasShader {
			for _, ls := range p.layer.samples {
				out = updateScrimSamples(out, ls.rgba)
			}
		}
		return out
	}
	if p.layer.hasImage || p.layer.hasGrad || p.layer.hasShader {
		out.hasImage = out.hasImage || p.layer.hasImage
		out.hasGrad = out.hasGrad || p.layer.hasGrad
		out.hasShader = out.hasShader || p.layer.hasShader
		out.scrimSamples = slices.Clone(p.layer.scrimSamples)
		if p.layer.sourceBox != nil {
			cp := *p.layer.sourceBox
			out.sourceBox = &cp
			out.sourceID = p.layer.sourceID
			out.sourceName = p.layer.sourceName
		}
	}
	if len(p.layer.samples) > 0 {
		var over []bgSample
		if len(out.samples) == 0 {
			over = slices.Clone(p.layer.samples)
		} else {
			for _, ls := range p.layer.samples {
				for _, bs := range out.samples {
					over = append(over, bgSample{rgba: CompositeOver(ls.rgba, bs.rgba)})
				}
			}
		}
		merged := append(slices.Clone(out.samples), over...)
		out.samples = compactBgSamples(merged, 12)
	}
	return out
}

func resolvePartialsForLayer(b bgLayer, targetBox svg.Rect) bgLayer {
	if len(b.partials) == 0 {
		return b
	}
	partials := b.partials
	out := b.clone()
	out.partials = nil
	for _, p := range partials {
		if !rectsOverlap(p.box, targetBox) {
			continue
		}
		if p.groupOp > 0 {
			resolvedGroup := resolvePartialsForLayer(p.layer, targetBox)
			if len(resolvedGroup.samples) == 0 && !resolvedGroup.hasImage && !resolvedGroup.hasGrad && !resolvedGroup.hasShader {
				continue
			}
			scaled := scaleBgLayerOpacity(resolvedGroup, p.groupOp)
			covBox := p.box
			if len(p.layer.samples) == 0 {
				coveredByPart := false
				for _, lp := range p.layer.partials {
					if rectsOverlap(lp.box, targetBox) && rectCovers(lp.box, targetBox) {
						coveredByPart = true
						break
					}
				}
				if !coveredByPart {
					covBox = svg.Rect{}
				}
			}
			out = mergePartialLayer(out, bgPartial{box: covBox, layer: scaled}, targetBox)
			continue
		}
		out = mergePartialLayer(out, p, targetBox)
	}
	return out
}

func resolvePartialsForBox(outer bgLayer, iso []isoLayer, targetBox svg.Rect) (bgLayer, []isoLayer) {
	resolvedOuter := resolvePartialsForLayer(outer, targetBox)
	if len(iso) == 0 {
		return resolvedOuter, iso
	}
	hasPartial := false
	for _, l := range iso {
		if len(l.under.partials) > 0 {
			hasPartial = true
			break
		}
	}
	if !hasPartial {
		return resolvedOuter, iso
	}
	resolvedIso := make([]isoLayer, len(iso))
	for i, l := range iso {
		resolvedIso[i] = isoLayer{opacity: l.opacity, under: resolvePartialsForLayer(l.under, targetBox)}
	}
	return resolvedOuter, resolvedIso
}

func compositeSiblingUnder(sib *resolve.RNode, targetBox svg.Rect, under bgLayer, rawMeta map[string]rawNodeMeta) bgLayer {
	return compositeSiblingUnderWithClip(sib, targetBox, under, rawMeta, nil)
}

func compositeSiblingUnderWithClip(sib *resolve.RNode, targetBox svg.Rect, under bgLayer, rawMeta map[string]rawNodeMeta, clipBox *svg.Rect) bgLayer {
	if sib == nil || sib.Type == "text" {
		return under
	}
	op, hasOp := sib.F("opacity")
	if !hasOp {
		op = 1
	}
	if op <= 0 {
		return under
	}
	sibBox := svg.Rect{X: sib.X, Y: sib.Y, W: sib.W, H: sib.H}
	clippedOut := false
	if clipBox != nil {
		if clipped, ok := intersectRect(sibBox, *clipBox); ok {
			sibBox = clipped
		} else {
			clippedOut = true
		}
	}
	isBounded := sib.Type != "group" && (sib.B("clip") || len(sib.Kids) == 0)
	if isBounded && (clippedOut || !rectsOverlap(sibBox, targetBox)) {
		return under
	}
	isRect := sib.Type == "rectangle" || sib.Type == "frame"
	coversTarget := !clippedOut && isRect && uprightNode(sib) && rectCovers(sibBox, targetBox)
	meta := rawMeta[sib.ID]

	if !coversTarget {
		return collectPartialUnder(sib, targetBox, rawMeta, clipBox, under.clone())
	}

	childClip := clipBox
	if sib.Type == "frame" && sib.B("clip") {
		c := sibBox
		childClip = &c
	}

	if op < 1 {
		local := bgLayer{}
		local = applyNodeFillsToBg(local, sib, meta)
		for _, ck := range sib.Kids {
			local = compositeSiblingUnderWithClip(ck, targetBox, local, rawMeta, childClip)
		}
		if len(local.samples) == 0 && len(local.partials) == 0 && !local.hasImage && !local.hasGrad && !local.hasShader {
			return under
		}
		out := under.clone()
		if len(local.partials) > 0 {
			return appendPartialEntry(out, bgPartial{box: sibBox, layer: local, groupOp: op})
		}
		if len(out.partials) > 0 {
			cov := local.clone()
			out = appendPartialUnder(out, sibBox, scaleBgLayerOpacity(cov, op))
			return out
		}
		if len(local.samples) > 0 {
			var composited []bgSample
			if len(out.samples) == 0 {
				for _, ls := range local.samples {
					s := ls.rgba
					s[3] *= op
					composited = append(composited, bgSample{rgba: s})
				}
			} else {
				for _, ls := range local.samples {
					s := ls.rgba
					s[3] *= op
					for _, us := range out.samples {
						composited = append(composited, bgSample{rgba: CompositeOver(s, us.rgba)})
					}
				}
			}
			out.samples = compactBgSamples(composited, 12)
		}
		if local.hasImage || local.hasGrad || local.hasShader {
			if local.hasImage {
				out.hasImage = true
			}
			if local.hasGrad {
				out.hasGrad = true
			}
			if local.hasShader {
				out.hasShader = true
			}
			out.scrimSamples = slices.Clone(scaleBgLayerOpacity(local, op).scrimSamples)
			if local.sourceBox != nil {
				out.sourceBox = local.sourceBox
				out.sourceID = local.sourceID
				out.sourceName = local.sourceName
			}
		} else if out.hasImage || out.hasGrad || out.hasShader {
			for _, ls := range local.samples {
				s := ls.rgba
				s[3] *= op
				out = updateScrimSamples(out, s)
			}
		}
		return out
	}

	cur := applyNodeFillsToBg(under, sib, meta)
	for _, ck := range sib.Kids {
		cur = compositeSiblingUnderWithClip(ck, targetBox, cur, rawMeta, childClip)
	}
	return cur
}

func compositeThroughIso(fgRGB [3]float64, fgAlpha float64, iso []isoLayer, outerBG [3]float64) (effFG [3]float64, effBG [3]float64) {
	fgBuf := [4]float64{fgRGB[0], fgRGB[1], fgRGB[2], clamp01(fgAlpha)}
	bgBuf := [4]float64{}

	for i := len(iso) - 1; i >= 0; i-- {
		layer := iso[i]
		if len(layer.under.samples) > 0 {
			u := layer.under.samples[0].rgba
			fgBuf = CompositeOver(fgBuf, u)
			bgBuf = CompositeOver(bgBuf, u)
		}
		fgBuf[3] = clamp01(fgBuf[3] * layer.opacity)
		bgBuf[3] = clamp01(bgBuf[3] * layer.opacity)
	}

	return CompositeOverOpaque(fgBuf, outerBG), CompositeOverOpaque(bgBuf, outerBG)
}

func expandIsoLayers(iso []isoLayer) [][]isoLayer {
	if len(iso) == 0 {
		return [][]isoLayer{nil}
	}
	// Build combinations when an iso layer has multi-stop samples, bounded cleanly.
	combos := [][]isoLayer{{}}
	for _, l := range iso {
		var variants []isoLayer
		if len(l.under.samples) == 0 {
			variants = []isoLayer{{opacity: l.opacity}}
		} else {
			for _, s := range l.under.samples {
				u := l.under
				u.samples = []bgSample{s}
				variants = append(variants, isoLayer{opacity: l.opacity, under: u})
			}
		}
		var next [][]isoLayer
	outerLoop:
		for _, c := range combos {
			for _, v := range variants {
				cp := make([]isoLayer, len(c)+1)
				copy(cp, c)
				cp[len(c)] = v
				next = append(next, cp)
				if len(next) >= 12 {
					break outerLoop
				}
			}
		}
		combos = next
	}
	return combos
}

func effectiveSourceInfo(iso []isoLayer, outer bgLayer, targetBox svg.Rect) (hasRaster bool, hasGrad bool, box *svg.Rect, id, name string, insideIsoIdx int) {
	for i := len(iso) - 1; i >= 0; i-- {
		u := iso[i].under
		if u.sourceBox != nil && (u.hasImage || u.hasGrad || u.hasShader) && rectsOverlap(targetBox, *u.sourceBox) {
			return u.hasImage || u.hasShader, u.hasGrad, u.sourceBox, u.sourceID, u.sourceName, i
		}
	}
	if outer.sourceBox != nil && (outer.hasImage || outer.hasGrad || outer.hasShader) && rectsOverlap(targetBox, *outer.sourceBox) {
		return outer.hasImage || outer.hasShader, outer.hasGrad, outer.sourceBox, outer.sourceID, outer.sourceName, -1
	}
	return false, false, nil, "", "", -1
}

func extractNodeLeafFGs(n *resolve.RNode) ([]bgSample, bool) {
	fillV, _ := n.P.Get("fill")
	fills := svg.Fills(fillV)
	if len(fills) == 0 {
		return nil, false
	}
	op, hasOp := n.F("opacity")
	if !hasOp {
		op = 1
	}
	if op <= 0 {
		return nil, false
	}

	var cur []bgSample
	for _, fv := range fills {
		if m, _ := jsonv.Str(jsonv.Get(fv, "blendMode")); svg.BlendMode(m) != "" {
			return nil, false
		}
		if c, ok := svg.Flat(fv); ok {
			if c[3] <= 0 {
				continue
			}
			if len(cur) == 0 || c[3] >= 0.999 {
				cur = []bgSample{{rgba: c}}
			} else {
				for i := range cur {
					cur[i].rgba = CompositeOver(c, cur[i].rgba)
				}
			}
			continue
		}
		obj := jsonv.Obj(fv)
		if obj == nil {
			continue
		}
		if strings.EqualFold(jsonv.StrOr(jsonv.Get(obj, "type")), "gradient") {
			stops := parseGradientStops(obj)
			var next []bgSample
			for _, st := range stops {
				if st[3] <= 0 {
					continue
				}
				if len(cur) == 0 {
					next = append(next, bgSample{rgba: st})
				} else {
					for _, p := range cur {
						next = append(next, bgSample{rgba: CompositeOver(st, p.rgba)})
					}
				}
			}
			if len(next) > 0 {
				cur = compactBgSamples(next, 12)
			}
			continue
		}
		return nil, false
	}
	if len(cur) == 0 {
		return nil, false
	}
	if op < 1 {
		for i := range cur {
			cur[i].rgba[3] *= op
		}
	}
	return cur, true
}

// ── Paired Sample Evaluation & Compaction ───────────────────────────────────

type fgBgPair struct {
	leafFG    [3]float64
	leafAlpha float64
	effFG     [3]float64
	effBG     [3]float64
	outerBG   [3]float64
	isoStack  []isoLayer
	ratio     float64
}

func compactPairs(pairs []fgBgPair, maxN int) []fgBgPair {
	if len(pairs) <= maxN {
		return pairs
	}
	sorted := slices.Clone(pairs)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].ratio != sorted[j].ratio {
			return sorted[i].ratio < sorted[j].ratio
		}
		return RelativeLuminance(sorted[i].effBG) < RelativeLuminance(sorted[j].effBG)
	})
	picked := map[int]bool{0: true, len(sorted) - 1: true}
	minBGI, maxBGI := 0, 0
	minFGI, maxFGI := 0, 0
	for i := range sorted {
		lbg := RelativeLuminance(sorted[i].effBG)
		lfg := RelativeLuminance(sorted[i].effFG)
		if lbg < RelativeLuminance(sorted[minBGI].effBG) {
			minBGI = i
		}
		if lbg > RelativeLuminance(sorted[maxBGI].effBG) {
			maxBGI = i
		}
		if lfg < RelativeLuminance(sorted[minFGI].effFG) {
			minFGI = i
		}
		if lfg > RelativeLuminance(sorted[maxFGI].effFG) {
			maxFGI = i
		}
	}
	for _, idx := range []int{minBGI, maxBGI, minFGI, maxFGI} {
		picked[idx] = true
	}
	var out []fgBgPair
	for i := range sorted {
		if picked[i] {
			out = append(out, sorted[i])
		}
	}
	if len(out) < maxN {
		step := max(1, len(sorted)/(maxN-len(out)+1))
		for i := 0; i < len(sorted) && len(out) < maxN; i += step {
			if !picked[i] {
				picked[i] = true
				out = append(out, sorted[i])
			}
		}
		for i := 0; i < len(sorted) && len(out) < maxN; i++ {
			if !picked[i] {
				out = append(out, sorted[i])
			}
		}
	}
	return out
}

func buildFgBgPairs(leafFGs []bgSample, iso []isoLayer, outer bgLayer) []fgBgPair {
	if len(leafFGs) == 0 || len(outer.samples) == 0 {
		return nil
	}
	isoVariants := expandIsoLayers(iso)
	var pairs []fgBgPair
	for _, fg := range leafFGs {
		fgRGB := [3]float64{fg.rgba[0], fg.rgba[1], fg.rgba[2]}
		for _, bg := range outer.samples {
			if bg.rgba[3] < 0.999 {
				continue
			}
			outerRGB := [3]float64{bg.rgba[0], bg.rgba[1], bg.rgba[2]}
			for _, iv := range isoVariants {
				effFG, effBG := compositeThroughIso(fgRGB, fg.rgba[3], iv, outerRGB)
				pairs = append(pairs, fgBgPair{
					leafFG:    fgRGB,
					leafAlpha: fg.rgba[3],
					effFG:     effFG,
					effBG:     effBG,
					outerBG:   outerRGB,
					isoStack:  iv,
					ratio:     ContrastRatio(effFG, effBG),
				})
			}
		}
	}
	return compactPairs(pairs, 12)
}

// ── Audit Context & Tree Traversal ──────────────────────────────────────────

type auditCtx struct {
	screenID       string
	isMobileScreen bool
	rawMeta        map[string]rawNodeMeta
	flatByID       map[string]render.Flat
	screenImg      image.Image
	rasterScale    float64
	viewX, viewY   float64
	findings       []Finding
}

func (c *auditCtx) walkNode(n *resolve.RNode, parent *resolve.RNode, outer bgLayer, iso []isoLayer, inDisabledAnc bool, parentIsControl bool) {
	if n == nil {
		return
	}
	if fl, ok := c.flatByID[n.ID]; ok && fl.Faded {
		return
	}
	op, hasOp := n.F("opacity")
	if !hasOp {
		op = 1
	}
	if op <= 0 {
		return
	}

	disabled := inDisabledAnc || isDisabledNode(n)
	meta := c.rawMeta[n.ID]

	// Run node-level checks BEFORE pushing n's own fills into child backdrop.
	isControl := !disabled && isInteractiveControl(n)
	if !disabled {
		c.checkNode(n, parent, outer, iso, meta, isControl, parentIsControl)
	}

	if len(n.Kids) == 0 {
		return
	}

	// Propagate n's own opacity & fills into children's backdrop.
	var childOuter bgLayer
	var childIso []isoLayer
	if op < 1 {
		childOuter = outer
		layerUnder := applyNodeFillsToBg(bgLayer{}, n, meta)
		childIso = append(slices.Clone(iso), isoLayer{opacity: op, under: layerUnder})
	} else {
		childOuter = applyNodeFillsToBg(outer, n, meta)
		if len(iso) > 0 {
			childIso = slices.Clone(iso)
			last := &childIso[len(childIso)-1]
			last.under = applyNodeFillsToBg(last.under, n, meta)
			childOuter = outer
		}
	}

	few := len(n.Kids) <= 200

	for i, k := range n.Kids {
		if fl, ok := c.flatByID[k.ID]; ok && fl.Faded {
			continue
		}
		kBox := svg.Rect{X: k.X, Y: k.Y, W: k.W, H: k.H}
		kOuter := childOuter.clone()
		var kIso []isoLayer
		if len(childIso) > 0 {
			kIso = make([]isoLayer, len(childIso))
			for idx, l := range childIso {
				kIso[idx] = isoLayer{opacity: l.opacity, under: l.under.clone()}
			}
		}
		if few && k.W > 0 && k.H > 0 {
			for j := 0; j < i; j++ {
				sib := n.Kids[j]
				if fl, ok := c.flatByID[sib.ID]; ok && fl.Faded {
					continue
				}
				if len(kIso) > 0 {
					last := &kIso[len(kIso)-1]
					last.under = compositeSiblingUnder(sib, kBox, last.under, c.rawMeta)
				} else {
					kOuter = compositeSiblingUnder(sib, kBox, kOuter, c.rawMeta)
				}
			}
		}
		c.walkNode(k, n, kOuter, kIso, disabled, isControl)
	}
}

func (c *auditCtx) checkNode(n *resolve.RNode, parent *resolve.RNode, outer bgLayer, iso []isoLayer, meta rawNodeMeta, isControl, parentIsControl bool) {
	if n.W <= 0 || n.H <= 0 {
		return
	}
	outer, iso = resolvePartialsForBox(outer, iso, svg.Rect{X: n.X, Y: n.Y, W: n.W, H: n.H})
	if n.Type == "text" {
		c.checkTextNode(n, parent, outer, iso, meta)
		return
	}
	if n.Type == "icon" {
		c.checkIconNode(n, outer, iso, meta, isControl && !parentIsControl)
		return
	}
	if isFocusRing(n) {
		c.checkFocusRing(n, outer, iso, meta)
		return
	}
	if isControl && !parentIsControl {
		c.checkInteractiveControl(n, parent, outer, iso, meta)
	}
}

func (c *auditCtx) checkTextNode(n *resolve.RNode, parent *resolve.RNode, outer bgLayer, iso []isoLayer, meta rawNodeMeta) {
	content, _ := n.S("content")
	if strings.TrimSpace(content) == "" {
		return
	}
	st := layout.StyleOf(n)
	c.checkTypography(n, parent, st, content, meta)

	if isDecorativeOrLogo(n.Name()) {
		return
	}
	leafFGs, ok := extractNodeLeafFGs(n)
	if !ok || len(leafFGs) == 0 {
		return
	}
	need := NeedRatio(st.Size, st.Weight)

	// Determine if text sits over a raster/image/gradient backdrop.
	textBox := svg.Rect{X: n.X, Y: n.Y, W: n.W, H: n.H}
	hasRaster, hasGrad, sourceBox, srcID, srcName, isoIdx := effectiveSourceInfo(iso, outer, textBox)
	var siblingBoxes []svg.Rect
	if parent != nil && len(parent.Kids) <= 200 {
		for _, sib := range parent.Kids {
			if sib.ID == n.ID {
				continue
			}
			siblingBoxes = append(siblingBoxes, svg.Rect{X: sib.X, Y: sib.Y, W: sib.W, H: sib.H})
		}
	}

	// 1. Raster backdrop sampling when screenImg + sourceBox (image or gradient) are present.
	if (hasRaster || hasGrad) && sourceBox != nil && c.screenImg != nil && c.rasterScale > 0 {
		q05, q95, sampled := sampleTextBackdropRaster(
			c.screenImg, c.rasterScale, c.viewX, c.viewY,
			svg.Rect{X: n.X, Y: n.Y, W: n.W, H: n.H}, *sourceBox, siblingBoxes,
		)
		if sampled {
			c.evalRasterScrim(n, meta, leafFGs, iso, outer, isoIdx, q05, q95, need, srcName, srcID)
			return
		}
	}

	// 2. If text sits over an image/shader without raster available, check whether any scrim layer guarantees >= need;
	// if not, emit static scrim reminder unless solid colors already tell the story.
	if hasRaster && c.screenImg == nil {
		if !scrimProvenSufficient(leafFGs, iso, outer, isoIdx, need) {
			fg := leafFGs[0].rgba
			fgRGB := [3]float64{fg[0], fg[1], fg[2]}
			worstBg := [3]float64{1, 1, 1}
			if RelativeLuminance(fgRGB) < 0.35 {
				worstBg = [3]float64{0, 0, 0}
			}
			scrimHex, scrimOp, scrimOK := SuggestScrim(fgRGB, fg[3], worstBg, need)
			hint := fmt.Sprintf("add a darkening or lightening scrim behind the text to guarantee %s:1 contrast", formatNeed(need))
			if scrimOK {
				hint = fmt.Sprintf("add a %s scrim (opacity %.2f+) behind the text or outline it to guarantee %s:1 contrast", scrimHex, scrimOp, formatNeed(need))
			}
			c.findings = append(c.findings, Finding{
				Class:         ClassGradientScrim,
				ScreenID:      c.screenID,
				NodeID:        n.ID,
				NodeIDs:       []string{n.ID},
				RequiredRatio: need,
				ThemeKey:      meta.themeKey,
				Message: fmt.Sprintf("text %q (%s) sits over image/textured fill %q (%s); %s",
					n.Name(), n.ID, srcName, srcID, hint),
			})
			return
		}
	}

	// 3. Static paired evaluation across solid fills and gradient stops.
	pairs := buildFgBgPairs(leafFGs, iso, outer)
	if len(pairs) == 0 {
		return
	}
	worst := pairs[0]
	for _, p := range pairs[1:] {
		if p.ratio < worst.ratio {
			worst = p
		}
	}

	bgVar := outer.sourceVar
	if len(iso) > 0 {
		bgVar = ""
		for i := len(iso) - 1; i >= 0; i-- {
			if iso[i].under.allOpaque() {
				bgVar = iso[i].under.sourceVar
				break
			}
		}
		if bgVar == "" {
			bgVar = outer.sourceVar
		}
	}
	bgLabel := formatBgLabel(worst.effBG, bgVar)
	fVar, fScope := meta.fillVar, meta.fillVarScope
	if fScope != "" {
		fVar = ""
	}
	reqDeltaL := DarkHeadroomRequired(worst.effFG, worst.effBG, need)

	if worst.ratio < need {
		evalFn := func(cand [3]float64) ([3]float64, [3]float64) {
			return compositeThroughIso(cand, worst.leafAlpha, worst.isoStack, worst.outerBG)
		}
		sugHex, sugOK := SuggestCompliantHexWithEval(worst.leafFG, need, reqDeltaL, evalFn)
		if sugOK {
			if sugRGBA, ok := ParseHex(sugHex); ok {
				cand := [3]float64{sugRGBA[0], sugRGBA[1], sugRGBA[2]}
				for _, p := range pairs {
					cFG, cBG := compositeThroughIso(cand, p.leafAlpha, p.isoStack, p.outerBG)
					if ContrastRatio(cFG, cBG) < need {
						sugOK = false
						sugHex = ""
						break
					}
				}
			}
		}
		if hasGrad {
			scrimHex, scrimOp, scrimOK := SuggestScrimWithEval(need, func(scrimRGB [3]float64, op float64) ([3]float64, [3]float64) {
				scrimmed := CompositeOverOpaque([4]float64{scrimRGB[0], scrimRGB[1], scrimRGB[2], op}, worst.effBG)
				fgOut := CompositeOverOpaque([4]float64{worst.leafFG[0], worst.leafFG[1], worst.leafFG[2], worst.leafAlpha}, scrimmed)
				return fgOut, scrimmed
			})
			fix := ""
			if sugOK {
				fix = fmt.Sprintf("change text to %s", sugHex)
			}
			if scrimOK {
				if fix != "" {
					fix += " or "
				}
				fix += fmt.Sprintf("add a %s scrim (opacity %.2f+)", scrimHex, scrimOp)
			}
			if fix == "" {
				fix = "add a solid/translucent backdrop scrim or increase text opacity"
			}
			c.findings = append(c.findings, Finding{
				Class:         ClassGradientScrim,
				ScreenID:      c.screenID,
				NodeID:        n.ID,
				NodeIDs:       []string{n.ID},
				BGHex:         FormatHex(worst.effBG),
				ThemeKey:      meta.themeKey,
				MeasuredRatio: worst.ratio,
				RequiredRatio: need,
				SuggestedHex:  sugHex,
				Message: fmt.Sprintf("text %q (%s) over gradient %q (%s) drops to contrast %s:1 at %s (need %s:1); %s",
					n.Name(), n.ID, srcName, srcID, formatRatio(worst.ratio), FormatHex(worst.effBG), formatNeed(need), fix),
			})
			return
		}

		msg := ""
		switch {
		case fVar != "" && sugOK:
			msg = fmt.Sprintf("text %q (%s) using %s: contrast %s:1 against %s is below WCAG AA (%s:1); update %s to %s",
				n.Name(), n.ID, fVar, formatRatio(worst.ratio), bgLabel, formatNeed(need), fVar, sugHex)
		case sugOK:
			msg = fmt.Sprintf("text %q (%s): contrast %s:1 against %s is below WCAG AA (%s:1); change fill to %s",
				n.Name(), n.ID, formatRatio(worst.ratio), bgLabel, formatNeed(need), sugHex)
		default:
			msg = fmt.Sprintf("text %q (%s): contrast %s:1 against %s is below WCAG AA (%s:1); raise opacity or adjust colors",
				n.Name(), n.ID, formatRatio(worst.ratio), bgLabel, formatNeed(need))
		}
		c.findings = append(c.findings, Finding{
			Class:         ClassTextContrast,
			ScreenID:      c.screenID,
			NodeID:        n.ID,
			NodeIDs:       []string{n.ID},
			VarName:       fVar,
			VarScope:      fScope,
			BGVarName:     bgVar,
			BGHex:         FormatHex(worst.effBG),
			ThemeKey:      meta.themeKey,
			MeasuredRatio: worst.ratio,
			RequiredRatio: need,
			SuggestedHex:  sugHex,
			Message:       msg,
		})
		return
	}

	// 4. Perceptual dark-mode lightness headroom check (passes WCAG numerically, but washed out).
	if reqDeltaL > 0 {
		worstDL := worst
		minDL := DeltaLOKLCH(worst.effFG, worst.effBG)
		for _, p := range pairs[1:] {
			if dl := DeltaLOKLCH(p.effFG, p.effBG); dl < minDL {
				minDL = dl
				worstDL = p
			}
		}
		if minDL < reqDeltaL {
			evalFn := func(cand [3]float64) ([3]float64, [3]float64) {
				return compositeThroughIso(cand, worstDL.leafAlpha, worstDL.isoStack, worstDL.outerBG)
			}
			sugHex, sugOK := SuggestCompliantHexWithEval(worstDL.leafFG, need, reqDeltaL, evalFn)
			fix := "brighten text for dark-mode legibility"
			if sugOK {
				if fVar != "" {
					fix = fmt.Sprintf("update %s to %s (ΔL_oklch >= %.2f)", fVar, sugHex, reqDeltaL)
				} else {
					fix = fmt.Sprintf("raise text lightness to %s (ΔL_oklch >= %.2f)", sugHex, reqDeltaL)
				}
			}
			c.findings = append(c.findings, Finding{
				Class:         ClassDarkHeadroom,
				ScreenID:      c.screenID,
				NodeID:        n.ID,
				NodeIDs:       []string{n.ID},
				VarName:       fVar,
				VarScope:      fScope,
				BGVarName:     bgVar,
				BGHex:         FormatHex(worstDL.effBG),
				ThemeKey:      meta.themeKey,
				MeasuredRatio: worstDL.ratio,
				RequiredRatio: need,
				SuggestedHex:  sugHex,
				Message: fmt.Sprintf("text %q (%s) on dark surface %s passes %s:1 numerically but looks washed out (ΔL_oklch %.2f < %.2f); %s",
					n.Name(), n.ID, bgLabel, formatRatio(worstDL.ratio), minDL, reqDeltaL, fix),
			})
		}
	}
}

func (c *auditCtx) evalRasterScrim(
	n *resolve.RNode,
	meta rawNodeMeta,
	leafFGs []bgSample,
	iso []isoLayer,
	outer bgLayer,
	isoIdx int,
	q05, q95 [3]float64,
	need float64,
	srcName, srcID string,
) {
	fg := leafFGs[0].rgba
	fgRGB, fgAlpha := [3]float64{fg[0], fg[1], fg[2]}, fg[3]

	hasOpaqueOuter := !outer.hasImage && !outer.hasGrad && !outer.hasShader &&
		len(outer.samples) == 1 && outer.samples[0].rgba[3] >= 0.999
	var opaqueOuter [3]float64
	if hasOpaqueOuter {
		opaqueOuter = [3]float64{outer.samples[0].rgba[0], outer.samples[0].rgba[1], outer.samples[0].rgba[2]}
	}
	ivBase := expandIsoLayers(iso)[0]
	prodOp := fgAlpha
	for _, l := range ivBase {
		prodOp *= l.opacity
	}
	canRecoverSingleIso := len(iso) == 1 && len(ivBase) == 1 && ivBase[0].opacity > 0.01 && len(iso[0].under.samples) <= 1

	evalPair := func(candFG [3]float64, px [3]float64, scrimRGB *[3]float64, scrimOp float64) ([3]float64, [3]float64) {
		if len(ivBase) == 0 {
			bg := px
			if scrimRGB != nil && scrimOp > 0 {
				bg = CompositeOverOpaque([4]float64{scrimRGB[0], scrimRGB[1], scrimRGB[2], scrimOp}, bg)
			}
			return CompositeOverOpaque([4]float64{candFG[0], candFG[1], candFG[2], fgAlpha}, bg), bg
		}
		if canRecoverSingleIso {
			layer := ivBase[0]
			p := layer.opacity
			if isoIdx == 0 && hasOpaqueOuter {
				inv := [3]float64{
					clamp01((px[0] - opaqueOuter[0]*(1-p)) / p),
					clamp01((px[1] - opaqueOuter[1]*(1-p)) / p),
					clamp01((px[2] - opaqueOuter[2]*(1-p)) / p),
				}
				underRGB := inv
				if scrimRGB != nil && scrimOp > 0 {
					underRGB = CompositeOverOpaque([4]float64{scrimRGB[0], scrimRGB[1], scrimRGB[2], scrimOp}, underRGB)
				}
				iv := []isoLayer{{
					opacity: p,
					under:   bgLayer{samples: []bgSample{{rgba: [4]float64{underRGB[0], underRGB[1], underRGB[2], 1}}}},
				}}
				return compositeThroughIso(candFG, fgAlpha, iv, opaqueOuter)
			}
			if isoIdx < 0 {
				var u [4]float64
				if len(layer.under.samples) > 0 {
					u = layer.under.samples[0].rgba
				}
				aU := clamp01(p * u[3])
				if aU < 0.99 {
					den := 1 - aU
					recOuter := [3]float64{
						clamp01((px[0] - aU*u[0]) / den),
						clamp01((px[1] - aU*u[1]) / den),
						clamp01((px[2] - aU*u[2]) / den),
					}
					under := layer.under.clone()
					if scrimRGB != nil && scrimOp > 0 {
						sc := [4]float64{scrimRGB[0], scrimRGB[1], scrimRGB[2], scrimOp}
						if len(under.samples) > 0 {
							under.samples = []bgSample{{rgba: CompositeOver(sc, under.samples[0].rgba)}}
						} else {
							under.samples = []bgSample{{rgba: sc}}
						}
					}
					iv := []isoLayer{{opacity: p, under: under}}
					return compositeThroughIso(candFG, fgAlpha, iv, recOuter)
				}
			}
		}
		bg := px
		if scrimRGB != nil && scrimOp > 0 {
			scrimmed := CompositeOverOpaque([4]float64{scrimRGB[0], scrimRGB[1], scrimRGB[2], scrimOp}, bg)
			return CompositeOverOpaque([4]float64{candFG[0], candFG[1], candFG[2], prodOp}, scrimmed), scrimmed
		}
		return CompositeOverOpaque([4]float64{candFG[0], candFG[1], candFG[2], prodOp}, bg), bg
	}

	fg05, bg05 := evalPair(fgRGB, q05, nil, 0)
	r05 := ContrastRatio(fg05, bg05)
	fg95, bg95 := evalPair(fgRGB, q95, nil, 0)
	r95 := ContrastRatio(fg95, bg95)

	worstRatio, worstEffBG, worstPx := r05, bg05, q05
	if r95 < r05 {
		worstRatio, worstEffBG, worstPx = r95, bg95, q95
	}
	if worstRatio >= need {
		return
	}

	scrimHex, scrimOp, scrimOK := SuggestScrimWithEval(need, func(scrimRGB [3]float64, op float64) ([3]float64, [3]float64) {
		return evalPair(fgRGB, worstPx, &scrimRGB, op)
	})
	sugHex, sugOK := SuggestCompliantHexWithEval(fgRGB, need, 0, func(cand [3]float64) ([3]float64, [3]float64) {
		return evalPair(cand, worstPx, nil, 0)
	})

	fix := "add a scrim behind the text"
	if scrimOK && sugOK {
		fix = fmt.Sprintf("add a %s scrim (opacity %.2f+) or change text to %s", scrimHex, scrimOp, sugHex)
	} else if scrimOK {
		fix = fmt.Sprintf("add a %s scrim (opacity %.2f+)", scrimHex, scrimOp)
	} else if sugOK {
		fix = fmt.Sprintf("change text to %s", sugHex)
	}

	c.findings = append(c.findings, Finding{
		Class:         ClassGradientScrim,
		ScreenID:      c.screenID,
		NodeID:        n.ID,
		NodeIDs:       []string{n.ID},
		BGHex:         FormatHex(worstEffBG),
		ThemeKey:      meta.themeKey,
		MeasuredRatio: worstRatio,
		RequiredRatio: need,
		SuggestedHex:  sugHex,
		Message: fmt.Sprintf("text %q (%s) over %q (%s) drops to contrast %s:1 against backdrop sample %s (need %s:1); %s",
			n.Name(), n.ID, srcName, srcID, formatRatio(worstRatio), FormatHex(worstEffBG), formatNeed(need), fix),
	})
}

func pairSamePolarityPassing(fgB, bgB, fgW, bgW [3]float64, need float64) bool {
	if ContrastRatio(fgB, bgB) < need || ContrastRatio(fgW, bgW) < need {
		return false
	}
	// If background luminance crosses foreground luminance between black and white, intermediate mid-gray pixels can match fg.
	dB := RelativeLuminance(fgB) - RelativeLuminance(bgB)
	dW := RelativeLuminance(fgW) - RelativeLuminance(bgW)
	return (dB > 0 && dW > 0) || (dB < 0 && dW < 0)
}

func scrimProvenSufficient(leafFGs []bgSample, iso []isoLayer, outer bgLayer, insideIsoIdx int, need float64) bool {
	if len(leafFGs) == 0 || insideIsoIdx >= 0 {
		return false
	}
	fg := leafFGs[0].rgba
	fgRGB := [3]float64{fg[0], fg[1], fg[2]}
	if len(iso) == 0 {
		if outer.sourceBox != nil && len(outer.scrimSamples) > 0 {
			for _, sc := range outer.scrimSamples {
				if sc.rgba[3] <= 0 {
					continue
				}
				bgB := CompositeOverOpaque(sc.rgba, [3]float64{0, 0, 0})
				fgB := CompositeOverOpaque([4]float64{fgRGB[0], fgRGB[1], fgRGB[2], fg[3]}, bgB)
				bgW := CompositeOverOpaque(sc.rgba, [3]float64{1, 1, 1})
				fgW := CompositeOverOpaque([4]float64{fgRGB[0], fgRGB[1], fgRGB[2], fg[3]}, bgW)
				if !pairSamePolarityPassing(fgB, bgB, fgW, bgW, need) {
					return false
				}
			}
			return true
		}
		return false
	}
	combos := expandIsoLayers(iso)
	if len(combos) == 0 {
		return false
	}
	for _, iv := range combos {
		if len(iv) == 0 {
			return false
		}
		hasUnder := false
		for _, l := range iv {
			if len(l.under.samples) > 0 {
				hasUnder = true
				break
			}
		}
		if !hasUnder {
			return false
		}
		fgB, bgB := compositeThroughIso(fgRGB, fg[3], iv, [3]float64{0, 0, 0})
		fgW, bgW := compositeThroughIso(fgRGB, fg[3], iv, [3]float64{1, 1, 1})
		if !pairSamePolarityPassing(fgB, bgB, fgW, bgW, need) {
			return false
		}
	}
	return true
}

func sampleTextBackdropRaster(
	img image.Image,
	scale, viewX, viewY float64,
	textBox, sourceBox svg.Rect,
	siblings []svg.Rect,
) (q05, q95 [3]float64, ok bool) {
	b := img.Bounds()
	if b.Empty() || scale <= 0 {
		return q05, q95, false
	}
	toPx := func(r svg.Rect) image.Rectangle {
		x0 := b.Min.X + int(math.Floor((r.X-viewX)*scale))
		y0 := b.Min.Y + int(math.Floor((r.Y-viewY)*scale))
		x1 := b.Min.X + int(math.Ceil((r.X+r.W-viewX)*scale))
		y1 := b.Min.Y + int(math.Ceil((r.Y+r.H-viewY)*scale))
		return image.Rect(x0, y0, x1, y1).Intersect(b)
	}

	srcPx := toPx(sourceBox)
	txtPx := toPx(textBox)
	if srcPx.Empty() || txtPx.Empty() {
		return q05, q95, false
	}

	pad := max(4, int(math.Ceil(6*scale)))
	expanded := image.Rect(txtPx.Min.X-pad, txtPx.Min.Y-pad, txtPx.Max.X+pad, txtPx.Max.Y+pad).Intersect(srcPx)
	if expanded.Empty() {
		return q05, q95, false
	}

	sibPxs := make([]image.Rectangle, 0, len(siblings))
	for _, s := range siblings {
		if sp := toPx(s); !sp.Empty() {
			sibPxs = append(sibPxs, sp)
		}
	}

	readPixel := func(x, y int) ([3]float64, bool) {
		c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if c.A < 128 {
			return [3]float64{}, false
		}
		return [3]float64{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255}, true
	}

	type lumSample struct {
		rgb [3]float64
		lum float64
	}

	collectRect := func(r image.Rectangle, excludeText, checkSibs bool) []lumSample {
		stepX := max(1, r.Dx()/48)
		stepY := max(1, r.Dy()/48)
		var out []lumSample
		for y := r.Min.Y; y < r.Max.Y; y += stepY {
			for x := r.Min.X; x < r.Max.X; x += stepX {
				pt := image.Point{X: x, Y: y}
				if excludeText && pt.In(txtPx) {
					continue
				}
				if checkSibs {
					inSib := false
					for _, sp := range sibPxs {
						if pt.In(sp) {
							inSib = true
							break
						}
					}
					if inSib {
						continue
					}
				}
				if rgb, valid := readPixel(x, y); valid {
					out = append(out, lumSample{rgb: rgb, lum: RelativeLuminance(rgb)})
				}
			}
		}
		return out
	}

	// Sample the perimeter collar around textBox first so rendered text glyphs never pollute Q05/Q95.
	samples := collectRect(expanded, true, true)
	if len(samples) < 8 {
		samples = collectRect(expanded, true, false)
	}
	if len(samples) < 8 {
		samples = collectRect(txtPx, false, false)
	}
	if len(samples) == 0 {
		return q05, q95, false
	}

	sort.Slice(samples, func(i, j int) bool { return samples[i].lum < samples[j].lum })
	n := len(samples)
	i05 := max(0, min(n-1, int(math.Floor(0.05*float64(n-1)))))
	i95 := max(0, min(n-1, int(math.Ceil(0.95*float64(n-1)))))
	return samples[i05].rgb, samples[i95].rgb, true
}

func (c *auditCtx) checkTypography(n *resolve.RNode, parent *resolve.RNode, st layout.TextStyle, content string, meta rawNodeMeta) {
	if isDecorativeOrLogo(n.Name()) {
		return
	}
	runes := utf8.RuneCountInString(strings.TrimSpace(content))
	words := splitWords(n.Name())
	isMicroBadge := runes <= 20 && (containsAnyWord(words, "badge", "tag", "pill", "eyebrow", "kicker", "timestamp", "time", "date", "meta", "status", "chip", "overline") ||
		strings.ToUpper(content) == content)
	isBodyLike := runes >= 24 || containsAnyWord(words, "body", "paragraph", "copy", "description", "desc", "bio", "summary", "article", "subtitle", "helper", "hint", "error")

	if st.Size < 11 || (st.Size < 12 && (isBodyLike || !isMicroBadge)) {
		c.findings = append(c.findings, Finding{
			Class:    ClassTypographyFloor,
			ScreenID: c.screenID,
			NodeID:   n.ID,
			NodeIDs:  []string{n.ID},
			ThemeKey: meta.themeKey,
			Message: fmt.Sprintf("text %q (%s): font size %spx is below the 12px readable floor; raise fontSize to >= 12px (14px+ for body copy)",
				n.Name(), n.ID, strconv.FormatFloat(st.Size, 'f', -1, 64)),
		})
	}

	if c.isMobileScreen && parent != nil && isTextInput(parent) && st.Size < 16 {
		c.findings = append(c.findings, Finding{
			Class:    ClassTypographyFloor,
			ScreenID: c.screenID,
			NodeID:   n.ID,
			NodeIDs:  []string{n.ID},
			ThemeKey: meta.themeKey,
			Message: fmt.Sprintf("mobile input text %q (%s) at %spx is below 16px (causes mobile browser auto-zoom); set fontSize >= 16",
				n.Name(), n.ID, strconv.FormatFloat(st.Size, 'f', -1, 64)),
		})
	}

	// Cramped line height or fixed-width-height clipping under 1.5x WCAG 1.4.12 text spacing.
	tg, _ := n.S("textGrowth")
	isMultiOrBody := (st.Size < 20 && (runes >= 40 || strings.Contains(content, "\n") || len(n.Lines) >= 2))
	if isMultiOrBody && st.LineHeight > 0 && st.LineHeight < 1.35 {
		c.findings = append(c.findings, Finding{
			Class:    ClassTypographyFloor,
			ScreenID: c.screenID,
			NodeID:   n.ID,
			NodeIDs:  []string{n.ID},
			ThemeKey: meta.themeKey,
			Message: fmt.Sprintf("body text %q (%s) has cramped lineHeight %.2f; set lineHeight >= 1.5 for WCAG 1.4.12 readability",
				n.Name(), n.ID, st.LineHeight),
		})
	}
	if tg == "fixed-width-height" && st.Size > 0 && n.H > 0 {
		estLines := max(1, strings.Count(content, "\n")+1)
		if n.W > 0 {
			charsPerLine := max(1, int(math.Floor(n.W/(st.Size*0.55))))
			wrapLines := int(math.Ceil(float64(runes) / float64(charsPerLine)))
			if wrapLines > estLines {
				estLines = wrapLines
			}
		}
		if len(n.Lines) > estLines {
			estLines = len(n.Lines)
		}
		needH := float64(estLines) * st.Size * 1.5
		if n.H < needH-1 {
			c.findings = append(c.findings, Finding{
				Class:    ClassTypographyFloor,
				ScreenID: c.screenID,
				NodeID:   n.ID,
				NodeIDs:  []string{n.ID},
				ThemeKey: meta.themeKey,
				Message: fmt.Sprintf("fixed-height text %q (%s) at %.0fpx height may clip under 1.5x line-height (needs >= %.0fpx); use textGrowth: \"fixed-width\" or increase height",
					n.Name(), n.ID, n.H, math.Ceil(needH)),
			})
		}
	}
}

func (c *auditCtx) checkIconNode(n *resolve.RNode, outer bgLayer, iso []isoLayer, meta rawNodeMeta, isStandaloneTarget bool) {
	if isDecorativeOrLogo(n.Name()) {
		return
	}
	if isStandaloneTarget {
		c.checkTargetSize(n, meta)
	}
	leafFGs, ok := extractNodeLeafFGs(n)
	if !ok || len(leafFGs) == 0 {
		return
	}
	pairs := buildFgBgPairs(leafFGs, iso, outer)
	if len(pairs) == 0 {
		return
	}
	worst := pairs[0]
	for _, p := range pairs[1:] {
		if p.ratio < worst.ratio {
			worst = p
		}
	}
	const need = 3.0
	if worst.ratio >= need {
		return
	}
	evalFn := func(cand [3]float64) ([3]float64, [3]float64) {
		return compositeThroughIso(cand, worst.leafAlpha, worst.isoStack, worst.outerBG)
	}
	sugHex, sugOK := SuggestCompliantHexWithEval(worst.leafFG, need, 0, evalFn)
	fVar, fScope := meta.fillVar, meta.fillVarScope
	if fScope != "" {
		fVar = ""
	}
	bgLabel := formatBgLabel(worst.effBG, outer.sourceVar)
	msg := fmt.Sprintf("icon %q (%s): contrast %s:1 against %s is below WCAG SC 1.4.11 (3:1)",
		n.Name(), n.ID, formatRatio(worst.ratio), bgLabel)
	if sugOK {
		msg += "; change fill to " + sugHex
	}
	c.findings = append(c.findings, Finding{
		Class:         ClassNonTextContrast,
		ScreenID:      c.screenID,
		NodeID:        n.ID,
		NodeIDs:       []string{n.ID},
		VarName:       fVar,
		VarScope:      fScope,
		BGVarName:     outer.sourceVar,
		BGHex:         FormatHex(worst.effBG),
		ThemeKey:      meta.themeKey,
		MeasuredRatio: worst.ratio,
		RequiredRatio: need,
		SuggestedHex:  sugHex,
		Message:       msg,
	})
}

func (c *auditCtx) checkFocusRing(n *resolve.RNode, outer bgLayer, iso []isoLayer, meta rawNodeMeta) {
	if !hasVisibleStroke(n) {
		return
	}
	c.checkStrokeContrast(n, "focus ring", outer, iso, meta, 3.0)
}

func (c *auditCtx) checkInteractiveControl(n *resolve.RNode, parent *resolve.RNode, outer bgLayer, iso []isoLayer, meta rawNodeMeta) {
	_ = parent
	c.checkTargetSize(n, meta)

	isInput := isTextInput(n)
	isToggle := isCheckRadioToggle(n)

	if isInput && meta.fixedHeight {
		minH := 36.0
		if c.isMobileScreen {
			minH = 44.0
		}
		if n.H < minH {
			c.findings = append(c.findings, Finding{
				Class:    ClassInputAnatomy,
				ScreenID: c.screenID,
				NodeID:   n.ID,
				NodeIDs:  []string{n.ID},
				ThemeKey: meta.themeKey,
				Message: fmt.Sprintf("input %q (%s) fixed height %.0fpx is cramped (needs >= %.0fpx for comfortable 1.5x text & touch clearance)",
					n.Name(), n.ID, n.H, minH),
			})
		}
	}

	// SC 1.4.11: Do NOT require borders on controls identified by visible text or contrasting fills.
	hasText := hasVisibleTextChild(n)
	hasFillContrast := hasContrastingFill(n, outer, iso, 3.0)
	hasStroke := hasVisibleStroke(n)

	if isInput || isToggle {
		if hasFillContrast {
			return
		}
		if !hasStroke {
			kind := "input"
			if isToggle {
				kind = "toggle/checkbox"
			}
			c.findings = append(c.findings, Finding{
				Class:         ClassNonTextContrast,
				ScreenID:      c.screenID,
				NodeID:        n.ID,
				NodeIDs:       []string{n.ID},
				ThemeKey:      meta.themeKey,
				RequiredRatio: 3.0,
				Message: fmt.Sprintf("%s %q (%s) lacks a contrasting fill or visible >= 3:1 boundary stroke (WCAG SC 1.4.11)",
					kind, n.Name(), n.ID),
			})
			return
		}
		kind := "input border"
		if isToggle {
			kind = "control border"
		}
		c.checkStrokeContrast(n, kind, outer, iso, meta, 3.0)
		return
	}

	// Regular buttons/tabs/CTAs with visible text or contrasting fill are exempt from border requirements.
	if hasText || hasFillContrast {
		return
	}
	if hasStroke {
		c.checkStrokeContrast(n, "control border", outer, iso, meta, 3.0)
	}
}

func (c *auditCtx) checkTargetSize(n *resolve.RNode, meta rawNodeMeta) {
	if n.W < 24 || n.H < 24 {
		c.findings = append(c.findings, Finding{
			Class:    ClassTargetSize,
			ScreenID: c.screenID,
			NodeID:   n.ID,
			NodeIDs:  []string{n.ID},
			ThemeKey: meta.themeKey,
			Message: fmt.Sprintf("interactive target %q (%s) is %.0f×%.0fpx, below WCAG 2.2 SC 2.5.8 24×24px minimum",
				n.Name(), n.ID, n.W, n.H),
		})
		return
	}
	if c.isMobileScreen && (n.W < 44 || n.H < 44) {
		c.findings = append(c.findings, Finding{
			Class:    ClassTargetSize,
			ScreenID: c.screenID,
			NodeID:   n.ID,
			NodeIDs:  []string{n.ID},
			ThemeKey: meta.themeKey,
			Message: fmt.Sprintf("mobile touch target %q (%s) is %.0f×%.0fpx, below 44×44px mobile touch minimum",
				n.Name(), n.ID, n.W, n.H),
		})
	}
}

func (c *auditCtx) checkStrokeContrast(n *resolve.RNode, role string, outer bgLayer, iso []isoLayer, meta rawNodeMeta, need float64) {
	strokeFGs := extractNodeStrokeFGs(n)
	if len(strokeFGs) == 0 {
		return
	}
	pairs := buildFgBgPairs(strokeFGs, iso, outer)
	if len(pairs) == 0 {
		return
	}
	worst := pairs[0]
	for _, p := range pairs[1:] {
		if p.ratio < worst.ratio {
			worst = p
		}
	}
	if worst.ratio >= need {
		return
	}
	evalFn := func(cand [3]float64) ([3]float64, [3]float64) {
		return compositeThroughIso(cand, worst.leafAlpha, worst.isoStack, worst.outerBG)
	}
	sugHex, sugOK := SuggestCompliantHexWithEval(worst.leafFG, need, 0, evalFn)
	sVar, sScope := meta.strokeVar, meta.strokeVarScope
	if sScope != "" {
		sVar = ""
	}
	bgLabel := formatBgLabel(worst.effBG, outer.sourceVar)
	msg := fmt.Sprintf("%s %q (%s): stroke contrast %s:1 against %s is below WCAG SC 1.4.11 (%s:1)",
		role, n.Name(), n.ID, formatRatio(worst.ratio), bgLabel, formatNeed(need))
	if sugOK {
		msg += "; change stroke to " + sugHex
	}
	c.findings = append(c.findings, Finding{
		Class:         ClassNonTextContrast,
		ScreenID:      c.screenID,
		NodeID:        n.ID,
		NodeIDs:       []string{n.ID},
		VarName:       sVar,
		VarScope:      sScope,
		BGVarName:     outer.sourceVar,
		BGHex:         FormatHex(worst.effBG),
		ThemeKey:      meta.themeKey,
		MeasuredRatio: worst.ratio,
		RequiredRatio: need,
		SuggestedHex:  sugHex,
		Message:       msg,
	})
}

func extractNodeStrokeFGs(n *resolve.RNode) []bgSample {
	sv, _ := n.P.Get("stroke")
	fills := svg.Fills(sv)
	if len(fills) == 0 {
		return nil
	}
	op, hasOp := n.F("opacity")
	if !hasOp {
		op = 1
	}
	if op <= 0 {
		return nil
	}
	var cur []bgSample
	for _, fv := range fills {
		if c, ok := svg.Flat(fv); ok {
			if c[3] <= 0 {
				continue
			}
			if len(cur) == 0 || c[3] >= 0.999 {
				cur = []bgSample{{rgba: c}}
			} else {
				for i := range cur {
					cur[i].rgba = CompositeOver(c, cur[i].rgba)
				}
			}
			continue
		}
		if obj := jsonv.Obj(fv); obj != nil && strings.EqualFold(jsonv.StrOr(jsonv.Get(obj, "type")), "gradient") {
			for _, st := range parseGradientStops(obj) {
				if st[3] > 0 {
					cur = append(cur, bgSample{rgba: st})
				}
			}
		}
	}
	if op < 1 {
		for i := range cur {
			cur[i].rgba[3] *= op
		}
	}
	return compactBgSamples(cur, 12)
}

func hasContrastingFill(n *resolve.RNode, outer bgLayer, iso []isoLayer, need float64) bool {
	leafFGs, ok := extractNodeLeafFGs(n)
	if !ok || len(leafFGs) == 0 {
		return false
	}
	pairs := buildFgBgPairs(leafFGs, iso, outer)
	if len(pairs) == 0 {
		return false
	}
	worst := pairs[0].ratio
	for _, p := range pairs[1:] {
		if p.ratio < worst {
			worst = p.ratio
		}
	}
	return worst >= need
}

func hasVisibleTextChild(n *resolve.RNode) bool {
	for _, k := range n.Kids {
		if k.Type == "text" {
			if s, ok := k.S("content"); ok && strings.TrimSpace(s) != "" {
				if fgs, has := extractNodeLeafFGs(k); has && len(fgs) > 0 {
					return true
				}
			}
		}
		if hasVisibleTextChild(k) {
			return true
		}
	}
	return false
}

func hasVisibleStroke(n *resolve.RNode) bool {
	if op, ok := n.F("opacity"); ok && op <= 0 {
		return false
	}
	swV, hasSW := n.P.Get("strokeWidth")
	if !hasSW {
		return false
	}
	widthOK := false
	if o, isObj := swV.(*jsonv.Object); isObj {
		o.Each(func(_ string, v jsonv.Value) {
			if w, ok := resolve.Num(v); ok && w > 0 {
				widthOK = true
			}
		})
	} else if w, ok := resolve.Num(swV); ok && w > 0 {
		widthOK = true
	}
	if !widthOK {
		return false
	}
	sv, _ := n.P.Get("stroke")
	for _, fv := range svg.Fills(sv) {
		switch x := fv.(type) {
		case string:
			if _, a, ok := svg.Color(x); ok && a > 0 {
				return true
			}
		case *jsonv.Object:
			pOp := 1.0
			if v, ok := resolve.Num(jsonv.Get(x, "opacity")); ok {
				pOp = v
			}
			if pOp <= 0 {
				continue
			}
			ty := strings.ToLower(strings.TrimSpace(jsonv.StrOr(jsonv.Get(x, "type"))))
			switch ty {
			case "", "color", "solid":
				cs, _ := jsonv.Str(jsonv.Get(x, "color"))
				if _, a, ok := svg.Color(cs); ok && a*pOp > 0 {
					return true
				}
			case "gradient":
				for _, st := range parseGradientStops(x) {
					if st[3]*pOp > 0 {
						return true
					}
				}
			default:
				return true
			}
		}
	}
	return false
}

// ── Control & Exemption Classification ──────────────────────────────────────

func splitWords(name string) []string {
	var words []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			words = append(words, strings.ToLower(cur.String()))
			cur.Reset()
		}
	}
	runes := []rune(strings.TrimSpace(name))
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || (unicode.IsUpper(prev) && nextLower) {
				flush()
			}
		}
		cur.WriteRune(r)
	}
	flush()
	return words
}

func containsAnyWord(words []string, targets ...string) bool {
	for _, w := range words {
		for _, t := range targets {
			if w == t {
				return true
			}
		}
	}
	return false
}

func strippedLastWord(words []string) string {
	for i := len(words) - 1; i >= 0; i-- {
		w := words[i]
		isDigits := true
		for _, r := range w {
			if !unicode.IsDigit(r) {
				isDigits = false
				break
			}
		}
		if isDigits && i > 0 {
			continue
		}
		return w
	}
	return ""
}

func hasContainerOrPluralExclusion(words []string) bool {
	if len(words) == 0 {
		return true
	}
	if containsAnyWord(words,
		"buttons", "inputs", "fields", "toggles", "switches", "checkboxes", "radios",
		"tabs", "chips", "links", "actions", "controls", "icons", "items", "cards",
	) {
		return true
	}
	last := strippedLastWord(words)
	switch last {
	case "", "group", "row", "col", "column", "stack", "grid", "list", "container",
		"wrapper", "holder", "section", "region", "area", "panel", "shell", "layout",
		"sheet", "screen", "page", "view", "modal", "dialog", "drawer", "card",
		"sidebar", "navbar", "topbar", "header", "footer", "hero", "banner",
		"background", "bg", "surface", "divider", "separator", "bar", "label",
		"caption", "title", "heading", "subtitle", "text", "badge", "tag", "pill",
		"ring", "outline", "indicator", "halo", "icon", "avatar", "image", "photo",
		"track", "thumb", "knob", "dot", "handle":
		return true
	}
	return false
}

func isInteractiveControl(n *resolve.RNode) bool {
	if n == nil || n.Type == "text" || n.Type == "line" {
		return false
	}
	words := splitWords(n.Name())
	if hasContainerOrPluralExclusion(words) {
		return false
	}
	return containsAnyWord(words,
		"button", "btn", "cta", "toggle", "switch", "checkbox", "radio", "tab",
		"menuitem", "fab", "input", "textfield", "textarea", "searchbox",
		"searchfield", "combobox", "select", "dropdown", "picker", "slider",
		"stepper", "field",
	)
}

func isTextInput(n *resolve.RNode) bool {
	if n == nil || n.Type == "text" || n.Type == "icon" || n.Type == "line" {
		return false
	}
	words := splitWords(n.Name())
	if hasContainerOrPluralExclusion(words) {
		return false
	}
	return containsAnyWord(words, "input", "textfield", "textarea", "searchbox", "searchfield", "combobox", "select", "dropdown", "field")
}

func isCheckRadioToggle(n *resolve.RNode) bool {
	if n == nil || n.Type == "text" || n.Type == "line" {
		return false
	}
	words := splitWords(n.Name())
	if hasContainerOrPluralExclusion(words) {
		return false
	}
	return containsAnyWord(words, "checkbox", "radio", "toggle", "switch")
}

func isFocusRing(n *resolve.RNode) bool {
	if n == nil || !hasVisibleStroke(n) {
		return false
	}
	words := splitWords(n.Name())
	if containsAnyWord(words, "focusring") {
		return true
	}
	return containsAnyWord(words, "focus") && containsAnyWord(words, "ring", "outline", "indicator", "halo", "border")
}

func isDisabledNode(n *resolve.RNode) bool {
	if n == nil {
		return false
	}
	if n.B("disabled") {
		return true
	}
	if meta := jsonv.Obj(jsonv.Get(n.P, "metadata")); meta != nil && jsonv.IsTrue(jsonv.Get(meta, "disabled")) {
		return true
	}
	return containsAnyWord(splitWords(n.Name()), "disabled", "inactive")
}

func isDecorativeOrLogo(name string) bool {
	return containsAnyWord(splitWords(name), "logo", "wordmark", "brandmark", "decorative", "decoration", "watermark")
}

// ── Variable Clustering & Formatting ────────────────────────────────────────

func clusterFindings(in []Finding) []Finding {
	if len(in) <= 1 {
		return in
	}
	type clusterKey struct {
		class    Class
		varName  string
		bgHex    string
		themeKey string
	}
	var order []Finding
	groupIdx := map[clusterKey]int{}

	for _, f := range in {
		if f.VarName == "" || f.VarScope != "" || (f.Class != ClassTextContrast && f.Class != ClassDarkHeadroom && f.Class != ClassNonTextContrast) {
			order = append(order, f)
			continue
		}
		k := clusterKey{class: f.Class, varName: f.VarName, bgHex: f.BGHex, themeKey: f.ThemeKey}
		idx, ok := groupIdx[k]
		if !ok {
			cp := f
			cp.NodeIDs = slices.Clone(f.NodeIDs)
			groupIdx[k] = len(order)
			order = append(order, cp)
			continue
		}
		existing := &order[idx]
		for _, id := range f.NodeIDs {
			if !slices.Contains(existing.NodeIDs, id) {
				existing.NodeIDs = append(existing.NodeIDs, id)
			}
		}
		if f.MeasuredRatio < existing.MeasuredRatio {
			existing.MeasuredRatio = f.MeasuredRatio
			if f.SuggestedHex != "" {
				existing.SuggestedHex = f.SuggestedHex
			}
		}
		if f.RequiredRatio > existing.RequiredRatio {
			existing.RequiredRatio = f.RequiredRatio
			if f.SuggestedHex != "" {
				existing.SuggestedHex = f.SuggestedHex
			}
		}
	}

	for _, idx := range groupIdx {
		grp := &order[idx]
		if len(grp.NodeIDs) <= 1 {
			continue
		}
		bgDesc := grp.BGHex
		if grp.BGVarName != "" {
			bgDesc = fmt.Sprintf("%s (%s)", grp.BGVarName, grp.BGHex)
		}
		themeTag := ""
		if grp.ThemeKey != "" {
			themeTag = " [" + grp.ThemeKey + "]"
		}
		sampleIDs := grp.NodeIDs
		suffix := ""
		if len(sampleIDs) > 4 {
			sampleIDs = sampleIDs[:4]
			suffix = ", ..."
		}
		idList := strings.Join(sampleIDs, ", ") + suffix

		switch grp.Class {
		case ClassDarkHeadroom:
			fix := "brighten " + grp.VarName + " for dark-mode legibility"
			if grp.SuggestedHex != "" {
				fix = fmt.Sprintf("update %s to %s (ΔL_oklch >= %.2f)", grp.VarName, grp.SuggestedHex, DarkHeadroomMinDeltaL)
			}
			grp.Message = fmt.Sprintf("variable %s across %d nodes (%s)%s on dark %s passes %s:1 numerically but looks washed out; %s",
				grp.VarName, len(grp.NodeIDs), idList, themeTag, bgDesc, formatRatio(grp.MeasuredRatio), fix)
		default:
			fix := "adjust " + grp.VarName
			if grp.SuggestedHex != "" {
				fix = fmt.Sprintf("update %s to %s", grp.VarName, grp.SuggestedHex)
			}
			grp.Message = fmt.Sprintf("variable %s across %d nodes (%s)%s has contrast %s:1 against %s (need %s:1); %s",
				grp.VarName, len(grp.NodeIDs), idList, themeTag, formatRatio(grp.MeasuredRatio), bgDesc, formatNeed(grp.RequiredRatio), fix)
		}
	}
	return order
}

func formatBgLabel(bg [3]float64, bgVar string) string {
	h := FormatHex(bg)
	if bgVar != "" {
		return fmt.Sprintf("%s (%s)", bgVar, h)
	}
	return h
}

func formatRatio(r float64) string {
	return strconv.FormatFloat(TruncateRatio(r), 'f', 2, 64)
}

func formatNeed(r float64) string {
	return strconv.FormatFloat(r, 'f', -1, 64)
}
