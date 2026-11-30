// Package a11y provides pure-Go deterministic WCAG 2.2 AA accessibility auditing,
// Porter-Duff alpha compositing, CSS Color 4 OKLab/OKLCH perceptual lightness math,
// and hue-preserving compliant hex and scrim remediation hints.
package a11y

import (
	"fmt"
	"math"
	"strings"

	"github.com/naddrzz/nalarupa/core-go/svg"
)

const (
	// DarkHeadroomMinDeltaL is the minimum OKLCH perceptual lightness separation
	// (|L_fg - L_bg|) for normal text on dark backgrounds (L_bg < DarkSurfaceMaxL)
	// so muted grays passing 4.5:1 numerically do not look washed out in dark mode.
	DarkHeadroomMinDeltaL = 0.43

	// DarkHeadroomLargeMinDeltaL is the OKLCH lightness separation floor for large text
	// on dark backgrounds.
	DarkHeadroomLargeMinDeltaL = 0.33

	// DarkSurfaceMaxL is the OKLCH lightness ceiling below which a backdrop is treated
	// as a dark-mode surface for perceptual lightness headroom checks.
	DarkSurfaceMaxL = 0.45

	oklchSearchSteps = 20
)

// clamp01 clamps v to [0, 1].
func clamp01(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// Linearize converts a single normalized sRGB channel [0, 1] to linear sRGB.
func Linearize(c float64) float64 {
	c = clamp01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// Delinearize converts a linear sRGB channel [0, 1] to gamma-encoded sRGB [0, 1].
func Delinearize(c float64) float64 {
	c = clamp01(c)
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return clamp01(1.055*math.Pow(c, 1.0/2.4) - 0.055)
}

// RelativeLuminance computes WCAG 2.2 relative luminance Y in [0, 1] for sRGB [0, 1].
func RelativeLuminance(c [3]float64) float64 {
	return 0.2126*Linearize(c[0]) + 0.7152*Linearize(c[1]) + 0.0722*Linearize(c[2])
}

// ContrastRatio computes the unrounded WCAG 2.2 contrast ratio (1 to 21) between two sRGB colors.
func ContrastRatio(a, b [3]float64) float64 {
	la := RelativeLuminance(a)
	lb := RelativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TruncateRatio floors r to 2 decimal places without rounding up (4.499 -> 4.49).
func TruncateRatio(r float64) float64 {
	if math.IsNaN(r) || r < 0 {
		return 0
	}
	return math.Floor(r*100+1e-12) / 100
}

// NeedRatio returns the WCAG 2.2 AA contrast floor for text at fontSize px and fontWeight:
// 3.0 for large text (>= 24px regular or >= 18.66px bold >= 700), else 4.5.
func NeedRatio(fontSize float64, fontWeight uint16) float64 {
	if fontSize >= 24 || (fontSize >= 18.66 && fontWeight >= 700) {
		return 3.0
	}
	return 4.5
}

// CompositeOver performs Porter-Duff source-over compositing of straight RGBA fg over straight RGBA bg.
func CompositeOver(fg, bg [4]float64) [4]float64 {
	af := clamp01(fg[3])
	ab := clamp01(bg[3])
	ao := af + ab*(1-af)
	if ao <= 1e-12 {
		return [4]float64{}
	}
	r := (clamp01(fg[0])*af + clamp01(bg[0])*ab*(1-af)) / ao
	g := (clamp01(fg[1])*af + clamp01(bg[1])*ab*(1-af)) / ao
	b := (clamp01(fg[2])*af + clamp01(bg[2])*ab*(1-af)) / ao
	return [4]float64{clamp01(r), clamp01(g), clamp01(b), clamp01(ao)}
}

// CompositeOverOpaque composites straight RGBA fg over opaque sRGB bg via Porter-Duff source-over.
func CompositeOverOpaque(fg [4]float64, bg [3]float64) [3]float64 {
	a := clamp01(fg[3])
	inv := 1 - a
	return [3]float64{
		clamp01(clamp01(bg[0])*inv + clamp01(fg[0])*a),
		clamp01(clamp01(bg[1])*inv + clamp01(fg[1])*a),
		clamp01(clamp01(bg[2])*inv + clamp01(fg[2])*a),
	}
}

// QuantizeSRGB rounds sRGB [0, 1] channels to exact 8-bit sRGB grid values.
func QuantizeSRGB(c [3]float64) [3]float64 {
	q := func(v float64) float64 {
		return math.Round(clamp01(v)*255) / 255
	}
	return [3]float64{q(c[0]), q(c[1]), q(c[2])}
}

// FormatHex formats normalized sRGB [0, 1] as uppercase #RRGGBB.
func FormatHex(c [3]float64) string {
	b := func(v float64) uint8 { return uint8(math.Round(clamp01(v) * 255)) }
	return fmt.Sprintf("#%02X%02X%02X", b(c[0]), b(c[1]), b(c[2]))
}

// ParseHex parses #RGB, #RRGGBB, or #RRGGBBAA into normalized RGBA [0, 1].
func ParseHex(s string) ([4]float64, bool) {
	c, ok := svg.RGBA8(strings.TrimSpace(s))
	if !ok {
		return [4]float64{}, false
	}
	return [4]float64{
		float64(c[0]) / 255,
		float64(c[1]) / 255,
		float64(c[2]) / 255,
		float64(c[3]) / 255,
	}, true
}

// SRGBToOKLab converts sRGB [0, 1] to CSS Color 4 OKLab (L in [0, 1], a, b).
func SRGBToOKLab(c [3]float64) [3]float64 {
	r, g, b := Linearize(c[0]), Linearize(c[1]), Linearize(c[2])
	l := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	m := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	s := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b

	l3 := math.Cbrt(l)
	m3 := math.Cbrt(m)
	s3 := math.Cbrt(s)

	return [3]float64{
		0.2104542553*l3 + 0.7936177850*m3 - 0.0040720468*s3,
		1.9779984951*l3 - 2.4285922050*m3 + 0.4505937099*s3,
		0.0259040371*l3 + 0.7827717662*m3 - 0.8086757660*s3,
	}
}

// OKLabToLinearSRGB converts OKLab (L, a, b) to unclamped linear sRGB (r, g, b).
func OKLabToLinearSRGB(lab [3]float64) [3]float64 {
	L, A, B := lab[0], lab[1], lab[2]
	l3 := L + 0.3963377774*A + 0.2158037573*B
	m3 := L - 0.1055613458*A - 0.0638541728*B
	s3 := L - 0.0894841775*A - 1.2914855480*B

	l := l3 * l3 * l3
	m := m3 * m3 * m3
	s := s3 * s3 * s3

	return [3]float64{
		+4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.7076147010*s,
	}
}

// SRGBToOKLCH converts sRGB [0, 1] to CSS Color 4 OKLCH (L in [0, 1], C >= 0, H in [0, 360)).
func SRGBToOKLCH(c [3]float64) [3]float64 {
	lab := SRGBToOKLab(c)
	C := math.Hypot(lab[1], lab[2])
	if C < 1e-7 {
		return [3]float64{clamp01(lab[0]), 0, 0}
	}
	H := math.Atan2(lab[2], lab[1]) * 180 / math.Pi
	if H < 0 {
		H += 360
	}
	return [3]float64{clamp01(lab[0]), C, H}
}

func inLinearGamut(lin [3]float64) bool {
	const eps = 1e-6
	return lin[0] >= -eps && lin[0] <= 1+eps &&
		lin[1] >= -eps && lin[1] <= 1+eps &&
		lin[2] >= -eps && lin[2] <= 1+eps
}

// OKLCHToSRGBGamutMapped converts OKLCH (L, C, H_deg) to in-gamut sRGB [0, 1],
// preserving L and hue H while binary-searching chroma C down to fit inside sRGB.
func OKLCHToSRGBGamutMapped(L, C, H float64) [3]float64 {
	L = clamp01(L)
	if L <= 0 {
		return [3]float64{0, 0, 0}
	}
	if L >= 1 {
		return [3]float64{1, 1, 1}
	}
	if C <= 1e-6 {
		lin := OKLabToLinearSRGB([3]float64{L, 0, 0})
		return [3]float64{Delinearize(lin[0]), Delinearize(lin[1]), Delinearize(lin[2])}
	}
	rad := H * math.Pi / 180
	cosH, sinH := math.Cos(rad), math.Sin(rad)
	tryC := func(c float64) ([3]float64, bool) {
		lin := OKLabToLinearSRGB([3]float64{L, c * cosH, c * sinH})
		return lin, inLinearGamut(lin)
	}
	if lin, ok := tryC(C); ok {
		return [3]float64{Delinearize(lin[0]), Delinearize(lin[1]), Delinearize(lin[2])}
	}
	lo, hi := 0.0, C
	bestLin := OKLabToLinearSRGB([3]float64{L, 0, 0})
	for range oklchSearchSteps {
		mid := 0.5 * (lo + hi)
		if lin, ok := tryC(mid); ok {
			bestLin = lin
			lo = mid
		} else {
			hi = mid
		}
	}
	return [3]float64{Delinearize(bestLin[0]), Delinearize(bestLin[1]), Delinearize(bestLin[2])}
}

// DeltaLOKLCH returns |L_fg - L_bg| in CSS Color 4 OKLCH.
func DeltaLOKLCH(fg, bg [3]float64) float64 {
	return math.Abs(SRGBToOKLCH(fg)[0] - SRGBToOKLCH(bg)[0])
}

// DarkHeadroomRequired reports the minimum OKLCH delta-L required on dark surfaces
// (returns 0 when effBg is not dark or fg is darker than effBg).
func DarkHeadroomRequired(effFG, effBG [3]float64, targetRatio float64) float64 {
	lBg := SRGBToOKLCH(effBG)[0]
	lFg := SRGBToOKLCH(effFG)[0]
	if lBg < DarkSurfaceMaxL && lFg >= lBg {
		if targetRatio < 4.5 {
			return DarkHeadroomLargeMinDeltaL
		}
		return DarkHeadroomMinDeltaL
	}
	return 0
}

// PairEvalFunc maps a candidate leaf sRGB [0, 1] color to its composited world-space
// (effectiveFG, effectiveBG) sRGB pair.
type PairEvalFunc func(cand [3]float64) (effFG [3]float64, effBG [3]float64)

// SuggestCompliantHex finds a hue-preserving quantized #RRGGBB for (fg, fgAlpha) over opaque bg
// that satisfies unrounded ContrastRatio >= targetRatio and OKLCH delta-L >= minDeltaL.
func SuggestCompliantHex(fg [3]float64, fgAlpha float64, bg [3]float64, targetRatio, minDeltaL float64) (string, bool) {
	return SuggestCompliantHexWithEval(fg, targetRatio, minDeltaL, func(cand [3]float64) ([3]float64, [3]float64) {
		return CompositeOverOpaque([4]float64{cand[0], cand[1], cand[2], fgAlpha}, bg), bg
	})
}

// SuggestCompliantHexWithEval runs a 20-step OKLCH lightness binary search using evalFn
// (which evaluates candidate colors through any enclosing opacity < 1 isolation stack)
// and snaps strictly above targetRatio and minDeltaL after 8-bit quantization.
func SuggestCompliantHexWithEval(fg [3]float64, targetRatio, minDeltaL float64, evalFn PairEvalFunc) (string, bool) {
	if evalFn == nil {
		return "", false
	}
	passes := func(q [3]float64) (float64, bool) {
		effFG, effBG := evalFn(q)
		ratio := ContrastRatio(effFG, effBG)
		if ratio < targetRatio {
			return ratio, false
		}
		if minDeltaL > 0 && DeltaLOKLCH(effFG, effBG) < minDeltaL {
			return ratio, false
		}
		return ratio, true
	}

	qOrig := QuantizeSRGB(fg)
	if _, ok := passes(qOrig); ok {
		return FormatHex(qOrig), true
	}

	lch := SRGBToOKLCH(fg)
	L0, C0, H0 := lch[0], lch[1], lch[2]

	effOrigFG, effOrigBG := evalFn(qOrig)
	lEffFG := SRGBToOKLCH(effOrigFG)[0]
	lEffBG := SRGBToOKLCH(effOrigBG)[0]

	searchDir := func(goLighter bool) (qBest [3]float64, ok bool) {
		poleL := 0.0
		if goLighter {
			poleL = 1.0
		}
		poleQ := QuantizeSRGB(OKLCHToSRGBGamutMapped(poleL, C0, H0))
		if _, pOK := passes(poleQ); !pOK {
			// Also check pure white/black in case high chroma shifted pole slightly.
			pure := [3]float64{0, 0, 0}
			if goLighter {
				pure = [3]float64{1, 1, 1}
			}
			if _, pureOK := passes(pure); !pureOK {
				return [3]float64{}, false
			}
			poleQ = pure
		}
		bestQ := poleQ

		lo, hi := L0, poleL
		for range oklchSearchSteps {
			mid := 0.5 * (lo + hi)
			candQ := QuantizeSRGB(OKLCHToSRGBGamutMapped(mid, C0, H0))
			if _, pass := passes(candQ); pass {
				bestQ = candQ
				hi = mid
			} else {
				lo = mid
			}
		}

		// Verify quantized bestQ strictly passes before returning.
		if _, pass := passes(bestQ); !pass {
			bestQ = poleQ
		}
		return bestQ, true
	}

	preferLighter := lEffFG > lEffBG
	if math.Abs(lEffFG-lEffBG) < 1e-4 {
		preferLighter = RelativeLuminance(effOrigBG) < 0.18
	}

	if q, ok := searchDir(preferLighter); ok {
		return FormatHex(q), true
	}
	if q, ok := searchDir(!preferLighter); ok {
		return FormatHex(q), true
	}
	return "", false
}

// SuggestScrim finds the lowest-opacity #000000 or #FFFFFF scrim behind (fg, fgAlpha)
// over worstBg that guarantees unrounded ContrastRatio >= targetRatio.
func SuggestScrim(fg [3]float64, fgAlpha float64, worstBg [3]float64, targetRatio float64) (scrimHex string, opacity float64, ok bool) {
	return SuggestScrimWithEval(targetRatio, func(scrimRGB [3]float64, op float64) ([3]float64, [3]float64) {
		bg := CompositeOverOpaque([4]float64{scrimRGB[0], scrimRGB[1], scrimRGB[2], op}, worstBg)
		fgOut := CompositeOverOpaque([4]float64{fg[0], fg[1], fg[2], fgAlpha}, bg)
		return fgOut, bg
	})
}

// SuggestScrimWithEval finds the lowest-opacity #000000 or #FFFFFF scrim using an evaluator
// of (scrimRGB, scrimOpacity) -> (effFG, effBG).
func SuggestScrimWithEval(targetRatio float64, evalScrim func(scrimRGB [3]float64, op float64) ([3]float64, [3]float64)) (scrimHex string, opacity float64, ok bool) {
	if evalScrim == nil {
		return "", 0, false
	}

	tryScrim := func(scrimRGB [3]float64) (float64, bool) {
		effFG0, effBG0 := evalScrim(scrimRGB, 0)
		if ContrastRatio(effFG0, effBG0) >= targetRatio {
			return 0, true
		}
		effFG1, effBG1 := evalScrim(scrimRGB, 1)
		if ContrastRatio(effFG1, effBG1) < targetRatio {
			return 0, false
		}
		lo, hi := 0.0, 1.0
		for range oklchSearchSteps {
			mid := 0.5 * (lo + hi)
			eFG, eBG := evalScrim(scrimRGB, mid)
			if ContrastRatio(eFG, eBG) >= targetRatio {
				hi = mid
			} else {
				lo = mid
			}
		}
		op := math.Ceil(hi*100) / 100
		if op > 1 {
			op = 1
		}
		eFG, eBG := evalScrim(scrimRGB, op)
		if ContrastRatio(eFG, eBG) < targetRatio {
			op = math.Min(1, op+0.01)
			eFG, eBG = evalScrim(scrimRGB, op)
			if ContrastRatio(eFG, eBG) < targetRatio {
				return 0, false
			}
		}
		return op, true
	}

	blackRGB := [3]float64{0, 0, 0}
	whiteRGB := [3]float64{1, 1, 1}
	opB, okB := tryScrim(blackRGB)
	opW, okW := tryScrim(whiteRGB)

	switch {
	case okB && okW:
		if opB <= opW {
			return "#000000", opB, true
		}
		return "#FFFFFF", opW, true
	case okB:
		return "#000000", opB, true
	case okW:
		return "#FFFFFF", opW, true
	default:
		return "", 0, false
	}
}

// NormalizePalettePair adjusts fgHex (preserving OKLCH hue) or falls back to adjusting bgHex
// so the pair satisfies unrounded ContrastRatio >= targetRatio (defaulting to 4.5 if <= 0).
// Intended for both auditing and normalizing scraped web reference tokens.
func NormalizePalettePair(fgHex, bgHex string, targetRatio float64) (normFgHex, normBgHex string, ratio float64, changed bool) {
	if targetRatio <= 0 {
		targetRatio = 4.5
	}
	fgRGBA, okF := ParseHex(fgHex)
	bgRGBA, okB := ParseHex(bgHex)
	if !okF || !okB || fgRGBA[3] <= 0 || bgRGBA[3] <= 0 {
		return fgHex, bgHex, 0, false
	}
	fgRGB := [3]float64{fgRGBA[0], fgRGBA[1], fgRGBA[2]}
	bgRGB := [3]float64{bgRGBA[0], bgRGBA[1], bgRGBA[2]}
	if fgRGBA[3] < 1 {
		fgRGB = CompositeOverOpaque(fgRGBA, bgRGB)
	}
	canonFG := FormatHex(fgRGB)
	canonBG := FormatHex(bgRGB)
	parsedFG, _ := ParseHex(canonFG)
	parsedBG, _ := ParseHex(canonBG)
	opaqueFG := [3]float64{parsedFG[0], parsedFG[1], parsedFG[2]}
	opaqueBG := [3]float64{parsedBG[0], parsedBG[1], parsedBG[2]}
	curRatio := ContrastRatio(opaqueFG, opaqueBG)

	if curRatio >= targetRatio {
		return canonFG, canonBG, curRatio, false
	}
	if newFG, ok := SuggestCompliantHex(opaqueFG, 1, opaqueBG, targetRatio, 0); ok {
		newFGVal, _ := ParseHex(newFG)
		newRatio := ContrastRatio([3]float64{newFGVal[0], newFGVal[1], newFGVal[2]}, opaqueBG)
		return newFG, canonBG, newRatio, true
	}
	if newBG, ok := SuggestCompliantHexWithEval(opaqueBG, targetRatio, 0, func(candBG [3]float64) ([3]float64, [3]float64) {
		return opaqueFG, candBG
	}); ok {
		newBGVal, _ := ParseHex(newBG)
		newBGRGB := [3]float64{newBGVal[0], newBGVal[1], newBGVal[2]}
		newRatio := ContrastRatio(opaqueFG, newBGRGB)
		return canonFG, newBG, newRatio, true
	}
	return canonFG, canonBG, curRatio, false
}
