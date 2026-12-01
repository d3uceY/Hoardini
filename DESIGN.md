---
name: Hoardini
description: Stock management, read the shelf at a glance.
colors:
  plum-ink: "#2A1830"
  plum-deep: "#170E1B"
  hoard-plum: "#573A7A"
  marigold: "#E9A93C"
  marigold-deep: "#C9821B"
  marigold-data: "#B47115"
  marigold-soft: "#F8E4C0"
  bone: "#F4F0E8"
  bone-2: "#EFE9DD"
  paper: "#FFFDF8"
  linen: "#E6DFD2"
  ink: "#1C1420"
  ink-muted: "#5F5563"
  ink-faint: "#7C737B"
  jade: "#16735A"
  jade-soft: "#DCF0E7"
  ochre: "#93570C"
  ochre-soft: "#F8E8CE"
  rust: "#B23A2E"
  rust-soft: "#F8E0DB"
  moss-mist: "#E3EADA"
  plum-mist: "#E9E1EE"
typography:
  display:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "clamp(2.25rem, 1.35rem + 2.6vw, 3.5rem)"
    fontWeight: 600
    lineHeight: 1.02
    letterSpacing: "-0.035em"
  headline:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 600
    lineHeight: 1.15
    letterSpacing: "-0.02em"
  stat:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "clamp(1.75rem, 1.45rem + 1.1vw, 2.125rem)"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "-0.03em"
  stat-hero:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "clamp(2.25rem, 1.6rem + 2.2vw, 2.75rem)"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "-0.03em"
  title:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.015em"
  body:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: "-0.005em"
  table:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1.35
    letterSpacing: "-0.005em"
  label:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: "0"
  micro:
    fontFamily: "General Sans, General Sans Fallback, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.6875rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "0.08em"
  code:
    fontFamily: "ui-monospace, SFMono-Regular, Roboto Mono, Menlo, monospace"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0.02em"
rounded:
  xs: "8px"
  sm: "12px"
  md: "16px"
  lg: "24px"
  card: "28px"
  rail: "36px"
  pill: "999px"
spacing:
  2xs: "4px"
  xs: "8px"
  sm: "12px"
  md: "16px"
  lg: "24px"
  xl: "32px"
  2xl: "48px"
  3xl: "64px"
components:
  rail:
    backgroundColor: "{colors.plum-ink}"
    textColor: "{colors.paper}"
    width: "104px"
    rounded: "{rounded.rail}"
  rail-item:
    backgroundColor: "transparent"
    textColor: "{colors.paper}"
    size: "48px"
    rounded: "{rounded.pill}"
  rail-item-active:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.plum-ink}"
    size: "48px"
    rounded: "{rounded.pill}"
  rail-fab:
    backgroundColor: "{colors.marigold}"
    textColor: "{colors.ink}"
    size: "56px"
    rounded: "{rounded.pill}"
  topbar:
    backgroundColor: "{colors.bone}"
    textColor: "{colors.ink}"
    height: "72px"
    padding: "0 32px"
  pill-tab:
    backgroundColor: "transparent"
    textColor: "{colors.ink-muted}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    height: "40px"
    padding: "0 18px"
  pill-tab-active:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
  button-primary:
    backgroundColor: "{colors.marigold}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    height: "44px"
    padding: "0 20px"
  button-primary-hover:
    backgroundColor: "{colors.marigold-deep}"
  button-secondary:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    height: "44px"
    padding: "0 18px"
  button-icon:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    size: "40px"
    rounded: "{rounded.pill}"
  input-search:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.pill}"
    height: "44px"
    padding: "0 20px"
  card:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.card}"
    padding: "24px"
  stat-tile:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "20px"
  stat-tile-hero:
    backgroundColor: "{colors.marigold}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "20px"
  delta-pill-positive:
    backgroundColor: "{colors.jade-soft}"
    textColor: "{colors.jade}"
    typography: "{typography.micro}"
    rounded: "{rounded.pill}"
    height: "22px"
    padding: "0 8px"
  delta-pill-negative:
    backgroundColor: "{colors.rust-soft}"
    textColor: "{colors.rust}"
    typography: "{typography.micro}"
    rounded: "{rounded.pill}"
    height: "22px"
    padding: "0 8px"
  status-pill-delivered:
    backgroundColor: "{colors.jade-soft}"
    textColor: "{colors.jade}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    height: "24px"
    padding: "0 10px"
  status-pill-pending:
    backgroundColor: "{colors.ochre-soft}"
    textColor: "{colors.ochre}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    height: "24px"
    padding: "0 10px"
  status-pill-cancelled:
    backgroundColor: "{colors.rust-soft}"
    textColor: "{colors.rust}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    height: "24px"
    padding: "0 10px"
  panel-moss:
    backgroundColor: "{colors.moss-mist}"
    textColor: "{colors.ink}"
    rounded: "{rounded.card}"
    padding: "24px"
  panel-plum:
    backgroundColor: "{colors.plum-mist}"
    textColor: "{colors.ink}"
    rounded: "{rounded.card}"
    padding: "24px"
  chip-month:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink-muted}"
    typography: "{typography.micro}"
    rounded: "{rounded.pill}"
    height: "28px"
    padding: "0 12px"
---

# Design System: Hoardini

## Overview

**Creative North Star: "The Marked Crate"**

A crate stencilled with marigold marks, resting on a plum-painted rack, sitting on kraft
paper. That is the whole system in one image, and every rule below comes out of it. The
marigold is paint, not light: it fills a block and stops. The plum is structure, not
decoration: it is the rack the crate hangs from, and it appears as one tall column at the
left edge of every screen. The kraft is the surface you read on, warm and matte, never
clinical white. The stencil is the type: tight, confident, and spaced out only where it has
to survive being sprayed through a mask.

The layout is inherited from the reference boards and kept as literal as possible: a
full-height icon rail, a row of pill tabs under the title, one enormous display line, one
row of four metric cards, one row of two data panels, one table. Everything aligns to a single
left edge and a single right edge, and nothing floats in the middle of the page. The
rhythm is page padding 32 / row gap 24 / card gap 16, repeated without variation, so a
dense table and a quiet stat row feel like the same machine.

What this system refuses: glass, glow, gradient meshes, hand-drawn illustration, and the
soft blue-grey neutrality of generic admin templates. Depth comes from tone and one
repeating hatch, not from blur. The result should read as an instrument that has been in
service for years, not a product that launched this quarter.

**Key Characteristics:**
- One dark column (the rail), one painted block (the signal), everything else kraft and paper.
- Tight neo-grotesque display at -0.035em, stencilled 11px caps for metadata.
- Borderless cards separated by tone and a wide, low-contrast shadow.
- Diagonal hatching as the only texture in the system.
- Circular controls, pill tabs, 24–28px card corners, nothing in between.

## Colors

**Character:** warm kraft and paper, one deep plum, one marigold. The palette is low in
hue variety and high in role clarity: every colour has a job, and two of them are large
fields rather than accents.

Distribution is the point of this palette. It is lifted from the reference board's
green-and-orange arrangement, with new hues: a dark structural column, one saturated
block, a warm neutral field, and white working surfaces. Percentages are per viewport at
desktop, measured on the rendered screen.

| Field | Token | Share | Where it may appear |
|---|---|---|---|
| Structural dark | plum-ink | 8–12% | The rail, and nothing else at page scale. Sheets and modals may go dark; a content page may not. |
| Signal | marigold | 5–8% | Exactly one filled metric tile, the primary action, the rail's create button, and — as the darker Marigold Data tint — chart marks. |
| Ground | bone | 50–60% | The page canvas behind every card. |
| Working surface | paper | 22–30% | Cards, tiles, inputs, table bodies. |
| Tint | moss-mist, plum-mist, marigold-soft | 4–8% | Whole data panels and hero wells. Never a small chip on white. |
| Semantic | jade, ochre, rust | at most 3% | Status text and pill fills only. |

### Primary
- **Hoard Plum** (#573A7A): the brand mark's own colour, inherited from
  assets/hoardini-mark.svg and binding. Used for the logo, the focal data series, and
  selected text emphasis. It is never a large background in a content area.
- **Plum Ink** (#2A1830): the rail. Near-black with a plum cast, so the dark column is
  warm rather than grey. Also the colour of the deepest ink in print-like contexts.
- **Marigold** (#E9A93C): the signal. One filled tile per screen, the primary button,
  active chart marks, the create button in the rail. It always carries ink text, never
  white.
- **Marigold Deep** (#C9821B): pressed and hover state of any marigold fill.
- **Marigold Data** (#B47115): the mark tint. Bars, lines, dots, and chart callout fills use
  this, not the paint marigold, because a bright fill reads as a surface and does nothing at
  3px wide. It clears 3:1 on paper, bone, and both panel tints.

### Secondary
- **Jade** (#16735A) with **Jade Tint** (#DCF0E7): delivered, in stock, positive delta.
- **Ochre** (#93570C) with **Ochre Tint** (#F8E8CE): pending, low stock, needs a human.
- **Rust** (#B23A2E) with **Rust Tint** (#F8E0DB): cancelled, out of stock, negative delta.

### Neutral
- **Bone** (#F4F0E8): the page ground. Warm, low chroma, never pure white.
- **Bone 2** (#EFE9DD): icon chips, inset wells, hover ground on bone.
- **Paper** (#FFFDF8): card and tile surface. The only near-white in the system.
- **Linen** (#E6DFD2): the single hairline colour, for table row separators only.
- **Ink** (#1C1420): primary text, numerals, icons.
- **Ink Muted** (#5F5563): labels, captions, inactive tabs.
- **Ink Faint** (#7C737B): placeholders and axis ticks. It clears 4.5:1 on paper only, so on
  bone it is reserved for decorative rules and never for a placeholder.

### Named Rules

**The 10/8 Rule.** No screen exceeds 12% structural dark or 8% signal. If a redesign needs
more of either, it needs a new component, not a bigger dose. Audit: screenshot at 1440,
posterise to the nine palette colours, count pixels.

**The One Painted Tile Rule.** A screen shows exactly one marigold-filled block, and it
carries the screen's single most important number. Two filled tiles make neither important.

**The Ink Is The Selection Rule.** Selected, active, and current states are ink, never
marigold. Marigold means data and action; ink means "you are here".

**The Paint Rule.** A tint is a field, not a garnish. Tints fill whole panels, tiles, and
pills; a 6px tinted sliver on a white card is not a design decision.

**The Two Tints Rule.** Marigold is a surface; Marigold Data is a mark. A block larger than
80px uses the paint, a bar or line or dot uses the data tint, and the two are never swapped.
Paint on a 3px stroke disappears; data tint inside a 260px tile looks like mud.

## Typography

**Display Font:** General Sans (self-hosted woff2, weights 400/500/600/700, with a
metric-adjusted local("Arial") fallback)
**Body Font:** General Sans, same file
**Label Font:** General Sans at 11–13px, tracked
**Code Font:** system monospace, SKUs and order references only

**Character:** the reference boards use a tight neo-grotesque in the Aeonik / Neue Haas
lineage. General Sans is the closest open-licence match: same squarish bowls, same
flat-cut terminals, same willingness to go heavy without going wide. Nothing in this
system needs a serif, and nothing earns a second sans.

The whole system is one family at four weights. 700 exists only for numbers. 600 carries
display and panel titles. 500 carries labels, tabs, and buttons. 400 carries everything
that is meant to be read in a sentence.

### Hierarchy
- **Display** (600, clamp(2.25rem, 1.35rem + 2.6vw, 3.5rem), 1.02, -0.035em): the page
  title, once per screen, top-left. It is the only text above 28px that is not a number.
- **Headline** (600, 1.75rem, 1.15, -0.02em): a section band inside a long page. Not used
  on the overview screen.
- **Stat Hero** (700, clamp(2.25rem, 1.6rem + 2.2vw, 2.75rem), 1.0, -0.03em): the number
  inside the one filled tile.
- **Stat** (700, clamp(1.75rem, 1.45rem + 1.1vw, 2.125rem), 1.0, -0.03em): numbers in the
  metric row and the metric footer of a panel.
- **Title** (600, 1.25rem, 1.25, -0.015em): panel and card titles. Every panel has exactly
  one.
- **Body** (400, 0.9375rem, 1.55, -0.005em): sentences, product names, table cells. Hold
  running text to 65ch.
- **Table** (500, 0.875rem, 1.35, -0.005em): dense data rows and list cells. The one
  place body-sized text tightens; never used for paragraphs.
- **Label** (500, 0.8125rem, 1.2, 0): metric names, tab labels, buttons, table headers that
  are not stencilled.
- **Micro** (600, 0.6875rem, 1.2, 0.08em, uppercase): column headers, axis ticks, delta
  pills, status chips. This is the stencil layer.
- **Code** (500, 0.75rem, 1.3, 0.02em, monospace): SKU strings, order numbers, barcode
  values. The only place a second face is allowed.

### Named Rules

**The Optical Tracking Rule.** Tracking tightens as size grows and opens only for caps:
-0.035em at display, -0.03em at stat, -0.015em at title, 0 at label, +0.08em at 11px caps.
Never set display at 0 and never track body copy out.

**The Stencil Rule.** If a word is metadata — a column header, an axis, a unit, a status —
it is 11px, 600, uppercase, +0.08em. If it is content, it is never uppercase. A screen
should read its correct casing from across the room.

**The Numeral Rule.** Numbers wear 700. Tables, axis ticks, and anything that updates in
place use font-variant-numeric: tabular-nums; display metrics use proportional figures,
matching the reference boards' tighter look. Never letter-space a numeral.

**The Two-Faces Rule.** General Sans, plus monospace for codes. No third family, ever,
including icons drawn with a script font.

## Layout

The page is a 12-column grid with 16px gutters, 24px between rows, inside 32px page
padding. The rail sits outside the grid; the grid's left edge and the page padding share
one vertical line at every breakpoint.

### The frame

- **Rail:** 104px fixed, full viewport height, flush to the left/top/bottom edges, with a
  0 36px 36px 0 radius so the content canvas wraps its right edge. Sticky, never scrolling
  with the page.
- **Top bar:** 72px, sticky, transparent over bone, containing search (max 360px), a
  flexible spacer, then icon buttons and the account block, right-aligned to page padding.
- **Content:** max-width 1568px, page padding 32px, bottom padding 56px.

### The Overview screen

This is the composition the system is built to produce. Follow it exactly; it is the
alignment being replicated.

```
┌ rail 104 ┬──────────────────────── content, pad 32 ──────────────────────┐
│ mark 40  │  topbar 72   search 360 | spacer | bell · calendar · user    │
│          │                                                              │
│ nav      │  H1 display 56     ...................  [Export data] [gear]│
│ 48 × 5   │  tabs 40: [Summary][Insight][Stock][Movements][Target]      │
│ gap 12   │  ........... right: [date chip] [category ▾] [⋯]            │
│          │                                                              │
│          │  metrics 4 × 1fr, h 148: icon chip · delta · label · num    │
│          │                                                              │
│ spacer   │  data row 4fr / 8fr, h 380:   [panel A] [panel B]           │
│          │  bottom row 8fr / 4fr:        [table]    [media card]       │
│ FAB 56   │                                                              │
│ logout   │                                                              │
└──────────┴──────────────────────────────────────────────────────────────┘
```

Measurements that must hold:
- The title's left edge, each metric tile's left edge, the first table column, and the
  panel's left edge are the same x. No exceptions, including on the filled tile.
- The right edge of the top bar's action cluster, the gear, the filter row's overflow
  button, and the last table column share the same x.
- The filter row sits 20px below the title block and 32px above the metric row.
- Metric row and data row are separated by 24px, not 16. Dense row, then room to breathe.
- Panel footers (average metrics) align to the panel's inner padding, not the page grid.

### Where the reference shows through

The boards supplied the bones; this table records what was kept and what was moved, so a
later change is a decision rather than drift.

| Reference element | Kept | Changed |
|---|---|---|
| Full-height icon rail, rounded on its content side, mark at the top, one accent action at the bottom | 104px width, flush to three edges, 36px radius, 48px targets, 56px create button at the base | Deep green becomes Plum Ink; the orange action becomes marigold |
| Centred pill navigation in the header | The pill itself: 40px, fully round, 18px padding, ink fill when active | Moved out of the header. Primary navigation is the rail; the pill row now switches the section under the page title |
| Enormous display title with the page's actions on its right | One display line, left-aligned, actions hard right on the same optical line | Face replaced with General Sans; tracking tightened to -0.035em |
| Four metric cards: icon chip, delta pill, label, oversized number, footnote | The full anatomy, the order, the 148px height, the 20px padding | One card is marigold with ink text, not orange with white; the rest are paper |
| Two tinted chart panels with month chips and a metric footer | Panel split, tinted plot background, chips, footer metrics | Tints become moss and plum; marks use Marigold Data; projection uses the hatch |
| Recent-orders table with thumbnails and tinted status pills | Row height, thumbnail cell, pill vocabulary, right-aligned amounts | Hues only; separators stay 1px linen and no vertical rules appear |
| Dark frame wrapping the whole mockup | The rail keeps the only dark field | Dropped. The frame is a presentation device, not app chrome; an app that floats on a dark page loses 4% of its usable height for a border |

### Spacing rhythm

4 · 8 · 12 · 16 · 24 · 32 · 48 · 64. Padding inside cards: 20px for metric tiles, 24px for
panels and the table. Gap inside an icon + label pair: 8px. Gap between a label and its
number: 12px. A heading always has more space above it than below it, at ratios of 1.5:1 or
more.

### Responsive behaviour

| Width | Rail | Metrics | Data row | Table |
|---|---|---|---|---|
| 1440 and up | 104px icon rail | 4 across | 4 / 8 | full 8 columns |
| 1024–1439 | 88px icon rail | 2 × 2 | stacked | 8 columns, media card below |
| 768–1023 | 72px icon rail | 2 × 2 | stacked | 8 columns, horizontal scroll |
| under 768 | bottom bar 64px | 1 column | stacked | rows become stacked cards |

- Type scales fluidly with clamp(); never with a media query per size.
- Below 1024 the rail becomes a 64px bottom bar with five items, safe-area padding, and
  44px minimum targets. It keeps the plum fill and the marigold create button.
- Metric tiles use container queries: the tile decides its own label/number stack from its
  width, not from the viewport.
- Tables below 768 turn each row into a stacked card with the primary field first, the
  amount promoted to the right of it, and the status pill on its own line.
- No horizontal overflow at any width. Wide tables scroll inside their own container with
  a fade at the edge, never the page.

## Elevation & Depth

Depth is tonal first and shadow second. The rail is simply darker; the card is simply
lighter than the ground; the panel is a tint of the ground. Shadows exist only to detach a
paper surface from bone, and they are wide, soft, and nearly invisible on their own.

### Shadow Vocabulary
- **Resting card** (0 1px 2px rgba(28,20,32,0.04), 0 8px 24px -12px rgba(28,20,32,0.10)):
  every card and tile at rest.
- **Raised** (0 2px 4px rgba(28,20,32,0.05), 0 16px 32px -16px rgba(28,20,32,0.16)): hover,
  drag, and any element that floats above the grid.
- **Rail cast** (12px 0 40px -24px rgba(28,20,32,0.35)): the rail's shadow onto the
  canvas. It is the only directional shadow in the system.
- **Sheet** (0 24px 64px -24px rgba(28,20,32,0.28)): modals and drawers over a
  rgba(23,14,27,0.45) scrim.

### Named Rules

**The Flat-By-Default Rule.** A surface at rest is flat-toned. Shadow appears as a response
to state, or to lift a transient layer. A card that needs a shadow to be found is a card
with the wrong fill.

**The No Glass Rule.** No backdrop blur, no translucency on content surfaces, no glowing
edges. The only transparency in the system is a scrim.

## Shapes

Corners are large and confident, and controls are round. There is nothing in between:
either a surface is 24–28px, or it is a pill.

- **Cards and panels:** 28px. **Metric tiles and inner wells:** 24px. **Fields and inline
  controls:** 12px, or a pill where the reference shows one. **Pills, icon buttons,
  avatars, the create button:** fully round. **Rail's content-facing corners:** 36px.
- **Borders:** the system has none, apart from 1px linen row separators inside tables and
  1px linen dividers inside long lists. A card outline in ink is always wrong.
- **The Hatch.** One texture, used one way: 45°-equivalent diagonal hatching at 1px per 6px
  at 12% ink, filling the "not yet real" region of a chart — forecast bars, the area under
  a projection line, the comparison month. It may also fill the one hero panel of a
  promotional empty state. Never on a card background, never in a button, never large
  enough to read as paper texture.
- **Icon geometry:** 24px box, 1.5px stroke, round caps and joins, drawn on a 2px grid.
  Icons are single-tone ink or paper, never two-tone and never filled, except the logo.
- **The rail silhouette:** border-radius 0 36px 36px 0 on a full-height column. It is the
  only asymmetric shape in the system and it is what makes the frame recognisable.

## Components

### Rail (navigation)

The structural column. Plum fill, paper glyphs, 104px wide, full height, 36px radius on the
content side, a 12px-wide cast shadow to its right.

- Top: the mark at 40px, 24px from the top, centred.
- Navigation: five 48px circular targets, 12px apart, 18px glyphs at 1.5px stroke.
- Active item: paper fill, plum-ink glyph. Hover: paper at 8%. Never marigold.
- Bottom cluster: a 56px marigold create button with an ink glyph, 16px above a 48px
  sign-out target.
- Every target carries a tooltip label on hover and focus, because there are no text labels.
- Below 1024 it becomes a 64px bottom bar, reordered left-to-right, with the create button
  promoted to the centre.

### Top bar

Transparent over the bone ground, 72px tall, sticky, 32px page padding, no bottom border and
no shadow until the page scrolls 8px, then Raised.

- **Search:** a paper pill, 44px tall, max 360px, magnifier glyph at 16px inset, placeholder
  in ink-muted, no visible border; focus adds a 2px ink ring at 2px offset.
- **Account:** a 36px circular avatar, then name at 13px/500 and role at 11px/500 in
  ink-muted, then a 16px chevron. Sits hard right.
- **Icon buttons:** 40px paper circles, 16px glyphs, a 0.5px linen ring at rest, removed on
  hover in favour of Raised.

### Pill tabs (segmented navigation)

The row directly under the title. 40px tall, fully round, 8px apart, label type, 18px
horizontal padding.

- Rest: transparent fill, ink-muted text.
- Hover: bone-2 fill.
- Active: ink fill, paper text, 600 weight. This is the only selected treatment in the
  system, and it mirrors the reference board's black pill.

### Buttons

- **Primary:** marigold fill, ink text, 44px tall, pill, 20px horizontal padding, a 16px
  leading glyph when the action has an object ("Export data"). Hover goes to marigold-deep
  and lifts 1px; active returns to 0 with no bounce.
- **Secondary:** paper fill, ink text, 44px pill, 18px padding. Hover bone-2.
- **Icon button:** 40px circle, as above.
- **Destructive:** rust text on paper with a rust hairline; never a solid rust block.
- **Disabled:** 40% opacity on the whole control, no colour change. Never grey text on grey
  fill.

### Fields

Inputs are paper, 44px, pill or 12px radius depending on the reference, with ink text at
body size and ink-faint placeholder. Focus is a 2px ink ring at 2px offset; error is a 1px
rust ring plus 13px rust helper text below, never a red fill. Select controls reuse the pill
shape and carry a 16px chevron.

### Metric tile

The unit the whole screen is built from. 24px radius, 20px padding, paper fill, resting
shadow, min-height 148px.

Anatomy, top to bottom: a 36px bone-2 circular icon chip and, on the same line at the far
right, a 22px delta pill; then a 13px/500 label in ink-muted; then the number at stat size
in ink; then a 12px footnote in ink-muted ("Sales vs last month").

- **The filled variant** replaces paper with marigold and sets the icon chip to
  rgba(28,20,32,0.10); every text element goes ink. One per screen, and it holds the hero
  number at stat-hero size. It is still a tile, not a banner: same radius, same padding,
  same grid cell.
- Numbers are right-sized to the tile: if a figure overflows, drop the footnote before
  shrinking the type.

### Delta pill

22px tall, fully round, 8px padding, 11px/600 micro type. Jade tint with jade text for
positive, rust tint with rust text for negative. No arrows, no icons. The sign is the
symbol: +2.5%, -0.5%.

### Status pill

24px tall, 10px padding, 13px/500 label type, fully round. Jade, ochre, and rust tints for
delivered, pending, and cancelled, and nothing else. Status is never a coloured dot alone
and never coloured row text.

### Data panel

28px radius, 24px padding, tint fill (moss-mist for stock and quantity, plum-mist for
revenue and value), a title row of title type plus a control on the right, the chart, then a
footer of two to three metrics set as label over number.

- The chart area is transparent: the panel's tint is the chart's background. No white chart
  card inside a tinted panel.
- Charts use marigold-data as the current series, hoard-plum as the second, ink at 40%
  dashed for comparison, and the hatch for anything projected. Marks are filled areas,
  bars at least 8px wide, or strokes at least 2px; no hairline data lines in the signal
  family, and no signal-coloured text labels.
- Callout on the highlighted point: an ink pill, paper text at 12px/600, 8px above the
  point, with a 1px connector.
- Month chips sit in a row under the plot: 28px pills, paper at 70%, active is ink fill.

### Table

A paper card with 24px padding. The header row is stencil caps in ink-muted; rows are
64px, separated by 1px linen, and hover to bone-2 at 60%. Product cells carry a 36px
rounded thumbnail, a name in table type at 500, and a 12px/400 attribute line in ink-muted. Amounts
are right-aligned, tabular, and 500. The status pill is the only colour in the row. The
table never uses zebra striping, never uses a coloured row background, and never shows a
grid of vertical rules.

### Empty and loading states

An empty panel keeps its exact height, keeps its title, and replaces the plot with the hatch
fill and one sentence of body copy in ink-muted plus a secondary action. Skeletons are
bone-2 blocks at the component's own radius, pulsing between 60% and 100% opacity over
1.6s; never a spinner in the middle of a card.

### Motion

- **Durations:** 120ms for colour, 180ms for shadow and lift, 420ms for a chart's single
  reveal on mount.
- **Easing:** cubic-bezier(0.2, 0.7, 0.3, 1) for everything that moves.
- Charts reveal once with a clip-path wipe from the left, not per-bar staggering; this
  screen is seen forty times a day.
- Under prefers-reduced-motion: reduce, charts appear instantly and only opacity
  transitions survive.


## Do's and Don'ts

### Do:
- **Do** keep one left edge and one right edge per screen; check the title, the first tile,
  the first table column, and the last table column against the page padding.
- **Do** give every screen exactly one marigold block and let it hold the most important
  number.
- **Do** separate surfaces with fill and a resting shadow, then confirm the card still reads
  with the shadow removed.
- **Do** set metadata in 11px stencil caps and content in sentence case.
- **Do** use the hatch for anything projected, forecast, or unavailable, at 1px per 6px and
  12% ink.
- **Do** keep the rail the only dark field on a content page.
- **Do** use tabular numerals in tables, axes, and any figure that updates in place.

### Don't:
- **Don't** put marigold text on bone or paper; marigold is a fill, never a text colour.
- **Don't** fill two tiles, or add an accent border to a second card to compensate.
- **Don't** use pure white (#FFFFFF) anywhere; paper is the lightest surface in the system.
- **Don't** add borders to cards, or a ring to a panel, to define its edge.
- **Don't** blur, glass, glow, or gradient a surface; the only gradients are inside chart
  fills and they are two-stop tints.
- **Don't** round a card below 24px or square a control above 12px; the shape language has
  two registers and no middle.
- **Don't** put a second typeface anywhere except monospace SKU strings.
- **Don't** colour a whole table row to signal a status; the pill carries it.
- **Don't** centre page content. The reference's centred navigation became the rail, and
  every remaining block starts from the left edge.
- **Don't** animate more than opacity and a 1px lift; no bounce, no spring, no scale above
  1.02.

### Accessibility floor

- Text meets WCAG AA against its actual fill: ink on bone (15.8:1), ink on marigold
  (8.7:1), paper on plum-ink (16.2:1), jade on jade tint (4.9:1), rust on rust tint (4.7:1),
  ochre on ochre tint (4.8:1), ink-muted on bone (6.2:1).
- Non-text contrast: marigold-data clears 3:1 against paper, bone, moss-mist, and plum-mist,
  which is why it — not marigold — carries the chart marks. Marigold on bone is 1.8:1 and
  is therefore never a data mark or a thin line, only a large filled block.
- ink-faint is never used for body copy and is never a placeholder on bone.
- Focus is a 2px ink ring at 2px offset, inverting to paper on the rail and to ink on
  marigold. Focus is never removed and never replaced by colour alone.
- Every icon-only control has an accessible name and a visible tooltip.
- Minimum target 44×44px, including rail items, month chips, and table row actions.
- Status is conveyed by text, not colour alone; delta pills carry a sign character.
- The filled tile never relies on colour alone: its number is also larger, it carries an
  accessible label, and it is first in the metric row's DOM order.
