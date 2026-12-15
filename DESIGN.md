<!-- plumb design file, format 1 -->
# Design

## Purpose
OpenScale's administration screens configure, monitor, and troubleshoot self-service weighing stations in cooperative groceries. They serve two distinct users in the same window: counter volunteers checking station readiness or handling counter incidents without a password, and store coordinators configuring shop display, catalog imports, pricing rules, labels, hardware, and software updates on desktop/kiosk monitors from **1024×768 (4:3)** up to **1920×1080 (Full HD)** and **2560×1440 (2K)** — mobile viewports are explicitly out of scope (chosen by the user).

## Direction
Calm paper-and-ink utility ledger with unmistakable navigation hierarchy and progressive technical disclosure. Everyday monitoring and basic shop settings stay clean, readable, and phrased in plain French with 1-sentence descriptions; technical, billing, and low-level protocol controls are preserved cleanly inside labeled expert subtabs (`Paramètres experts`, `Gabarit & design`, `Maintenance`) and collapsible `<details>` panels rather than hidden behind obscure jargon or spread flat down 1800 px pages.

## Reference
Extends OpenScale's existing Warm Paper & High-Contrast Kiosk palette and typography in `web/src/app.css` (adopted as the starting point), taking structured multi-level settings hierarchy from calm desktop utility consoles while preserving strict WCAG AAA legibility for bright retail lighting.

## Tokens
### Type
- Family: `'Inter Variable', system-ui, sans-serif`, `font-variant-numeric: tabular-nums` (`web/src/app.css`, Inter Variable v5.3.0 bundled via `@fontsource-variable/inter`).
- Scale (root `16px`):
  - `0.75rem` (12 px) weight 700, uppercase, `0.08em` tracking — non-clickable rail group headers.
  - `0.875rem` (14 px) — rail station subtitle, metadata, badge counts, monospace `code` hints.
  - `0.9375rem` (15 px) — collapsible `<details>` help summaries/bodies, technical keys under switch, helper hints, links.
  - `1rem` (16 px) — body prose, form inputs/selects, radio labels, subtab buttons, left-rail clickable nav entries (`line-height: 1.5`).
  - `1.0625rem` (17 px) weight 700 — setting/field labels and action button text; `font-weight: 400` for page lead subtitle.
  - `1.25rem` (20 px) weight 700, `-0.01em` tracking — panel section headings (`<h2>`) and rail header (`<h1>`).
  - `1.75rem` (28 px) weight 700, `-0.015em` tracking — page header title.

### Colour
Existing client + shared palette (`web/src/app.css`, unchanged):
- Background canvas `--bg`: `#f7f6f3`
- Elevated card / sheet `--surface`: `#ffffff`
- Primary border `--border`: `#e2dfd8`; internal hairline `--border-soft`: `#eeebe4`
- Primary ink `--ink`: `#1c1b19` — `15.92:1` on `--bg`, `17.21:1` on `--surface` (AAA)
- Muted ink `--ink-muted`: `#5b5850` — `6.57:1` on `--bg` (AA body / non-large), `7.10:1` on `--surface` (AAA)
- Status accents (strictly on left borders, dots, pill borders, and 10% washes — **never** as text color):
  - `--waiting`: `#8a867c` (`--waiting-wash`: `#f4f3f2`)
  - `--ready`: `#1e8e4e` (`--ready-wash`: `#e9f4ed`)
  - `--warning`: `#c8641b` (`--warning-wash`: `#faf0e8`)
  - `--fault`: `#b3261e` (`--fault-wash`: `#f7e9e8`)
- Focus ring `--focus`: `#1e5fa8` (`3px solid`, `2px` offset on `:focus-visible`)
- Primary write fill `--action`: `#17518f` (`#ffffff` on `--action` = `8.05:1` AAA; `--action` text link on `--surface` = `8.05:1`, on `--bg` = `7.44:1`, on `--action-wash` = `7.20:1`)
- Irreversible destructive fill `--danger`: `#a11f19` (`#ffffff` on `--danger` = `7.71:1` AAA)

Added admin tokens (`web/src/app.css`, proposed and accepted):
- Secondary readable ink `--ink-secondary`: `#4a4740` — `9.27:1` on `--surface`, `8.57:1` on `--bg`, `8.80:1` on `--surface-subtle`, `8.36:1` on `--waiting-wash` (all AAA)
- Active nav / chip wash `--action-wash`: `#edf3fa`
- Subtle box background `--surface-subtle`: `#faf9f6`

### Space and layout
- Supported viewport range: **1024×768 (4:3)** minimum through **1280×800**, **1920×1080 (Full HD)**, and **2560×1440 (2K)** (chosen by user; mobile layouts omitted).
- Shell grid: `grid-template-columns: var(--rail-width) minmax(0, 1fr)` inside fixed full-viewport container (`overflow: hidden` shell, scrollable workspace column).
- Left rail width: `--rail-width: clamp(16.75rem, 19vw, 18rem)` (`268px` at `1024px`–`1410px`, capping at `288px` at `1516px`–`2560px`).
- Reading column max width: `60rem` (`960px`, kept synchronized between `App.svelte` `.page :global(> *)` and `Journal.svelte` `--reading-column`); `Journal.svelte` table container breaks out with `max-width: none` while scrolling horizontally inside its own bordered frame.
- Workspace padding: `clamp(1.25rem, 2.5vw, 2rem) clamp(1.25rem, 3vw, 2.5rem) 4rem`.
- Dashboard lights grid: `repeat(auto-fit, minmax(15.5rem, 1fr))` (`2` columns on `1024px`, `3` columns on `1280px–2560px`).
- Troubleshooting action grid: `repeat(auto-fit, minmax(min(100%, 20rem), 1fr))` (`1`–`2` columns cleanly from `1024px` to `2560px`, `gap: var(--touch-gap)`).
- Control hit targets: standard admin buttons, tabs, switches, inputs, and selects `>= 2.75rem` (`44px`); destructive actions (`Act kind="destructive"` & drop chooser) `>= var(--touch-min)` (`4.5rem` = `72px`); `BigButton` troubleshooting tiles `>= 6rem` (`96px`).

### Shape and depth
- Radii (`web/src/app.css`): `--radius-sm: 0.5rem`, `--radius: 0.875rem`, `--radius-lg: 1.25rem`, `--radius-pill: 62.5rem`, `--radius-inner: 0.25rem`.
- Elevation: flat `1px solid var(--border)` panels (`--radius`), `--shadow-1` resting interactive controls/save-bar, `--shadow-2` hover state.

### Motion
- Fast tactile micro-transitions only (`<= 200ms` cap): `--tap: 110ms`, `--slide: 170ms`, `--ease: cubic-bezier(0.2, 0.7, 0.3, 1)`.
- Press feedback `transform: scale(0.975)` on interactive buttons; hover enhancement guarded by `@media (hover: hover)`.
- Reduced motion: `@media (prefers-reduced-motion: reduce)` zeros transitions/animations and removes scale transforms.

## Components
- **Left Rail Navigation**: `.rail-head` (`Administration` + live station name) separated by border; 4 non-clickable sections (`AU QUOTIDIEN`, `RÉGLAGES DU MAGASIN`, `MATÉRIEL`, `SYSTÈME & SUIVI`) with clear divider lines; 10 clickable `min-height: 2.75rem` entries each carrying an 18×18 px monochrome outline SVG (`NavIcon.svelte`), `white-space: nowrap`, and active state (`background: var(--action-wash)`, `font-weight: 700`, `box-shadow: inset 3px 0 0 0 var(--action)`). Footer carries coop/version/fingerprint metadata, `Montrer les noms techniques` checkbox (`44px` target row), and `← Revenir à l’écran client` back link.
- **Segmented Subtabs (`Subtabs.svelte`)**: Pill-track container (`--waiting-wash`, `1px solid var(--border)`), `min-height: 2.75rem` tab buttons, active white elevated pill (`--surface`, `--shadow-1`). Technical tabs (`Paramètres experts`, `Gabarit & design`, `Maintenance`) display a 16×16 px gear icon. Inactive tab panels use `[hidden]` rather than unmounting so hardware streams and previews stay alive.
- **Password Badge (`LockBadge.svelte`)**: Replaces visible uppercase `CLÉ` pill with a crisp 15×15 px outline padlock SVG (`title="Demande le mot de passe"`) plus visually hidden `<span class="sr-only">clé</span>` for screen readers and safety assertions.
- **Action Buttons (`Act.svelte` & `BigButton.svelte`)**: Neutral read/test (`--surface`), solid primary write (`--action`), destructive 72px red (`--danger`). Disabled non-busy `Act` controls stay high-contrast (`--ink-secondary` on `--waiting-wash`) instead of faded `opacity: 0.5`.
- **Switch Row (`Toggle.svelte`)**: Header row with bold label, optional technical code badge (only when `showTechnicalNames` is active), right-aligned pill toggle (`Oui` / `Non` + animated thumb track, `--ready-wash` / `--ready` when active) and descriptive sentence below in `--ink-secondary`.
- **Field (`Field.svelte`)**: Bold label + optional unit suffix beside input (`min-height: 2.75rem`), custom SVG chevron on `<select>`, optional technical key badge under the switch, fault highlight with left `0.25rem solid var(--fault)` bar.
- **Save Bar (`.save-bar`) & Rollback Banner (`.pending`)**: Sticky footer bar shown **only** on settings pages once loaded AND when `dirty || retired.length > 0 || faults.length > 0`, offering neutral `Annuler les modifications` alongside primary `Enregistrer la configuration`. Pending 60s confirmation banner remains persistent at workspace top with `--warning-wash` and `3px` orange left rule.

## Rules of use
1. **No text in accent alarm colors**: `--warning` and `--fault` never style text; use `--ink` or `--ink-secondary` over `--warning-wash` / `--fault-wash` + left rule.
2. **Every protected action warns before click**: buttons calling password-guarded routes carry `<LockBadge />`.
3. **No internal-doc leakage**: section references, architecture decision record identifiers, legacy navigation labels, and raw config keys never appear in default volunteer prose.
4. **Honest read states**: Distinguish `loading`, `unread` (error), and empty `read` lists on every status panel.
5. **1024px–2560px overflow zero**: No horizontal viewport scroll on desktop/kiosk resolutions from `1024×768` up to `2560×1440`; wide data tables scroll horizontally inside `.table-box`.

## Designs
- Mockup prototype: `design/admin-options.html` (approved 2026-12-15)
- Production implementation: `web/src/admin/` + `web/src/app.css` (built 2026-12-15)

## Decisions
- **2026-12-15 (chosen by user)**: Desktop/kiosk viewport target spans **1024×768 (4:3)** minimum through **1920×1080 (Full HD)** and **2560×1440 (2K)**; mobile/phone viewports are not a target of this application.
- **2026-12-15 (proposed and accepted)**: Keep `Paramètres experts` / `Gabarit & design` / `Maintenance` as gear-badged segmented subtabs per page and collapsible `<details>` panels inside *Balance & Imprimante* and *Poste*, rather than adding a 11th top-level menu item.
- **2026-12-15 (proposed and accepted)**: Reorganize rail into 4 clear semantic groups with non-clickable `12px` uppercase `--ink-secondary` titles, icon-bearing clickable items, and a dedicated *Écran client* page holding all 5 `ui.*` display/kiosk options (`ui.grid_columns`, `ui.min_products_for_chip`, `ui.show_by_unit_products`, `ui.container_label`, `ui.touch_mode`).
- **2026-12-15 (proposed and accepted)**: Replace raw `pricing.unit_price_rounding` / `pricing.amount_rounding` text boxes with `<select>` (`half_up`, `truncate`, `half_even`) and display `limits.max_amount_cents` in euros (`€`, converting ×100 / ÷100 to keep backend centimes unchanged).
- **2026-12-15 (proposed and accepted)**: Hide `.save-bar` when clean (no dirty edits, retired keys, or faults), and show a neutral `Annuler les modifications` action beside `Enregistrer la configuration` when dirty.
