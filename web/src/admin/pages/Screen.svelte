<script lang="ts">
  import { fetchCatalog } from '../../lib/api'
  import type { Catalog, Presentation, Product } from '../../lib/catalog'
  import Tile from '../../components/Tile.svelte'
  import { GRID_COLUMNS_AUTO, gridTemplateColumns } from '../../lib/grid'
  import {
    NAME_SIZE_MIN_PX,
    canvasMeasurer,
    fitNameSize,
    nameSizeCeiling,
  } from '../../lib/typography'
  import Panel from '../components/Panel.svelte'
  import Toggle from '../components/Toggle.svelte'
  import type { Draft } from '../lib/draft.svelte'
  import { frenchInteger } from '../lib/format'
  import {
    byUnitSentence,
    gridSentences,
    otherScreenWarning,
    type ScreenCount,
  } from '../lib/grid-count'
  import { preferences } from '../lib/preferences.svelte'
  import type { ReadState } from '../lib/read-state'

  /**
   * Client display and counter interaction settings (`ui.*`).
   *
   * Consolidates the five display settings previously split between Station and Catalog,
   * while measuring grid density live against a real `Tile` probe so changing `ui.*` never
   * restarts the catalog source.
   */
  interface Props {
    draft: Draft
  }

  const { draft }: Props = $props()

  const GRID_COLUMNS_PATH = 'ui.grid_columns'
  const GRID_COLUMNS_CHOICES = [3, 4, 5, 6, 7, 8, 9, 10, 11, 12]
  const CHIP_THRESHOLD_PATH = 'ui.min_products_for_chip'

  let served = $state<Catalog | null>(null)
  let namesState = $state<ReadState>('loading')

  const products = $derived<Product[]>(served?.products ?? [])
  const presentation = $derived<Partial<Presentation>>(served?.presentation ?? {})
  const primaryCode = $derived<string>(served?.pricing?.primary_code ?? '')

  const byUnitCount = $derived(products.filter((product) => product.mode === 'by_unit').length)
  const byUnitSaid = $derived(
    byUnitSentence(namesState, byUnitCount, draft.flag('ui.show_by_unit_products')),
  )

  const gridColumns = $derived(draft.number(GRID_COLUMNS_PATH))
  const chipThreshold = $derived(draft.number(CHIP_THRESHOLD_PATH))

  const draftTiles = $derived(
    draftedFlag('ui.show_by_unit_products', presentation.show_by_unit_products ?? false)
      ? products
      : products.filter((product) => product.mode !== 'by_unit'),
  )

  const sampleTile = $derived<Product | null>(
    draftTiles[0] === undefined
      ? null
      : { ...draftTiles[0], name: '·', image_url: '', prices: draftTiles[0].prices ?? [] },
  )

  let probes = $state<HTMLElement | null>(null)
  let gridProbe = $state<HTMLElement | null>(null)
  let rowProbe = $state<HTMLElement | null>(null)
  let calibrationProbe = $state<HTMLElement | null>(null)
  let viewportProbe = $state<HTMLElement | null>(null)
  let resized = $state(0)
  let screen = $state<ScreenCount | null>(null)

  void loadCatalog()

  /** Reads the served client catalog once so tile counts and live grid probe match reality. */
  async function loadCatalog(): Promise<void> {
    try {
      served = await fetchCatalog()
      namesState = 'read'
    } catch {
      namesState = 'unread'
    }
  }

  $effect(() => {
    const bump = (): void => {
      resized += 1
    }
    window.addEventListener('resize', bump)
    return () => window.removeEventListener('resize', bump)
  })

  $effect(() => {
    const wanted = gridColumns
    void resized
    screen = measureGrid(wanted)
  })

  function draftedFlag(path: string, servedFlag: boolean): boolean {
    return draft.value(path) === undefined ? servedFlag : draft.flag(path)
  }

  const floorReached = $derived.by<{ names: number; rows: number } | null>(() => {
    const layout = screen
    if (layout === null || layout.contentWidthPx <= 0 || layout.nameBoxPx <= 0) return null
    if (draftTiles.length === 0) return null
    const face = tileNameFace()
    if (face === null) return null
    const measure = canvasMeasurer(face.family, face.weight)
    if (measure === null) return null
    const ceiling = nameSizeCeiling(layout.tileScale)
    const rows = new Set<number>()
    let names = 0
    for (const [index, product] of draftTiles.entries()) {
      const body = fitNameSize(
        product.name,
        layout.contentWidthPx,
        measure,
        layout.nameBoxPx,
        ceiling,
      )
      if (body > NAME_SIZE_MIN_PX) continue
      names += 1
      rows.add(Math.floor(index / layout.columns))
    }
    return { names, rows: rows.size }
  })

  const gridLines = $derived(
    gridSentences({
      columns: gridColumns,
      layout: screen,
      tileCount: draftTiles.length,
      floor: floorReached,
      viewport: { width: window.innerWidth, height: window.innerHeight },
    }),
  )

  const otherScreen = $derived(screen === null ? '' : otherScreenWarning(window.location.hostname))

  /** Measures the draft grid columns, row height, and viewport capacity using hidden DOM probes. */
  function measureGrid(columns: number): ScreenCount | null {
    const box = probes
    const gridBox = gridProbe
    const row = rowProbe
    const calibration = calibrationProbe
    const viewport = viewportProbe
    if (box === null || gridBox === null || calibration === null || viewport === null) return null
    if (row === null) return null

    gridBox.style.gridTemplateColumns = gridTemplateColumns(columns)
    const tracks = trackWidths(gridBox)
    const columnWidth = tracks[0]
    if (columnWidth === undefined) return null

    const calibrationWidth = calibration.clientWidth
    const scale =
      columns === GRID_COLUMNS_AUTO || calibrationWidth <= 0 ? 1 : columnWidth / calibrationWidth
    box.style.setProperty('--tile-scale', String(scale))

    const gap = Number.parseFloat(getComputedStyle(gridBox).rowGap)
    const available = viewport.clientHeight
    const rowHeight = row.offsetHeight
    const nameBox = row.querySelector<HTMLElement>('.name-box')
    if (!Number.isFinite(gap) || available <= 0 || rowHeight <= 0 || nameBox === null) return null

    return {
      columns: tracks.length,
      rows: Math.max(1, Math.floor((available + gap) / (rowHeight + gap))),
      contentWidthPx: nameBox.clientWidth,
      nameBoxPx: nameBox.clientHeight,
      tileScale: scale,
    }
  }

  function trackWidths(gridBox: HTMLElement): number[] {
    const tracks = getComputedStyle(gridBox)
      .gridTemplateColumns.split(/\s+/u)
      .filter((track) => track !== '')
    if (tracks.length === 0) return []
    const widths = tracks.map((track) =>
      track.endsWith('px') ? Number.parseFloat(track) : Number.NaN,
    )
    return widths.every((width) => Number.isFinite(width) && width > 0) ? widths : []
  }

  function tileNameFace(): { family: string; weight: number } | null {
    const name = rowProbe?.querySelector<HTMLElement>('.name') ?? null
    if (name === null) return null
    const style = getComputedStyle(name)
    const weight = Number.parseInt(style.fontWeight, 10)
    if (style.fontFamily === '' || !Number.isFinite(weight)) return null
    return { family: style.fontFamily, weight }
  }
</script>

<div class="pages">
  <Panel
    title="Utilisation au comptoir"
    note="Selon le matériel posé sur ce comptoir et les habitudes du magasin."
  >
    <div class="setting-row first">
      <Toggle
        path="ui.touch_mode"
        label="Mode écran tactile"
        hint="Coché, le défilement au doigt dans la grille n’imprime pas par erreur et la recherche ouvre un clavier virtuel à l’écran. Laissez décoché sur un poste piloté à la souris et au clavier physique."
        on={draft.flag('ui.touch_mode')}
        onchange={(on) => draft.set('ui.touch_mode', on)}
      />
      <details class="help-toggle">
        <summary>À quoi ça sert ?</summary>
        <div class="help-body">
          <p>
            Sur un écran tactile, le glissement du doigt pourrait déclencher l’étiquette d’un
            produit en touchant une case : ce mode protège ce geste et fait apparaître un clavier
            virtuel à l’écran.
          </p>
        </div>
      </details>
    </div>

    <div class="setting-row">
      <Toggle
        path="ui.container_label"
        label="Étiquette de contenant vide"
        hint="Coché, un bouton « Étiquette » apparaît à côté de TARE pour imprimer le poids brut d’un contenant vide, sans code-barres ni prix. Laissez décoché sur les postes qui n’étiquettent pas les contenants."
        on={draft.flag('ui.container_label')}
        onchange={(on) => draft.set('ui.container_label', on)}
      />
      <details class="help-toggle">
        <summary>Exemple au magasin</summary>
        <div class="help-body">
          <p>
            Un adhérent arrive avec son bocal vide : il le pose, touche « Étiquette », colle le
            papier sur le couvercle puis va se servir. En caisse, le bénévole lit directement cette
            tare.
          </p>
        </div>
      </details>
    </div>
  </Panel>

  <Panel
    title="Grille des produits"
    note="Réglages d’affichage : ils ne changent ni le fichier reçu, ni ce que le poste sait peser."
  >
    <div class="setting-row first">
      <Toggle
        path="ui.show_by_unit_products"
        label="Afficher les produits vendus à l’unité"
        hint={'Décoché, leurs tuiles quittent la grille et la recherche ne les retrouve plus. ' +
          'Ce que le poste perd : une tuile vendue à l’unité imprime une étiquette sans ' +
          'jamais lire la balance, et c’est le seul geste que ce réglage retire.'}
        on={draft.flag('ui.show_by_unit_products')}
        onchange={(on) => draft.set('ui.show_by_unit_products', on)}
      />
      <p class="fact" data-by-unit>{byUnitSaid}</p>
      <p class="muted">
        Un produit masqué reste vendable : la caisse lit toujours son code-barres, et une étiquette
        déjà imprimée reste valable.
      </p>
    </div>

    <div class="setting-row">
      <p class="setting-label-wrap">
        <span class="setting-label">Colonnes de la grille</span>
        {#if preferences.showTechnicalNames}<code>{GRID_COLUMNS_PATH}</code>{/if}
      </p>
      <p class="muted">
        Laissez « Automatique » si vous ne savez pas : la balance adapte la taille des cases à la
        largeur de votre écran.
      </p>

      <div class="columns" role="radiogroup" aria-label="Colonnes de la grille">
        <label
          class="column"
          data-columns={GRID_COLUMNS_AUTO}
          data-on={String(gridColumns === GRID_COLUMNS_AUTO)}
        >
          <input
            type="radio"
            name="grid-columns"
            value={GRID_COLUMNS_AUTO}
            checked={gridColumns === GRID_COLUMNS_AUTO}
            onchange={() => draft.set(GRID_COLUMNS_PATH, GRID_COLUMNS_AUTO)}
          />
          Automatique
        </label>
        {#each GRID_COLUMNS_CHOICES as count (count)}
          <label class="column" data-columns={count} data-on={String(gridColumns === count)}>
            <input
              type="radio"
              name="grid-columns"
              value={count}
              checked={gridColumns === count}
              onchange={() => draft.set(GRID_COLUMNS_PATH, count)}
            />
            {frenchInteger(count)}
          </label>
        {/each}
      </div>

      <div class="grid-preview-box" data-grid-count>
        {#each gridLines as line, index (index)}
          <p>{line}</p>
        {/each}
        {#if otherScreen !== ''}
          <p class="muted" data-other-screen>{otherScreen}</p>
        {/if}
      </div>

      <details class="help-toggle">
        <summary>Quel nombre choisir ?</summary>
        <div class="help-body">
          <p>
            Moins de colonnes = de grosses cases faciles à lire de loin ; plus de colonnes = plus
            d’articles visibles d’un coup, mais des noms plus compacts. Se tromper ne coûte rien
            d’autre que de revenir ici.
          </p>
        </div>
      </details>
    </div>

    <div class="setting-row">
      <p class="setting-label-wrap">
        <label class="setting-label" for="chip-threshold">
          Articles minimum pour afficher une catégorie
        </label>
        {#if preferences.showTechnicalNames}<code>{CHIP_THRESHOLD_PATH}</code>{/if}
      </p>
      <p class="muted">
        En dessous de ce nombre, la catégorie n’a pas de puce dans la barre du bas. Ses produits
        restent dans « Tout » et à la recherche.
      </p>
      <div class="input-row">
        <input
          id="chip-threshold"
          class="num-short"
          type="number"
          min="1"
          step="1"
          value={chipThreshold}
          oninput={(event) => draft.set(CHIP_THRESHOLD_PATH, Number(event.currentTarget.value))}
        />
        <span class="input-unit">articles minimum</span>
      </div>
      <details class="help-toggle">
        <summary>Exemple concret</summary>
        <div class="help-body">
          <p>
            Avec un seuil de 3, un rayon qui ne contient que 2 articles n’encombre pas la barre du
            bas. Pour masquer entièrement un rayon, décochez-le dans la configuration du catalogue.
          </p>
        </div>
      </details>
    </div>

    <div class="probes" data-tile-scale inert aria-hidden="true" bind:this={probes}>
      <div class="probe grid-probe" bind:this={gridProbe}>
        {#if sampleTile !== null}
          <div class="row-probe" bind:this={rowProbe}>
            <Tile
              product={sampleTile}
              nameSizePx={NAME_SIZE_MIN_PX}
              {primaryCode}
              showPrice={draftedFlag('ui.show_grid_prices', presentation.show_grid_prices ?? true)}
              onpick={() => {}}
            />
          </div>
        {/if}
      </div>
      <div class="probe calibration-probe" bind:this={calibrationProbe}></div>
      <div class="probe viewport-probe" bind:this={viewportProbe}></div>
    </div>
  </Panel>
</div>

<style>
  .pages {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .setting-row {
    padding: 0.75rem 0;
    border-top: 1px solid var(--border-soft);
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .setting-row.first {
    padding-top: 0;
    border-top: none;
  }

  .setting-row > :global(.toggle) {
    border-top: none;
    padding: 0.25rem 0;
  }

  .setting-label-wrap {
    margin: 0;
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.5rem;
  }

  .setting-label {
    font-size: 1.0625rem;
    font-weight: 700;
    color: var(--ink);
  }

  code {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 0.875rem;
    color: var(--ink-secondary);
    background: var(--waiting-wash);
    padding: 0.0625rem 0.375rem;
    border-radius: var(--radius-inner);
  }

  .fact {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: var(--ink);
  }

  .muted {
    margin: 0;
    color: var(--ink-secondary);
    font-size: 0.9375rem;
  }

  .columns {
    display: flex;
    flex-wrap: wrap;
    gap: 0.375rem;
    margin-top: 0.25rem;
  }

  .column {
    display: inline-flex;
    gap: 0.375rem;
    align-items: center;
    min-height: 2.75rem;
    min-width: 2.75rem;
    padding: 0 0.625rem;
    font-weight: 500;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--waiting-wash);
    color: var(--ink);
    cursor: pointer;
    transition:
      background-color var(--tap) var(--ease),
      border-color var(--tap) var(--ease);
  }

  .column[data-on='true'] {
    background: var(--action-wash);
    border-color: var(--action);
    font-weight: 700;
  }

  @media (hover: hover) {
    .column:hover {
      border-color: var(--ink-secondary);
    }
  }

  .column input {
    width: 1.125rem;
    height: 1.125rem;
    min-height: 0;
    flex: 0 0 auto;
    padding: 0;
    margin: 0;
    accent-color: var(--action);
  }

  .grid-preview-box {
    margin-top: 0.375rem;
    padding: 0.875rem 1rem;
    background: var(--surface-subtle);
    border-radius: var(--radius-sm);
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    font-size: 0.9375rem;
  }

  .grid-preview-box p {
    margin: 0;
  }

  .input-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 0.75rem;
    margin-top: 0.25rem;
  }

  .num-short {
    min-height: 2.75rem;
    width: 7.5rem;
    padding: 0 0.75rem;
    font: inherit;
    font-variant-numeric: inherit;
    color: var(--ink);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }

  .input-unit {
    font-size: 1rem;
    color: var(--ink-secondary);
  }

  .help-toggle summary {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 2.75rem;
    padding: 0 0.375rem 0 0;
    font-size: 0.9375rem;
    font-weight: 600;
    color: var(--action);
    cursor: pointer;
    list-style: none;
  }

  .help-toggle summary::-webkit-details-marker {
    display: none;
  }

  .help-toggle summary::before {
    content: '▸';
    font-size: 0.875rem;
  }

  .help-toggle[open] summary::before {
    content: '▾';
  }

  .help-body {
    padding: 0.75rem 1rem;
    background: var(--surface-subtle);
    border-radius: var(--radius-sm);
    font-size: 0.9375rem;
    color: var(--ink-secondary);
  }

  .help-body p {
    margin: 0;
  }

  .probes {
    position: relative;
    height: 0;
    overflow: hidden;
  }

  .probe {
    position: absolute;
    top: 0;
    left: 0;
    visibility: hidden;
    pointer-events: none;
  }

  .grid-probe {
    display: grid;
    width: calc(100vw - var(--touch-gap) * 2);
    grid-auto-rows: minmax(var(--tile-height), auto);
    gap: var(--touch-gap);
    align-content: start;
  }

  .calibration-probe {
    width: var(--tile-min);
  }

  .viewport-probe {
    height: calc(
      100vh - var(--banner-height) - var(--category-height) - var(--status-height) -
        var(--touch-gap) * 2
    );
  }
</style>
