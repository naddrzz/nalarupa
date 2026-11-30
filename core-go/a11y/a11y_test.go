package a11y

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/naddrzz/nalarupa/core-go/doc"
	"github.com/naddrzz/nalarupa/core-go/export"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
	"github.com/naddrzz/nalarupa/core-go/layout"
	"github.com/naddrzz/nalarupa/core-go/render"
	"github.com/naddrzz/nalarupa/core-go/resolve"
	"github.com/naddrzz/nalarupa/core-go/svg"
	"github.com/naddrzz/nalarupa/core-go/text"
)

func buildFlats(t *testing.T, root *jsonv.Object, libs []resolve.Lib) map[string][]render.Flat {
	t.Helper()
	fonts := text.New(t.TempDir())
	fonts.Online = false
	res := resolve.New(root, libs)
	out := map[string][]render.Flat{}
	for _, ch := range jsonv.Items(jsonv.Get(root, "children")) {
		if !jsonv.StrIs(jsonv.Get(ch, "type"), "frame") || jsonv.IsTrue(jsonv.Get(ch, "reusable")) {
			continue
		}
		id := jsonv.StrOr(jsonv.Get(ch, "id"))
		rn := res.Resolve(ch)
		if rn == nil {
			continue
		}
		layout.Layout(rn, fonts)
		var flats []render.Flat
		rn.Visit(func(n *resolve.RNode, depth int) {
			faded := false
			if op, ok := n.F("opacity"); ok && op <= 0 {
				faded = true
			}
			flats = append(flats, render.Flat{
				ID:    n.ID,
				Name:  n.Name(),
				Type:  n.Type,
				X:     n.X,
				Y:     n.Y,
				W:     n.W,
				H:     n.H,
				Depth: depth,
				Clip:  n.Type == "frame" && n.B("clip"),
				Faded: faded,
			})
		}, 0)
		out[id] = flats
	}
	return out
}

func TestWCAGAndOKLCHMath(t *testing.T) {
	if TruncateRatio(4.499) != 4.49 {
		t.Fatalf("expected unrounded floor 4.499 -> 4.49, got %v", TruncateRatio(4.499))
	}
	if NeedRatio(24, 400) != 3.0 || NeedRatio(18.66, 700) != 3.0 || NeedRatio(18, 700) != 4.5 || NeedRatio(16, 400) != 4.5 {
		t.Fatalf("unexpected NeedRatio thresholds")
	}

	// #B56109 on #FFFFFF fails (~4.40:1); SuggestCompliantHex must snap strictly >= 4.5:1.
	fg, _ := ParseHex("#B56109")
	bg, _ := ParseHex("#FFFFFF")
	hex, ok := SuggestCompliantHex([3]float64{fg[0], fg[1], fg[2]}, 1, [3]float64{bg[0], bg[1], bg[2]}, 4.5, 0)
	if !ok {
		t.Fatalf("expected compliant hex for #B56109 on #FFFFFF")
	}
	nf, _ := ParseHex(hex)
	if r := ContrastRatio([3]float64{nf[0], nf[1], nf[2]}, [3]float64{1, 1, 1}); r < 4.5 {
		t.Fatalf("suggested hex %s only achieved %.4f < 4.5", hex, r)
	}

	// Mid-gray #999999 on #777777 cannot reach 4.5:1 going lighter, must fall back darker toward #000000.
	nFG, nBG, nRatio, changed := NormalizePalettePair("#999999", "#777777", 4.5)
	if !changed || nRatio < 4.5 {
		t.Fatalf("expected NormalizePalettePair to fix #999999 on #777777 >= 4.5, got %s on %s (%.2f, changed=%v)", nFG, nBG, nRatio, changed)
	}

	scrimHex, scrimOp, scrimOK := SuggestScrim([3]float64{1, 1, 1}, 1, [3]float64{0.9, 0.9, 0.9}, 4.5)
	if !scrimOK || scrimHex != "#000000" || scrimOp <= 0 || scrimOp > 0.95 {
		t.Fatalf("unexpected scrim suggestion: %s @ %.2f (ok=%v)", scrimHex, scrimOp, scrimOK)
	}
}

func TestTranslucentLayeredTextAndIsoHexSuggestions(t *testing.T) {
	root := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr1", "type": "frame", "name": "Dark Screen",
				"x": 0, "y": 0, "width": 1280, "height": 800, "fill": "#111827", "layout": "vertical", "padding": 32,
				"children": [
					{
						"id": "glass_card", "type": "frame", "name": "Glass Card",
						"width": 400, "height": 160, "opacity": 0.85, "fill": "#1F293780", "padding": 16,
						"children": [
							{"id": "t_translucent", "type": "text", "name": "Sublabel", "content": "Synced 2m ago", "fontSize": 14, "fill": "#9CA3AF", "opacity": 0.7},
							{"id": "t_impossible", "type": "text", "name": "Faint Note", "content": "Too transparent", "fontSize": 14, "fill": "#FFFFFF", "opacity": 0.35},
							{"id": "t_disabled", "type": "text", "name": "Disabled Note", "content": "Unavailable", "fontSize": 14, "fill": "#374151", "enabled": false},
							{"id": "zero_box", "type": "frame", "name": "Empty Box", "width": 0, "height": 0}
						]
					}
				]
			}
		]
	}`).(*jsonv.Object)

	flats := buildFlats(t, root, nil)
	rep := Audit(root, nil, flats)

	var found, foundImpossible *Finding
	for i := range rep.Findings {
		f := &rep.Findings[i]
		if f.NodeID == "t_disabled" || f.NodeID == "zero_box" {
			t.Fatalf("did not expect disabled or 0x0 node to be flagged: %+v", f)
		}
		if f.NodeID == "t_translucent" {
			found = f
		}
		if f.NodeID == "t_impossible" {
			foundImpossible = f
		}
	}
	if found == nil || found.Class != ClassTextContrast {
		t.Fatalf("expected translucent text failure in iso container, got %+v", rep.Findings)
	}
	if found.SuggestedHex == "" {
		t.Fatalf("expected suggested compliant hex for translucent text")
	}
	if foundImpossible == nil || foundImpossible.SuggestedHex != "" || !strings.Contains(foundImpossible.Message, "raise opacity") {
		t.Fatalf("expected unsolvable low-opacity text to suggest raising opacity instead of invalid hex, got %+v", foundImpossible)
	}

	// Verify the suggested hex actually passes >= 4.5:1 AND dark ΔL headroom THROUGH the exact iso stack!
	sugRGBA, ok := ParseHex(found.SuggestedHex)
	if !ok {
		t.Fatalf("invalid suggested hex %q", found.SuggestedHex)
	}
	cardFill, _ := ParseHex("#1F293780")
	outerBG, _ := ParseHex("#111827")
	iso := []isoLayer{{
		opacity: 0.85,
		under:   bgLayer{samples: []bgSample{{rgba: cardFill}}},
	}}
	effFG, effBG := compositeThroughIso([3]float64{sugRGBA[0], sugRGBA[1], sugRGBA[2]}, 0.7, iso, [3]float64{outerBG[0], outerBG[1], outerBG[2]})
	ratio := ContrastRatio(effFG, effBG)
	dl := DeltaLOKLCH(effFG, effBG)
	if ratio < 4.5 || dl < DarkHeadroomMinDeltaL {
		t.Fatalf("iso-composited suggestion %s failed compliance: ratio=%.3f (<4.5) or ΔL=%.3f (<%.2f)", found.SuggestedHex, ratio, dl, DarkHeadroomMinDeltaL)
	}
}

func TestSharedVarGroupingAndNestedDescendantsOverride(t *testing.T) {
	root := jsonv.MustParse(`{
		"version": "2.19",
		"variables": {
			"surface": {"type": "color", "value": "#FFFFFF"},
			"muted": {"type": "color", "value": "#B0B5BD"}
		},
		"children": [
			{
				"id": "comp_row", "type": "frame", "name": "Info Row", "reusable": true, "x": 0, "y": -200, "width": 320, "height": 48, "fill": "$surface",
				"children": [
					{"id": "row_cap", "type": "text", "name": "Caption", "content": "Shared caption", "fontSize": 13, "fill": "$muted"}
				]
			},
			{
				"id": "scr1", "type": "frame", "name": "Main Screen", "x": 0, "y": 0, "width": 1280, "height": 800, "fill": "$surface", "layout": "vertical", "padding": 24, "gap": 12,
				"children": [
					{"id": "c1", "type": "text", "name": "Cap 1", "content": "Caption 1", "fontSize": 13, "fill": "$muted"},
					{"id": "c2", "type": "text", "name": "Cap 2", "content": "Caption 2", "fontSize": 13, "fill": "$muted"},
					{"id": "c3", "type": "text", "name": "Cap 3", "content": "Caption 3", "fontSize": 13, "fill": "$muted"},
					{"id": "c4", "type": "text", "name": "Cap 4", "content": "Caption 4", "fontSize": 13, "fill": "$muted"},
					{"id": "c5", "type": "text", "name": "Cap 5", "content": "Caption 5", "fontSize": 13, "fill": "$muted"},
					{
						"id": "inst_fail_lit", "type": "ref", "ref": "comp_row", "name": "Row Override Failing Literal",
						"descendants": {"row_cap": {"fill": "#9CA3AF"}}
					},
					{
						"id": "inst_pass_lit", "type": "ref", "ref": "comp_row", "name": "Row Override Passing Literal",
						"descendants": {"row_cap": {"fill": "#111827"}}
					}
				]
			}
		]
	}`).(*jsonv.Object)

	flats := buildFlats(t, root, nil)
	rep := Audit(root, nil, flats)

	var mutedGroups []Finding
	var overrideFindings []Finding
	for _, f := range rep.Findings {
		if f.VarName == "$muted" {
			mutedGroups = append(mutedGroups, f)
		}
		if f.NodeID == "inst_fail_lit/row_cap" || f.NodeID == "inst_pass_lit/row_cap" {
			overrideFindings = append(overrideFindings, f)
		}
	}
	if len(mutedGroups) != 1 {
		t.Fatalf("expected 1 grouped $muted finding, got %d: %+v", len(mutedGroups), rep.Findings)
	}
	if len(mutedGroups[0].NodeIDs) != 5 {
		t.Fatalf("expected 5 nodes grouped under $muted (not descendant literal overrides), got %d (%v)", len(mutedGroups[0].NodeIDs), mutedGroups[0].NodeIDs)
	}
	if !strings.Contains(mutedGroups[0].Message, "$muted") || !strings.Contains(mutedGroups[0].Message, "5 nodes") {
		t.Fatalf("unexpected grouped message: %q", mutedGroups[0].Message)
	}
	if len(overrideFindings) != 1 || overrideFindings[0].NodeID != "inst_fail_lit/row_cap" || overrideFindings[0].VarName != "" {
		t.Fatalf("expected descendant literal override inst_fail_lit/row_cap to clear fillVar and inst_pass_lit/row_cap to pass; got %+v", overrideFindings)
	}
}

func TestDarkModeWashedOutGrayHeadroom(t *testing.T) {
	// #7E7E7E on #121212 passes 4.55:1 numerically, but deltaL is ~0.408 < DarkHeadroomMinDeltaL (0.43).
	root := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr_dark", "type": "frame", "name": "Dark Surface", "x": 0, "y": 0, "width": 1280, "height": 800, "fill": "#121212", "layout": "vertical", "padding": 32,
				"children": [
					{"id": "washed", "type": "text", "name": "Washed Gray", "content": "Subtle metadata label", "fontSize": 14, "fill": "#7E7E7E"},
					{"id": "crisp", "type": "text", "name": "Crisp Gray", "content": "Readable secondary text", "fontSize": 14, "fill": "#A1A1AA"}
				]
			}
		]
	}`).(*jsonv.Object)

	flats := buildFlats(t, root, nil)
	rep := Audit(root, nil, flats)

	var washedFound *Finding
	for i := range rep.Findings {
		f := &rep.Findings[i]
		if f.NodeID == "crisp" {
			t.Fatalf("did not expect crisp dark-mode text #A1A1AA to be flagged: %+v", f)
		}
		if f.NodeID == "washed" {
			washedFound = f
		}
	}
	if washedFound == nil || washedFound.Class != ClassDarkHeadroom || washedFound.SuggestedHex == "" {
		t.Fatalf("expected ClassDarkHeadroom hint with brighter OKLCH hex, got %+v", rep.Findings)
	}
	sug, _ := ParseHex(washedFound.SuggestedHex)
	bg, _ := ParseHex("#121212")
	if dl := DeltaLOKLCH([3]float64{sug[0], sug[1], sug[2]}, [3]float64{bg[0], bg[1], bg[2]}); dl < DarkHeadroomMinDeltaL {
		t.Fatalf("suggested dark-mode hex %s has deltaL %.3f < %.2f", washedFound.SuggestedHex, dl, DarkHeadroomMinDeltaL)
	}
}

func TestGradientRasterScrimAndShadowViewOriginOffset(t *testing.T) {
	// 1. Static gradient with v2.19 gradientType + colors schema
	root := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr_grad", "type": "frame", "name": "Hero Screen", "x": 100, "y": 80, "width": 800, "height": 500, "fill": "#FFFFFF", "layout": "vertical",
				"effect": {"type": "shadow", "shadowType": "outer", "offset": {"x": -24, "y": -24}, "blur": 12, "color": "#00000040"},
				"children": [
					{
						"id": "hero_box", "type": "frame", "name": "Hero Banner", "width": 800, "height": 300, "layout": "vertical", "padding": 40,
						"fill": {"type": "gradient", "gradientType": "linear", "rotation": 90, "colors": [{"color": "#0F172A", "position": 0}, {"color": "#F8FAFC", "position": 1}]},
						"children": [
							{"id": "hero_title", "type": "text", "name": "Hero Title", "content": "Gradient Headline", "fontSize": 28, "fill": "#FFFFFF", "opacity": 0.85}
						]
					}
				]
			}
		]
	}`).(*jsonv.Object)

	flats := buildFlats(t, root, nil)
	staticRep := Audit(root, nil, flats)
	if len(staticRep.Findings) == 0 || staticRep.Findings[0].Class != ClassGradientScrim {
		t.Fatalf("expected static ClassGradientScrim finding on v2.19 gradient, got %+v", staticRep.Findings)
	}

	// 2. Render real PNG via svg.NodeSVGAtRaster (so drop shadow shifts VisualBounds ViewX/ViewY!)
	// Place hero_title on the DARK left side (#0F172A) vs BRIGHT right side and test ViewOrigin subtraction.
	d := &doc.Doc{Root: root}
	fonts := text.New(t.TempDir())
	fonts.Online = false
	assets := svg.NewAssets(t.TempDir())
	assets.Online = false
	exp := &export.Ctx{Doc: d, Fonts: fonts, Assets: assets}
	tree, view, err := exp.NodeTreeWithViewAt("scr_grad", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if view.X >= 100 || view.Y >= 80 {
		t.Fatalf("expected drop shadow to shift SVG view origin left/up from (100,80), got view=%+v", view)
	}
	pngBytes, err := export.EncodeTree(tree, "png", 1.0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(pngBytes)); err != nil {
		t.Fatal(err)
	}

	// Render a screen with a gradient inside an opacity < 1 iso container and drop shadow on the screen root:
	// AuditScreen with viewOrigin must align properly so white text over #0F172A passes while white text over #F8FAFC fails.
	rootBright := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr_grad", "type": "frame", "name": "Hero Screen", "x": 100, "y": 80, "width": 800, "height": 500, "fill": "#FFFFFF", "layout": "none",
				"effect": {"type": "shadow", "shadowType": "outer", "offset": {"x": -24, "y": -24}, "blur": 12, "color": "#00000040"},
				"children": [
					{
						"id": "iso_wrap", "type": "frame", "name": "Iso Wrap", "x": 0, "y": 0, "width": 800, "height": 300, "opacity": 0.9, "layout": "none",
						"fill": {"type": "gradient", "gradientType": "linear", "rotation": 270, "colors": [{"color": "#0F172A", "position": 0}, {"color": "#F8FAFC", "position": 1}]},
						"children": [
							{"id": "hero_title_dark", "type": "text", "name": "Dark Side Title", "x": 40, "y": 40, "content": "Dark Side", "fontSize": 28, "fill": "#FFFFFF", "opacity": 0.8},
							{"id": "hero_title_light", "type": "text", "name": "Light Side Title", "x": 540, "y": 40, "content": "Light Side", "fontSize": 28, "fill": "#FFFFFF", "opacity": 0.8}
						]
					}
				]
			}
		]
	}`).(*jsonv.Object)
	flatsBright := buildFlats(t, rootBright, nil)
	d2 := &doc.Doc{Root: rootBright}
	exp2 := &export.Ctx{Doc: d2, Fonts: fonts, Assets: assets}
	tree2, view2, err := exp2.NodeTreeWithViewAt("scr_grad", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	png2, err := export.EncodeTree(tree2, "png", 1.0, 0)
	if err != nil {
		t.Fatal(err)
	}
	img2, err := png.Decode(bytes.NewReader(png2))
	if err != nil {
		t.Fatal(err)
	}
	// Note: in AuditScreen, iso[0].under.sourceBox is populated even though outerBg.sourceBox == nil!
	rasterRep := AuditScreen(rootBright, nil, "scr_grad", flatsBright["scr_grad"], img2, 1.0, view2.X, view2.Y)
	var sawLightSide, sawDarkSide bool
	for _, f := range rasterRep.Findings {
		if f.NodeID == "hero_title_light" && f.Class == ClassGradientScrim {
			sawLightSide = true
		}
		if f.NodeID == "hero_title_dark" {
			sawDarkSide = true
		}
	}
	if !sawLightSide {
		t.Fatalf("expected light-side text over gradient inside iso container to fail raster scrim with viewOrigin, got %+v", rasterRep.Findings)
	}
	if sawDarkSide {
		t.Fatalf("did not expect dark-side white text over #0F172A to fail raster scrim (glyphs must not contaminate Q95)")
	}
}

func TestCompactPairsAndTranslucentSiblingChildren(t *testing.T) {
	// > 12 pairs: 4 FG colors * 4 BG colors = 16 pairs. Ensure dark-on-light and light-on-dark stay paired.
	var leafFGs []bgSample
	for _, h := range []string{"#FFFFFF", "#E2E8F0", "#1E293B", "#000000"} {
		c, _ := ParseHex(h)
		leafFGs = append(leafFGs, bgSample{rgba: c})
	}
	outer := bgLayer{samples: []bgSample{
		{rgba: [4]float64{0, 0, 0, 1}},
		{rgba: [4]float64{0.1, 0.1, 0.1, 1}},
		{rgba: [4]float64{0.9, 0.9, 0.9, 1}},
		{rgba: [4]float64{1, 1, 1, 1}},
	}}
	pairs := buildFgBgPairs(leafFGs, nil, outer)
	if len(pairs) != 12 {
		t.Fatalf("expected 12 compacted pairs, got %d", len(pairs))
	}
	for _, p := range pairs {
		gotRatio := ContrastRatio(p.effFG, p.effBG)
		if gotRatio != p.ratio {
			t.Fatalf("broken fg/bg pairing after compaction: stored %.4f vs actual %.4f", p.ratio, gotRatio)
		}
	}

	// Translucent sibling (opacity 0.85) with NO own fill, holding a dark child rectangle #0F172A behind #FFFFFF text.
	root := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr_sib", "type": "frame", "name": "Sibling Screen", "x": 0, "y": 0, "width": 800, "height": 600, "fill": "#FFFFFF", "layout": "none",
				"children": [
					{
						"id": "sib_group", "type": "frame", "name": "Overlay Wrap", "x": 20, "y": 20, "width": 400, "height": 200, "opacity": 0.85, "layout": "none",
						"children": [
							{"id": "sib_dark", "type": "rectangle", "name": "Dark Child", "x": 20, "y": 20, "width": 400, "height": 200, "fill": "#0F172A"}
						]
					},
					{"id": "white_over", "type": "text", "name": "Title", "x": 40, "y": 40, "content": "On Dark Child", "fontSize": 20, "fill": "#FFFFFF"}
				]
			}
		]
	}`).(*jsonv.Object)
	flats := buildFlats(t, root, nil)
	rep := Audit(root, nil, flats)
	if len(rep.Findings) != 0 {
		t.Fatalf("expected white text over opacity:0.85 sibling's dark child to pass (~11:1), got %+v", rep.Findings)
	}
}

func TestScoped1411ControlsFocusCardAndZeroAlphaStroke(t *testing.T) {
	root := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr_ctrl", "type": "frame", "name": "Controls Screen", "x": 0, "y": 0, "width": 393, "height": 852, "fill": "#FFFFFF", "layout": "vertical", "padding": 20, "gap": 12,
				"children": [
					{
						"id": "text_btn", "type": "frame", "name": "Cancel Button", "width": 120, "height": 44, "justifyContent": "center", "alignItems": "center",
						"children": [{"id": "tb_lbl", "type": "text", "name": "Btn Label", "content": "Cancel", "fontSize": 15, "fill": "#111827"}]
					},
					{
						"id": "email_in", "type": "frame", "name": "Email Input", "width": 353, "height": 44,
						"stroke": "#D1D5DB", "strokeWidth": 1,
						"children": [{"id": "em_lbl", "type": "text", "name": "Placeholder", "content": "you@example.com", "fontSize": 16, "fill": "#4B5563"}]
					},
					{
						"id": "hero_cta", "type": "frame", "name": "Hero CTA", "width": 36, "height": 32, "fill": "#111827",
						"children": [{"id": "hc_lbl", "type": "text", "name": "CTA Label", "content": "Go", "fontSize": 14, "fill": "#FFFFFF"}]
					},
					{
						"id": "sb_toggle", "type": "frame", "name": "Sidebar Toggle", "width": 32, "height": 28, "stroke": "#111827", "strokeWidth": 1
					},
					{
						"id": "card_in", "type": "frame", "name": "Card Input", "width": 200, "height": 28
					},
					{
						"id": "focus_card", "type": "frame", "name": "Focus Card", "width": 353, "height": 80, "stroke": "#E5E7EB", "strokeWidth": 1
					},
					{
						"id": "focus_ring_zero", "type": "frame", "name": "Input Focus Ring", "width": 200, "height": 44, "stroke": "#00000000", "strokeWidth": 2
					},
					{
						"id": "hero_buttons", "type": "frame", "name": "Hero Buttons", "width": 353, "height": 30, "layout": "horizontal"
					},
					{
						"id": "tiny_body", "type": "text", "name": "Body Copy", "content": "Short eleven pixel body text.", "fontSize": 11, "fill": "#111827"
					}
				]
			}
		]
	}`).(*jsonv.Object)

	flats := buildFlats(t, root, nil)
	rep := Audit(root, nil, flats)

	seen := map[string][]Class{}
	for _, f := range rep.Findings {
		seen[f.NodeID] = append(seen[f.NodeID], f.Class)
	}

	if _, ok := seen["text_btn"]; ok {
		t.Fatalf("borderless text button must NOT require >= 3:1 border: %+v", seen["text_btn"])
	}
	if _, ok := seen["focus_card"]; ok {
		t.Fatalf("Focus Card must NOT trigger focus ring or control checks: %+v", seen["focus_card"])
	}
	if _, ok := seen["focus_ring_zero"]; ok {
		t.Fatalf("0-alpha stroke must NOT trigger visible focus ring check: %+v", seen["focus_ring_zero"])
	}
	if _, ok := seen["hero_buttons"]; ok {
		t.Fatalf("plural container Hero Buttons must NOT trigger target size check: %+v", seen["hero_buttons"])
	}
	if !slicesContains(seen["email_in"], ClassNonTextContrast) {
		t.Fatalf("expected fill-less Email Input #D1D5DB border <3:1 to be flagged, got %+v", rep.Findings)
	}
	if !slicesContains(seen["hero_cta"], ClassTargetSize) {
		t.Fatalf("expected 36x32 Hero CTA on mobile screen to be flagged for target size, got %+v", rep.Findings)
	}
	if !slicesContains(seen["sb_toggle"], ClassTargetSize) {
		t.Fatalf("expected 32x28 Sidebar Toggle on mobile screen to be flagged for target size, got %+v", rep.Findings)
	}
	if !slicesContains(seen["card_in"], ClassNonTextContrast) || !slicesContains(seen["card_in"], ClassInputAnatomy) {
		t.Fatalf("expected Card Input (missing border + 28px fixed height) to be flagged, got %+v", seen["card_in"])
	}
	if !slicesContains(seen["tiny_body"], ClassTypographyFloor) {
		t.Fatalf("expected 11px body text to be flagged, got %+v", rep.Findings)
	}
}

func slicesContains(list []Class, want Class) bool {
	for _, c := range list {
		if c == want {
			return true
		}
	}
	return false
}

// Verify synthetic raster buffer without text glyphs works directly with AuditScreen too.
func TestAuditScreenSyntheticRasterGradient(t *testing.T) {
	root := jsonv.MustParse(`{
		"version": "2.19",
		"children": [
			{
				"id": "scr", "type": "frame", "name": "Photo Screen", "x": 0, "y": 0, "width": 300, "height": 200, "fill": "#111827", "layout": "none",
				"children": [
					{"id": "photo", "type": "rectangle", "name": "Banner Image", "x": 0, "y": 0, "width": 300, "height": 200, "fill": {"type": "image", "url": "photo.png"}},
					{"id": "caption", "type": "text", "name": "Overlay Title", "x": 40, "y": 40, "width": 120, "height": 30, "content": "Hello", "fontSize": 18, "fill": "#FFFFFF"}
				]
			}
		]
	}`).(*jsonv.Object)
	flats := buildFlats(t, root, nil)
	img := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 230, G: 235, B: 240, A: 255})
		}
	}
	rep := AuditScreen(root, nil, "scr", flats["scr"], img, 1.0, 0, 0)
	if len(rep.Findings) != 1 || rep.Findings[0].Class != ClassGradientScrim {
		t.Fatalf("expected ClassGradientScrim on bright photo raster, got %+v", rep.Findings)
	}
}

func TestPass2IsoSiblingIsolationRasterScrimAndMainScopeVarOverride(t *testing.T) {
	t.Run("iso_sibling_isolation", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Light Screen", "x": 0, "y": 0, "width": 800, "height": 400, "fill": "#FFFFFF", "layout": "none",
					"children": [
						{
							"id": "iso_outer", "type": "frame", "name": "Iso Wrap", "x": 0, "y": 0, "width": 800, "height": 400, "opacity": 0.9, "layout": "none",
							"children": [
								{"id": "sib_dark_rect", "type": "rectangle", "name": "Dark Patch", "x": 0, "y": 0, "width": 200, "height": 200, "fill": "#0F172A"},
								{"id": "sib_mid_box", "type": "frame", "name": "Overlap Box", "x": 0, "y": 0, "width": 200, "height": 200},
								{"id": "later_white_text", "type": "text", "name": "Late White Text", "x": 400, "y": 40, "content": "Unreadable", "fontSize": 16, "fill": "#FFFFFF"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		rep := Audit(root, nil, flats)
		var sawLate bool
		for _, f := range rep.Findings {
			if f.NodeID == "later_white_text" && f.Class == ClassTextContrast {
				sawLate = true
			}
		}
		if !sawLate {
			t.Fatalf("expected non-overlapping later child inside iso container not to inherit earlier sibling fill, got %+v", rep.Findings)
		}
	})

	t.Run("raster_scrim_iso_under_outer_no_double_composite", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Hero Photo Screen", "x": 0, "y": 0, "width": 400, "height": 200, "fill": "#000000", "layout": "none",
					"children": [
						{"id": "photo", "type": "rectangle", "name": "Dark Photo", "x": 0, "y": 0, "width": 400, "height": 200, "fill": {"type": "image", "url": "photo.png"}},
						{
							"id": "glass", "type": "frame", "name": "Light Glass", "x": 0, "y": 0, "width": 400, "height": 200, "opacity": 0.8, "fill": "#FFFFFF80", "layout": "none",
							"children": [
								{"id": "dark_on_glass", "type": "text", "name": "Dark Text", "x": 40, "y": 40, "width": 140, "height": 30, "content": "Read me", "fontSize": 16, "fill": "#111827"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		img := image.NewNRGBA(image.Rect(0, 0, 400, 200))
		// Rendered glass (#FFFFFF80 @ 0.8 => 0.4 white) over dark photo (#000000) is 0.40 => 102/255.
		for y := 0; y < 200; y++ {
			for x := 0; x < 400; x++ {
				img.SetNRGBA(x, y, color.NRGBA{R: 102, G: 102, B: 102, A: 255})
			}
		}
		rep := AuditScreen(root, nil, "scr", flats["scr"], img, 1.0, 0, 0)
		if len(rep.Findings) != 1 || rep.Findings[0].NodeID != "dark_on_glass" || rep.Findings[0].Class != ClassGradientScrim {
			t.Fatalf("expected ClassGradientScrim on dark text inside translucent light glass over dark photo, got %+v", rep.Findings)
		}
		if rep.Findings[0].MeasuredRatio >= 4.5 {
			t.Fatalf("expected measured contrast < 4.5 without double-compositing glass card, got %.2f", rep.Findings[0].MeasuredRatio)
		}
		if rep.Findings[0].SuggestedHex != "" {
			t.Fatalf("did not expect impossible hex suggestion when even #FFFFFF inside opacity 0.8 cannot pass over #000000, got %q", rep.Findings[0].SuggestedHex)
		}
	})

	t.Run("library_ref_main_doc_var_scope", func(t *testing.T) {
		libRoot := jsonv.MustParse(`{
			"version": "2.19",
			"variables": {
				"libMuted": {"type": "color", "value": "#111827"}
			},
			"children": [
				{
					"id": "row", "type": "frame", "name": "Lib Row", "reusable": true, "x": 0, "y": -200, "width": 320, "height": 48,
					"children": [
						{"id": "cap", "type": "text", "name": "Cap", "content": "Library caption", "fontSize": 14, "fill": "$libMuted"}
					]
				}
			]
		}`).(*jsonv.Object)
		mainRoot := jsonv.MustParse(`{
			"version": "2.19",
			"variables": {
				"mainMuted": {"type": "color", "value": "#B0B5BD"}
			},
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Screen", "x": 0, "y": 0, "width": 800, "height": 600, "fill": "#FFFFFF", "layout": "vertical",
					"children": [
						{
							"id": "inst", "type": "ref", "ref": "libA:row", "name": "Row Inst",
							"descendants": {"cap": {"fill": "$mainMuted"}}
						}
					]
				}
			]
		}`).(*jsonv.Object)
		libs := []resolve.Lib{{Alias: "libA", Root: libRoot}}
		flats := buildFlats(t, mainRoot, libs)
		rep := Audit(mainRoot, libs, flats)
		if len(rep.Findings) != 1 || rep.Findings[0].VarName != "$mainMuted" || rep.Findings[0].VarScope != "" {
			t.Fatalf("expected VarName=$mainMuted and VarScope=\"\" for main-doc override on library ref, got %+v", rep.Findings)
		}
	})
}

func TestPass3OpaqueFillInsideIsoOverOuterPhoto(t *testing.T) {
	makeDoc := func(cardOp string) *jsonv.Object {
		return jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Photo Scrim Screen", "x": 0, "y": 0, "width": 400, "height": 200, "fill": "#000000", "layout": "none",
					"children": [
						{"id": "photo", "type": "rectangle", "name": "Bright Photo", "x": 0, "y": 0, "width": 400, "height": 200, "fill": {"type": "image", "url": "photo.png"}},
						{
							"id": "scrim_card", "type": "frame", "name": "Dark Scrim Card", "x": 0, "y": 0, "width": 400, "height": 200, "opacity": ` + cardOp + `, "fill": "#000000", "layout": "none",
							"children": [
								{"id": "white_on_scrim", "type": "text", "name": "Caption", "x": 40, "y": 40, "width": 140, "height": 30, "content": "Photo overlay", "fontSize": 16, "fill": "#FFFFFF"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
	}

	// 1. opacity: 0.5 #000000 card over bright white photo (#FFFFFF in PNG -> rendered #808080, contrast ~3.95:1 < 4.5:1):
	// both AuditScreen (raster) and Audit (static scrimProvenSufficient) must catch it!
	rootFail := makeDoc("0.5")
	flatsFail := buildFlats(t, rootFail, nil)
	img := image.NewNRGBA(image.Rect(0, 0, 400, 200))
	// Composite (#000000 @ 0.5) over white photo (#FFFFFF) => #808080 (128).
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 128, G: 128, B: 128, A: 255})
		}
	}
	rasterRep := AuditScreen(rootFail, nil, "scr", flatsFail["scr"], img, 1.0, 0, 0)
	if len(rasterRep.Findings) != 1 || rasterRep.Findings[0].NodeID != "white_on_scrim" || rasterRep.Findings[0].Class != ClassGradientScrim {
		t.Fatalf("expected raster audit to catch opacity:0.5 #000000 card over bright photo (~3.95:1), got %+v", rasterRep.Findings)
	}
	staticFail := Audit(rootFail, nil, flatsFail)
	if len(staticFail.Findings) != 1 || staticFail.Findings[0].NodeID != "white_on_scrim" || staticFail.Findings[0].Class != ClassGradientScrim {
		t.Fatalf("expected static audit scrimProvenSufficient to catch opacity:0.5 #000000 card over photo, got %+v", staticFail.Findings)
	}

	// 2. opacity: 0.85 #000000 card guarantees >= 14.8:1 even over extreme #000000 and #FFFFFF photos.
	rootPass := makeDoc("0.85")
	flatsPass := buildFlats(t, rootPass, nil)
	staticPass := Audit(rootPass, nil, flatsPass)
	if len(staticPass.Findings) != 0 {
		t.Fatalf("expected opacity:0.85 #000000 scrim card to prove sufficient contrast, got %+v", staticPass.Findings)
	}
}

func TestPass4ScrimSamplesPartialWrapperAndTranslucentNormalize(t *testing.T) {
	t.Run("translucent_unscrimmed_image_not_fooled_and_sibling_scrim_proven", func(t *testing.T) {
		rootUnscrimmed := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Photo Screen", "x": 0, "y": 0, "width": 400, "height": 200, "layout": "none",
					"children": [
						{"id": "photo", "type": "rectangle", "name": "Translucent Photo", "x": 0, "y": 0, "width": 400, "height": 200, "fill": {"type": "image", "url": "photo.png", "opacity": 0.9}},
						{"id": "title", "type": "text", "name": "Title", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Unscrimmed", "fontSize": 18, "fill": "#FFFFFF"}
					]
				}
			]
		}`).(*jsonv.Object)
		flats1 := buildFlats(t, rootUnscrimmed, nil)
		rep1 := Audit(rootUnscrimmed, nil, flats1)
		if len(rep1.Findings) != 1 || rep1.Findings[0].NodeID != "title" || rep1.Findings[0].Class != ClassGradientScrim {
			t.Fatalf("expected un-scrimmed translucent photo to flag ClassGradientScrim (not confuse image sentinel alpha with scrim), got %+v", rep1.Findings)
		}

		// Real sibling dark scrim (#000000CC -> alpha 0.8) over opaque photo proves sufficient even over black/white photo pixels.
		rootScrimmed := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Photo Screen", "x": 0, "y": 0, "width": 400, "height": 200, "fill": "#000000", "layout": "none",
					"children": [
						{"id": "photo", "type": "rectangle", "name": "Photo", "x": 0, "y": 0, "width": 400, "height": 200, "fill": {"type": "image", "url": "photo.png"}},
						{"id": "scrim", "type": "rectangle", "name": "Dark Scrim", "x": 0, "y": 0, "width": 400, "height": 200, "fill": "#000000CC"},
						{"id": "title", "type": "text", "name": "Title", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Scrimmed", "fontSize": 18, "fill": "#FFFFFF"}
					]
				}
			]
		}`).(*jsonv.Object)
		flats2 := buildFlats(t, rootScrimmed, nil)
		rep2 := Audit(rootScrimmed, nil, flats2)
		if len(rep2.Findings) != 0 {
			t.Fatalf("expected #000000CC sibling scrim over photo to prove >= 4.5:1 contrast, got %+v", rep2.Findings)
		}
	})

	t.Run("partial_hero_gradient_preceding_full_height_wrapper", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Landing", "x": 0, "y": 0, "width": 800, "height": 800, "fill": "#FFFFFF", "layout": "none",
					"children": [
						{"id": "hero_grad", "type": "rectangle", "name": "Hero Band", "x": 0, "y": 0, "width": 800, "height": 320, "fill": {"type": "gradient", "gradientType": "linear", "rotation": 270, "colors": [{"color": "#0F172A", "position": 0}, {"color": "#F8FAFC", "position": 1}]}},
						{
							"id": "body_wrap", "type": "frame", "name": "Body Wrap", "x": 0, "y": 0, "width": 800, "height": 800, "layout": "none",
							"children": [
								{"id": "hero_cap", "type": "text", "name": "Hero Caption", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Over Hero", "fontSize": 18, "fill": "#FFFFFF"},
								{"id": "footer_txt", "type": "text", "name": "Footer Copy", "x": 40, "y": 700, "width": 200, "height": 30, "content": "Footer legal text", "fontSize": 16, "fill": "#111827"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		rep := Audit(root, nil, flats)
		var sawHero, sawFooter bool
		for _, f := range rep.Findings {
			if f.NodeID == "hero_cap" && f.Class == ClassGradientScrim {
				sawHero = true
			}
			if f.NodeID == "footer_txt" {
				sawFooter = true
			}
		}
		if !sawHero {
			t.Fatalf("expected hero_cap inside hero band to trigger ClassGradientScrim, got %+v", rep.Findings)
		}
		if sawFooter {
			t.Fatalf("did not expect footer_txt outside partial hero gradient bounds to trigger contrast/scrim findings, got %+v", rep.Findings)
		}
	})

	t.Run("eval_raster_scrim_guards_outer_grad_and_multi_iso", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Layered Grad", "x": 0, "y": 0, "width": 400, "height": 200, "layout": "none",
					"fill": {"type": "gradient", "gradientType": "linear", "rotation": 90, "colors": [{"color": "#FFFFFF", "position": 0}, {"color": "#E2E8F0", "position": 1}]},
					"children": [
						{
							"id": "iso_grad", "type": "frame", "name": "Iso Multi Stop", "x": 0, "y": 0, "width": 400, "height": 200, "opacity": 0.8, "layout": "none",
							"fill": {"type": "gradient", "gradientType": "linear", "rotation": 90, "colors": [{"color": "#F8FAFC", "position": 0}, {"color": "#CBD5E1", "position": 1}]},
							"children": [
								{"id": "lbl", "type": "text", "name": "Label", "x": 40, "y": 40, "width": 120, "height": 30, "content": "Weak", "fontSize": 16, "fill": "#FFFFFF"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		img := image.NewNRGBA(image.Rect(0, 0, 400, 200))
		for y := 0; y < 200; y++ {
			for x := 0; x < 400; x++ {
				img.SetNRGBA(x, y, color.NRGBA{R: 220, G: 225, B: 230, A: 255})
			}
		}
		rep := AuditScreen(root, nil, "scr", flats["scr"], img, 1.0, 0, 0)
		if len(rep.Findings) != 1 || rep.Findings[0].NodeID != "lbl" || rep.Findings[0].Class != ClassGradientScrim {
			t.Fatalf("expected ClassGradientScrim fallback on outer gradient + multi-stop iso, got %+v", rep.Findings)
		}
	})

	t.Run("normalize_palette_pair_translucent_fg_fallback_uses_fg_alpha", func(t *testing.T) {
		// #99999980 (50% alpha gray) cannot reach 4.5:1 by changing FG over #777777, nor by any opaque BG over 50% #999999 (max ratio < 4.5).
		_, _, ratio, changed := NormalizePalettePair("#99999980", "#777777", 4.5)
		if changed && ratio < 4.5 {
			t.Fatalf("NormalizePalettePair must never return changed=true with ratio %.2f < 4.5", ratio)
		}
		// #CCCCCCB3 (70% alpha light gray) over #777777: changing FG can only brighten light gray slightly? Actually dark FG #000000 @ 0.7 on #777777 => test alpha=0.65 where black/white FG fail but darkening BG to #000000 yields 0.65*0.8=0.52 >= 4.5:1!
		// #CCCCCC99 (60% alpha #CCCCCC) over #666666:
		// Max light FG (#FFFFFF @ 0.6 on #666666): effFG=0.76 (Y=0.538), BG=0.40 (Y=0.133) -> 3.21 < 4.5.
		// Min dark FG (#000000 @ 0.6 on #666666): effFG=0.16 (Y=0.022), BG=0.40 (Y=0.133) -> 2.54 < 4.5.
		// So FG adjustment fails, falling back to BG adjustment! With opaque BG #000000, #CCCCCC @ 0.6 => 0.48 (Y=0.195) -> 4.90:1 >= 4.5!
		nFG, nBG, nRatio, nChanged := NormalizePalettePair("#CCCCCC99", "#666666", 4.5)
		if !nChanged || nRatio < 4.5 {
			t.Fatalf("expected translucent #CCCCCC99 fallback BG adjustment to achieve >= 4.5, got %s on %s (ratio=%.2f changed=%v)", nFG, nBG, nRatio, nChanged)
		}
	})
}

func TestPass5ClippedPartialZOrderAndOpPartialSiblings(t *testing.T) {
	t.Run("clipped_partial_frame_walks_children_and_clamps_to_clip", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Clipped Hero", "x": 0, "y": 0, "width": 800, "height": 800, "fill": "#FFFFFF", "layout": "none",
					"children": [
						{
							"id": "hero_clip", "type": "frame", "name": "Hero Clipped Frame", "x": 0, "y": 0, "width": 800, "height": 320, "clip": true, "layout": "none",
							"children": [
								{"id": "tall_grad", "type": "rectangle", "name": "Oversized Gradient", "x": 0, "y": 0, "width": 800, "height": 500, "fill": {"type": "gradient", "gradientType": "linear", "rotation": 270, "colors": [{"color": "#0F172A", "position": 0}, {"color": "#F8FAFC", "position": 1}]}}
							]
						},
						{
							"id": "body_wrap", "type": "frame", "name": "Body Wrap", "x": 0, "y": 0, "width": 800, "height": 800, "layout": "none",
							"children": [
								{"id": "inside_clip", "type": "text", "name": "Over Clipped Hero", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Hero Title", "fontSize": 18, "fill": "#FFFFFF"},
								{"id": "below_clip", "type": "text", "name": "Below Clip Copy", "x": 40, "y": 380, "width": 200, "height": 30, "content": "Clean below clip", "fontSize": 16, "fill": "#111827"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		rep := Audit(root, nil, flats)
		var sawInside, sawBelow bool
		for _, f := range rep.Findings {
			if f.NodeID == "inside_clip" && f.Class == ClassGradientScrim {
				sawInside = true
			}
			if f.NodeID == "below_clip" {
				sawBelow = true
			}
		}
		if !sawInside {
			t.Fatalf("expected child gradient inside overlapping clipped frame to flag inside_clip, got %+v", rep.Findings)
		}
		if sawBelow {
			t.Fatalf("did not expect oversized gradient child past clip boundary 320 to flag below_clip at y=380, got %+v", rep.Findings)
		}
	})

	t.Run("later_scrim_and_op_covering_wrapper_with_partial_child", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Partial Z-Order", "x": 0, "y": 0, "width": 800, "height": 800, "fill": "#FFFFFF", "layout": "none",
					"children": [
						{"id": "top_photo", "type": "rectangle", "name": "Top Banner Photo", "x": 0, "y": 0, "width": 800, "height": 200, "fill": {"type": "image", "url": "banner.png"}},
						{
							"id": "full_scrim_wrap", "type": "frame", "name": "Full Scrim Card", "x": 0, "y": 0, "width": 800, "height": 800, "fill": "#000000D9", "layout": "none",
							"children": [
								{"id": "txt_on_scrim", "type": "text", "name": "Scrimmed Text", "x": 40, "y": 40, "width": 200, "height": 30, "content": "Readable on scrim", "fontSize": 18, "fill": "#FFFFFF"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		rep := Audit(root, nil, flats)
		if len(rep.Findings) != 0 {
			t.Fatalf("expected later full-cover #000000D9 scrim over earlier partial top_photo to preserve z-order and clear scrimProvenSufficient, got %+v", rep.Findings)
		}

		// Covering sibling with opacity < 1 containing ONLY a partial child fill (#0F172A at 0..200) must propagate to white text overlapping 0..200.
		root2 := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Op Wrapper", "x": 0, "y": 0, "width": 800, "height": 400, "fill": "#FFFFFF", "layout": "none",
					"children": [
						{
							"id": "cov_op_wrap", "type": "frame", "name": "Dimmer", "x": 0, "y": 0, "width": 800, "height": 400, "opacity": 0.9, "layout": "none",
							"children": [
								{"id": "inner_patch", "type": "rectangle", "name": "Dark Patch", "x": 0, "y": 0, "width": 300, "height": 200, "fill": "#0F172A"}
							]
						},
						{
							"id": "fg_col", "type": "frame", "name": "FG Column", "x": 0, "y": 0, "width": 800, "height": 400, "layout": "none",
							"children": [
								{"id": "white_on_patch", "type": "text", "name": "Patch Label", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Pass on patch", "fontSize": 18, "fill": "#FFFFFF"},
								{"id": "white_off_patch", "type": "text", "name": "Off Patch", "x": 450, "y": 40, "width": 160, "height": 30, "content": "Fail off patch", "fontSize": 18, "fill": "#FFFFFF"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats2 := buildFlats(t, root2, nil)
		rep2 := Audit(root2, nil, flats2)
		var sawOn, sawOff bool
		for _, f := range rep2.Findings {
			if f.NodeID == "white_on_patch" {
				sawOn = true
			}
			if f.NodeID == "white_off_patch" {
				sawOff = true
			}
		}
		if sawOn {
			t.Fatalf("expected white_on_patch over opacity:0.9 covering wrapper's partial dark child to pass (~14:1), got %+v", rep2.Findings)
		}
		if !sawOff {
			t.Fatalf("expected white_off_patch outside dark patch to fail on white screen, got %+v", rep2.Findings)
		}
	})
}

func TestPass6UnclippedDisjointContainerAndOpSiblingIsolation(t *testing.T) {
	t.Run("zero_sized_unclipped_container_inside_clipped_parent_keeps_shifted_child", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Clipped Zero Child Screen", "x": 0, "y": 0, "width": 800, "height": 800, "fill": "#FFFFFF", "layout": "none",
					"children": [
						{
							"id": "clip_band", "type": "frame", "name": "Clipped Band", "x": 0, "y": 0, "width": 800, "height": 320, "clip": true, "layout": "none",
							"children": [
								{
									"id": "zero_holder", "type": "frame", "name": "Zero Unclipped Holder", "x": 900, "y": 0, "width": 0, "height": 0, "layout": "none",
									"children": [
										{"id": "shifted_dark", "type": "rectangle", "name": "Shifted Card", "x": -900, "y": 0, "width": 400, "height": 400, "fill": "#0F172A"}
									]
								}
							]
						},
						{
							"id": "body", "type": "frame", "name": "Body", "x": 0, "y": 0, "width": 800, "height": 800, "layout": "none",
							"children": [
								{"id": "over_shifted", "type": "text", "name": "Over Shifted", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Readable", "fontSize": 18, "fill": "#FFFFFF"},
								{"id": "past_clip", "type": "text", "name": "Past Clip", "x": 40, "y": 360, "width": 160, "height": 30, "content": "Clipped Out", "fontSize": 16, "fill": "#111827"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		rep := Audit(root, nil, flats)
		if len(rep.Findings) != 0 {
			t.Fatalf("expected shifted child inside unclipped 0x0 holder under clip:true frame to cover y=40 (passing #FFFFFF) and be clipped past y=320 (passing #111827), got %+v", rep.Findings)
		}
	})

	t.Run("covering_op_sibling_with_partial_child_does_not_double_composite", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [
				{
					"id": "scr", "type": "frame", "name": "Isolation Sibling", "x": 0, "y": 0, "width": 800, "height": 400, "fill": "#000000", "layout": "none",
					"children": [
						{
							"id": "sib_card", "type": "frame", "name": "White Iso Sibling", "x": 0, "y": 0, "width": 800, "height": 400, "opacity": 0.5, "fill": "#FFFFFF", "layout": "none",
							"children": [
								{"id": "c_white", "type": "rectangle", "name": "White Partial", "x": 0, "y": 0, "width": 300, "height": 400, "fill": "#FFFFFF"},
								{"id": "c_black", "type": "rectangle", "name": "Black Partial", "x": 400, "y": 0, "width": 300, "height": 400, "fill": "#000000"}
							]
						},
						{
							"id": "txt_wrap", "type": "frame", "name": "Text Wrap", "x": 0, "y": 0, "width": 800, "height": 400, "layout": "none",
							"children": [
								{"id": "t_on_white_part", "type": "text", "name": "Dark On Mid Gray", "x": 40, "y": 40, "width": 160, "height": 30, "content": "Mid Gray Fail", "fontSize": 14, "fill": "#1F2937"},
								{"id": "t_on_black_part", "type": "text", "name": "Muted On Black", "x": 440, "y": 40, "width": 160, "height": 30, "content": "Black Pass", "fontSize": 14, "fill": "#9CA3AF"}
							]
						}
					]
				}
			]
		}`).(*jsonv.Object)
		flats := buildFlats(t, root, nil)
		rep := Audit(root, nil, flats)
		var sawWhiteFail, sawBlackFail bool
		for _, f := range rep.Findings {
			if f.NodeID == "t_on_white_part" && f.Class == ClassTextContrast {
				sawWhiteFail = true
			}
			if f.NodeID == "t_on_black_part" {
				sawBlackFail = true
			}
		}
		if !sawWhiteFail {
			t.Fatalf("expected #1F2937 over isolated (#FFFFFF over #FFFFFF)@0.5 over #000000 (=#808080, ~3.78:1) to fail, not double-composite to #BFBFBF; got %+v", rep.Findings)
		}
		if sawBlackFail {
			t.Fatalf("expected #9CA3AF over isolated (#000000 over #FFFFFF)@0.5 over #000000 (=#000000, ~7.96:1) to pass, got %+v", rep.Findings)
		}
	})
}

func TestGradientAndScrimReviewRegressions(t *testing.T) {
	t.Run("scrim_proven_sufficient_rejects_mid_gray_crossing", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [{
				"id": "scr", "type": "frame", "name": "Hero", "x": 0, "y": 0, "width": 800, "height": 500, "fill": "#000000", "layout": "none",
				"children": [
					{"id": "img", "type": "rectangle", "name": "Photo", "x": 0, "y": 0, "width": 800, "height": 500, "fill": {"type": "image", "url": "photo.png"}},
					{"id": "scrim", "type": "rectangle", "name": "Tiny Scrim", "x": 0, "y": 0, "width": 800, "height": 500, "fill": "#00000003"},
					{"id": "mid", "type": "text", "name": "Mid Gray Text", "x": 40, "y": 40, "width": 200, "height": 30, "content": "Caption", "fontSize": 16, "fill": "#757575"}
				]
			}]
		}`).(*jsonv.Object)
		rep := Audit(root, nil, buildFlats(t, root, nil))
		saw := false
		for _, f := range rep.Findings {
			if f.NodeID == "mid" {
				saw = true
			}
		}
		if !saw {
			t.Fatalf("expected mid-gray text over #00000003 scrim on photo to warn (crosses luminance polarity), got zero findings")
		}
	})

	t.Run("gradient_text_suggestion_omitted_when_opposing_stops_fail", func(t *testing.T) {
		root := jsonv.MustParse(`{
			"version": "2.19",
			"children": [{
				"id": "scr", "type": "frame", "name": "Full BW Grad", "x": 0, "y": 0, "width": 800, "height": 400, "fill": "#FFFFFF", "layout": "none",
				"children": [
					{"id": "grad", "type": "rectangle", "name": "BW Gradient", "x": 0, "y": 0, "width": 800, "height": 400,
					 "fill": {"type": "gradient", "gradientType": "linear", "colors": [{"color": "#000000", "position": 0}, {"color": "#FFFFFF", "position": 1}]}},
					{"id": "lbl", "type": "text", "name": "Translucent Label", "x": 40, "y": 40, "width": 240, "height": 30, "content": "Unreadable", "fontSize": 16, "fill": "#FFFFFF", "opacity": 0.8}
				]
			}]
		}`).(*jsonv.Object)
		rep := Audit(root, nil, buildFlats(t, root, nil))
		for _, f := range rep.Findings {
			if f.NodeID == "lbl" && f.SuggestedHex != "" {
				t.Fatalf("expected SuggestedHex to be empty when no single color passes both #000000 and #FFFFFF stops at opacity 0.8, got %q (%s)", f.SuggestedHex, f.Message)
			}
		}
	})

	t.Run("expand_iso_layers_keeps_full_stack_above_12_combos", func(t *testing.T) {
		iso := []isoLayer{
			{opacity: 0.9, under: bgLayer{samples: []bgSample{{rgba: [4]float64{0, 0, 0, 1}}, {rgba: [4]float64{0.1, 0.1, 0.1, 1}}, {rgba: [4]float64{0.2, 0.2, 0.2, 1}}}}},
			{opacity: 0.9, under: bgLayer{samples: []bgSample{{rgba: [4]float64{0, 0, 0, 1}}, {rgba: [4]float64{0.1, 0.1, 0.1, 1}}, {rgba: [4]float64{0.2, 0.2, 0.2, 1}}, {rgba: [4]float64{0.3, 0.3, 0.3, 1}}}}},
			{opacity: 0.99, under: bgLayer{samples: []bgSample{{rgba: [4]float64{1, 1, 1, 1}}}}},
		}
		combos := expandIsoLayers(iso)
		if len(combos) == 0 {
			t.Fatal("expected non-empty combos")
		}
		for i, c := range combos {
			if len(c) != len(iso) {
				t.Fatalf("combo %d truncated before final white layer: got len %d, want %d", i, len(c), len(iso))
			}
		}
	})
}
