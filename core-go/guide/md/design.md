# Design guidance

Deeper notes for the design direction in `designing`.

## Type

Pairings to start from (display + text, all from Google Fonts), each with the
subjects it suits; Inter is one option among them, and a face found in the
subject itself beats any list.

- Fraunces + Work Sans: warm editorial, food, craft
- Barlow Condensed + Barlow: signage, timetables, transport
- IBM Plex Mono + IBM Plex Sans: ledgers, data, developer tools
- Instrument Serif + Public Sans: galleries, culture, quiet luxury
- Bricolage Grotesque + Manrope: friendly products, communities
- Space Grotesk + Space Mono: technical, science, hardware
- Playfair Display + Source Sans 3: classic print, finance, law
- Archivo Black + Archivo: posters, sport, loud campaigns
- Baloo 2 + Nunito: children, play, learning
- Inter + Inter: neutral product UI where the content is the design
- Scale (desktop): 12 · 14 · 16 · 20 · 24 · 32 · 48 · 64 · 96. Mobile tops out
  around 34 for titles, 16–17 body.
- Line height: 1.1–1.2 for headlines, 1.4–1.6 for body (`lineHeight`).
- Tighten big headlines slightly (`letterSpacing: -1` to `-3`), loosen small caps (+1 to +4).

## Spacing

- Use a 4/8px rhythm: 4, 8, 12, 16, 24, 32, 48, 64, 96, 128.
- Spatial grammar expresses grouping: parts of one control (4–8px) < items in a
  group (12–16px) < groups in a section (24–32px) < major sections (48–96px).
  Never flatten a screen to a single repeated gap.
- Concentric nested frame radii: `cornerRadius = max(0, outerRadius - padding)` so
  nested cards and controls share an even optical rim (`innerRadius` is only for ellipse donut rings).
- Generous outer padding on screens: 64–120px desktop, 20–24px mobile.

## Color & surfaces

- Bind semantic roles (`$ground`, `$surface`, `$ink`, `$muted`, `$border`,
  `$accent`) with `SetVariables` before building screens, and reference those named
  role variables (`$ground`, `$surface`, `$ink`, `$muted`, `$border`, `$accent`)
  everywhere instead of repeating hex literals.
- Multi-screen surface consistency: every screen in the same product or flow
  must share the exact ground token, surface texture/grid/grain treatment, and
  reusable header/footer chrome. Never put a dot-grid or paper motif on screen 1
  and leave screen 2 on a flat solid fill.
- Gradients, shadows and big radii each earn their place in the direction;
  use them on purpose, not as decoration. Avoid cards nested inside cards when a
  hairline rule or spacing tier already separates groups.
- Contrast & tokens: check active text, captions, and placeholders (`$muted`)
  against their real composited surface at ≥4.5:1 (≥3:1 for ≥24px or ≥18.66px
  bold `700`), and use dark ink (e.g. `#111827`) rather than white on bright
  yellow, amber, or orange fills.
- Scrims & glare-safe grounds: favor soft off-white light grounds (`#F8FAFC`)
  over stark `#FFFFFF` or neon/multi-stop backgrounds behind text; place a subtle
  translucent dark/light scrim over photos or gradients so worst-case copy still
  clears 4.5:1.
- Dark themes: use desaturated charcoal grounds (`#0E0F12`–`#121417`) and
  off-white text (`#F2F2F2`) to avoid halation; create elevation with lighter
  surface fills + 1px borders instead of heavy shadows, and keep secondary text
  light enough (`ΔL_oklch ≥ 0.43`, or `≥ 0.33` for large text) so muted grays
  never wash out.
- Light/dark: define themed variables
  (`value: [{value, theme: {mode: "light"}}, {value, theme: {mode: "dark"}}]`)
  and set `theme: {mode: "dark"}` on a frame to preview.

## Layout & width budgets

- Desktop screens 1440 wide; tablets 834; phones 393×852.
- Prevent horizontal overflow & right-edge clipping: inside any padded frame,
  set horizontal rows (`nav`, filter bars, card grids, footers) to
  `width: "fill_container"`, and give equal-width grid columns/cards
  `width: "fill_container"` rather than fixed pixel widths (`4 × 340 + gaps +
  padding > 1440` clips the last column!). When a fixed width is required, check
  `2*padding + sum(widths) + (n-1)*gap <= frameWidth`.
- Keep reading prose comfortable at 45–75 characters per line with a dedicated
  fixed-width text column (`textGrowth: "fixed-width"` and an explicit `width`;
  the layout engine ignores `maxWidth`). For uppercase eyebrows/badges, drop size to
  11–12px, weight 600–700, and add positive `letterSpacing` (+1 to +2.5).
- Use a content column (e.g. 1200 max) inside the screen with
  `alignItems: "center"` on the screen frame.
- Make each section distinct: vary alignment, density and scale between
  sections instead of repeating the same grid of cards.

## Forms, controls & states

- Form anatomy: place visible external labels above inputs (never rely on
  placeholders alone), keep input text ≥14px desktop / ≥16px mobile, height ≥32px
  desktop / ≥44px mobile, and resting control borders ≥3:1 against adjacent
  surfaces (reserve low-alpha tones for decorative dividers only).
- Targets & spacing: keep every interactive control ≥24×24px (≥44×44px on touch
  or mobile) with ≥8px gaps between adjacent targets and visible 2–3px focus
  indicators at ≥3:1.
- States without color alone: pair at least 2 visual cues (icon, label, shape,
  underline, or border change) for errors, statuses, badges, and active links.

## Mobile

- Status bar area (≈54px) at the top, home indicator (≈34px) at the bottom.
- Tap targets ≥ 44px. Bottom tab bars hold 3–5 items with icon + label.
- One primary action per screen.

## Web apps / dashboards

- Sidebar 240–280px, top bar 56–64px, content padding 24–32px.
- Tables: header row + rows as horizontal frames with `fill_container`
  columns; right-align numbers.
- Metrics: big number, label, delta with color; keep 3–4 per row.
