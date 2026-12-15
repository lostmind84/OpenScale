<script lang="ts">
  import { fetchCatalog } from '../../lib/api'
  import { ALL_CATEGORIES, filterProducts, type Catalog, type Product } from '../../lib/catalog'
  import Act from '../components/Act.svelte'
  import CatalogSourcePanel from '../components/CatalogSourcePanel.svelte'
  import DecisionsInForcePanel from '../components/DecisionsInForcePanel.svelte'
  import FindingsPanel from '../components/FindingsPanel.svelte'
  import ImportHistoryPanel from '../components/ImportHistoryPanel.svelte'
  import Inventory from '../components/Inventory.svelte'
  import LockBadge from '../components/LockBadge.svelte'
  import Panel from '../components/Panel.svelte'
  import Subtabs from '../components/Subtabs.svelte'
  import * as api from '../lib/api'
  import { decisionActs, decisionSentence, waiverTyped } from '../lib/decisions'
  import type { Draft } from '../lib/draft.svelte'
  import type { FindingDTO, HealthDTO, ImportDTO, ReloadDTO } from '../lib/dto'
  import { frenchInteger } from '../lib/format'
  import { productNameOf, type ReadState } from '../lib/read-state'
  import { ReloadWatch } from '../lib/reload.svelte'
  import type { Admin } from '../lib/session.svelte'
  import { matchTally, withdrawnSentence } from '../lib/tally'

  /**
   * Catalog and product-level decisions console, split across three task tabs:
   * products/waivers, CSV imports/anomalies, and automatic catalog source.
   */
  interface Props {
    admin: Admin
    draft: Draft
    health: HealthDTO
    initialTab?: 'products' | 'import' | 'source'
  }

  const { admin, draft, health, initialTab = 'products' }: Props = $props()

  type CatalogTab = 'products' | 'import' | 'source'

  const MATCHES_SHOWN = 20

  const NOT_WEIGHABLE_CODES = [
    'NO_BARCODE',
    'PREPACKAGED_PRODUCT',
    'INTERNAL_CODE_NOT_WEIGHABLE',
  ]

  let tab = $state<CatalogTab>('products')
  let lastInitialTab = ''

  let imports = $state<ImportDTO[]>([])
  let findings = $state<FindingDTO[]>([])
  let served = $state<Catalog | null>(null)
  const products = $derived<Product[]>(served?.products ?? [])

  let query = $state('')
  let chosenID = $state('')
  let reason = $state('')
  let waiver = $state('')
  let dropping = $state(false)
  let report = $state('')
  let working = $state('')
  let historyState = $state<ReadState>('loading')
  let namesState = $state<ReadState>('loading')

  const busy = $derived(admin.busy || working !== '')

  const anomalies = $derived(findings.filter((finding) => finding.issue === 'anomaly'))
  const neutral = $derived(
    findings.filter((finding) => NOT_WEIGHABLE_CODES.includes(finding.code)),
  )
  const mismatches = $derived(findings.filter((finding) => finding.code === 'UNIT_MISMATCH'))

  const sourceHasFault = $derived(draft.faults.some((fault) => fault.field.startsWith('catalog.')))

  let lastFaultMarker = ''

  $effect(() => {
    if (initialTab !== lastInitialTab) {
      lastInitialTab = initialTab
      tab = initialTab
    }
  })

  $effect(() => {
    const marker = draft.faults
      .filter((fault) => fault.field.startsWith('catalog.'))
      .map((fault) => fault.field)
      .join(',')
    if (marker !== '' && marker !== lastFaultMarker) {
      tab = 'source'
    }
    lastFaultMarker = marker
  })

  const names = $derived(
    new Map(products.map((product): [string, string] => [product.id, product.name])),
  )

  const found = $derived(
    query === '' ? [] : filterProducts(products, ALL_CATEGORIES, query),
  )
  const matches = $derived(found.slice(0, MATCHES_SHOWN))
  const matchesSaid = $derived(matchTally(matches.length, found.length))

  const decisions = $derived(
    [...health.decisions].sort((a, b) => b.decided_at.localeCompare(a.decided_at)),
  )

  const chosenDecision = $derived(
    chosenID === '' ? null : (decisions.find((d) => d.product_id === chosenID) ?? null),
  )

  const offeredInForce = $derived(chosenDecision === null ? true : chosenDecision.offered)
  const waiverInForce = $derived(chosenDecision?.min_weight_g ?? null)
  const typedWaiver = $derived(waiverTyped(waiver))
  const motive = $derived(reason.trim())
  const acts = $derived(
    decisionActs({ motive, offeredInForce, waiverInForce, typedWaiver }),
  )

  const withdrawnCount = $derived(health.catalog?.products_withdrawn_count ?? 0)
  const previousImport = $derived(
    imports.find(
      (record) =>
        health.catalog !== null && record.id < health.catalog.id && record.result === 'applied',
    ) ?? null,
  )
  const withdrawnSaid = $derived(
    withdrawnSentence(withdrawnCount, previousImport?.occurred_at ?? ''),
  )

  let shownImportID: number | null | undefined

  $effect(() => {
    const id = health.catalog?.id ?? null
    if (id === shownImportID) return
    shownImportID = id
    void load()
  })

  const reloadWatch = new ReloadWatch()

  $effect(() => {
    reloadWatch.observe(health)
  })

  async function load(): Promise<void> {
    const shown = health.catalog_findings_id
    const history = await admin.load(() => api.fetchImports(shown === 0 ? undefined : shown))
    if (history === null) {
      historyState = 'unread'
    } else {
      imports = history.imports
      findings = history.findings
      historyState = 'read'
    }
    const catalog = await admin.load(() => fetchCatalog())
    if (catalog === null) {
      namesState = 'unread'
      return
    }
    served = catalog
    namesState = 'read'
  }

  async function guarded<T extends { message: string }>(
    label: string,
    action: () => Promise<T>,
  ): Promise<T | null> {
    working = label
    reloadWatch.forget()
    try {
      const done = await admin.protect(action)
      if (done === null) return null
      admin.notice = done.message
      await admin.refresh()
      return done
    } finally {
      working = ''
    }
  }

  async function reloadCatalog(): Promise<void> {
    const answer: ReloadDTO | null = await guarded('reload', api.reloadCatalogAsExpert)
    if (answer !== null) reloadWatch.begin(answer)
  }

  function nameOf(id: string): string {
    return productNameOf(
      names.get(id),
      namesState,
      'Nom inconnu : le catalogue n’a pas pu être lu',
    )
  }

  function choose(id: string): void {
    chosenID = id
    reason = ''
    const grams = decisions.find((d) => d.product_id === id)?.min_weight_g ?? null
    waiver = grams === null ? '' : String(grams)
  }

  async function setOffered(offered: boolean): Promise<void> {
    if (chosenID === '') return
    const id = chosenID
    const grams = waiverInForce
    const text = motive
    const written = await guarded('offered', () =>
      api.saveDecision(id, { offered, min_weight_g: grams, reason: text }),
    )
    if (written !== null) reason = ''
  }

  async function setWaiver(grams: number | null): Promise<void> {
    if (chosenID === '') return
    const id = chosenID
    const offered = offeredInForce
    const text = motive
    const written = await guarded(grams === null ? 'waiver-off' : 'waiver', () =>
      api.saveDecision(id, { offered, min_weight_g: grams, reason: text }),
    )
    if (written !== null) reason = ''
  }

  async function importFile(file: File | null | undefined): Promise<void> {
    dropping = false
    if (file === null || file === undefined) return
    report = ''
    working = 'import'
    try {
      const record = await admin.protect(() => api.importCatalog(file))
      if (record === null) return
      report =
        `${file.name} : ${frenchInteger(record.rows_read_count)} lignes lues, ` +
        `${frenchInteger(record.weighable_count)} pesables. ` +
        (record.reason === ''
          ? 'Le fichier est déposé ; son résultat s’inscrira dans l’historique des imports.'
          : record.reason)
      admin.notice = `${file.name} est déposé sur le poste.`
      await admin.refresh()
    } finally {
      working = ''
    }
  }

  function dropCSV(event: DragEvent): void {
    event.preventDefault()
    dropping = false
    const file = event.dataTransfer?.files.item(0)
    if (busy) {
      report =
        `${file?.name ?? 'Ce fichier'} n’a pas été déposé : un acte est déjà en cours sur ` +
        'cette page. Réessayez quand il aura répondu.'
      return
    }
    void importFile(file)
  }

  function chooseCSV(chooser: HTMLInputElement): void {
    const file = chooser.files?.item(0)
    chooser.value = ''
    void importFile(file)
  }
</script>

<div class="pages">
  <Subtabs
    label="Sections de Catalogue et Produits"
    items={[
      { id: 'products', label: 'Produits & dérogations' },
      { id: 'import', label: 'Import & anomalies' },
      { id: 'source', label: 'Source automatique', alert: sourceHasFault },
    ]}
    active={tab}
    onchange={(id) => (tab = id as CatalogTab)}
  />

  <div class="subpanel" hidden={tab !== 'products'}>
    <Panel
      title="Décider d’un produit"
      note="Retirer un produit et l’autoriser à peser moins sont deux décisions séparées : l’une n’efface pas l’autre."
    >
      <label class="search" for="product-search">Chercher un produit</label>
      <input
        id="product-search"
        type="search"
        bind:value={query}
        placeholder="ail, tomme, œufs…"
      />
      {#if query !== ''}
        <p class="fact muted" data-tally="matches">{matchesSaid}</p>
        <div class="scroll" data-rows="matches">
          <ul class="rows">
            {#each matches as product (product.id)}
              <li>
                <button type="button" class="pick" onclick={() => choose(product.id)}>
                  {product.name}
                </button>
                <span class="id">{product.id}</span>
                <span class="value">{product.unit_price_text}{product.price_suffix}</span>
              </li>
            {/each}
          </ul>
        </div>
        <p class="fact muted">
          Un produit retiré de la grille ne se trouve plus ici : il se reprend dans
          « Décisions en vigueur », plus bas.
        </p>
      {/if}

      {#if chosenID !== ''}
        <div class="decision" data-decision={chosenID}>
          <p class="fact">
            Produit choisi : <strong>{nameOf(chosenID)}</strong> ({chosenID})
          </p>
          <p class="fact muted" data-in-force>
            En vigueur : {chosenDecision === null
              ? 'aucune décision — ce produit suit les règles générales'
              : decisionSentence(chosenDecision)}
          </p>

          <label for="decision-reason">
            Motif — exigé par le poste pour toute décision qu’il enregistre, et ce qui la rendra
            lisible dans six mois, par quelqu’un qui n’était pas là
          </label>
          <input id="decision-reason" type="text" bind:value={reason} />
          {#if motive === ''}
            <p class="fact muted" data-motive-needed>
              Sans motif, le poste refuse la décision. Le seul acte qui s’en passe est celui qui
              EFFACE la décision en vigueur : proposer de nouveau un produit qui ne porte aucune
              dérogation.
            </p>
          {/if}

          <div class="act-block">
            <p class="what">Ce produit est-il proposé dans la grille ?</p>
            <div class="actions">
              {#if offeredInForce}
                <Act
                  act="offered"
                  kind="destructive"
                  label="Ne plus proposer ce produit"
                  protected
                  busy={working === 'offered'}
                  disabled={busy || !acts.canWithdraw}
                  onrun={() => void setOffered(false)}
                />
              {:else}
                <Act
                  act="offered"
                  kind="write"
                  label="Le proposer de nouveau"
                  protected
                  busy={working === 'offered'}
                  disabled={busy || !acts.canOfferAgain}
                  onrun={() => void setOffered(true)}
                />
              {/if}
            </div>
          </div>

          <div class="act-block">
            <label for="decision-waiver">
              Autoriser ce produit à peser moins que la limite générale, en grammes
            </label>
            <input
              id="decision-waiver"
              type="number"
              min="1"
              value={waiver}
              oninput={(event) => (waiver = event.currentTarget.value)}
            />
            <div class="actions">
              <Act
                act="waiver"
                kind="write"
                label="Enregistrer la dérogation"
                protected
                busy={working === 'waiver'}
                disabled={busy || !acts.canSaveWaiver}
                onrun={() => void setWaiver(typedWaiver)}
              />
              {#if waiverInForce !== null}
                <Act
                  act="waiver-off"
                  kind="write"
                  label="Retirer la dérogation"
                  protected
                  busy={working === 'waiver-off'}
                  disabled={busy || !acts.canDropWaiver}
                  onrun={() => void setWaiver(null)}
                />
              {/if}
            </div>
            <p class="fact muted">
              La dérogation s’enregistre seule : elle ne remet pas dans la grille un produit
              qui en a été retiré, et retirer un produit n’efface pas sa dérogation.
            </p>
          </div>
        </div>
      {/if}
    </Panel>

    <DecisionsInForcePanel {decisions} {nameOf} onchoose={choose} />
  </div>

  <div class="subpanel" hidden={tab !== 'import'}>
    <Panel title="Dernier import">
      {#if health.catalog === null}
        <p class="fact">Aucun import enregistré sur ce poste.</p>
      {:else}
        <Inventory record={health.catalog} motives={health.catalog_motives} />
      {/if}
      <p class="fact muted" data-source>
        {health.catalog_source === null
          ? 'Aucune source de catalogue publiée par ce poste.'
          : 'Source : ' + health.catalog_source.label}
      </p>
      {#if reloadWatch.sentence !== ''}
        <p class="fact" data-reload>{reloadWatch.sentence}</p>
      {/if}
      <div class="actions">
        <Act
          act="reload"
          kind="write"
          label="Recharger le catalogue"
          protected
          busy={working === 'reload'}
          disabled={busy}
          onrun={() => void reloadCatalog()}
        />
        <Act
          act="quarantine"
          kind="destructive"
          label="Oublier la quarantaine"
          protected
          busy={working === 'quarantine'}
          disabled={busy}
          onrun={() => void guarded('quarantine', api.forgetQuarantine)}
        />
      </div>
      <details class="help-toggle">
        <summary>À quoi sert « Oublier la quarantaine » ?</summary>
        <div class="help-body">
          <p>
            « Oublier la quarantaine » fait relire un fichier que le poste avait écarté : c’est le
            seul geste de cette page qui puisse remettre en service un catalogue refusé.
          </p>
        </div>
      </details>
    </Panel>

    <Panel
      title="Déposer un catalogue"
      note="Glissez le fichier CSV ici, ou choisissez-le. Il passe par le même chemin que le fichier du producteur."
    >
      {#if report !== ''}
        <p class="fact" data-report>{report}</p>
      {/if}
      <div
        class="drop"
        class:dropping
        class:working={working === 'import'}
        role="group"
        aria-label="Zone de dépôt du catalogue"
        ondragover={(event) => {
          event.preventDefault()
          if (busy) return
          dropping = true
        }}
        ondragleave={() => (dropping = false)}
        ondrop={dropCSV}
      >
        <p>
          Déposez ici le fichier <code>{health.state.catalog_file}</code>
          <LockBadge />
        </p>
        <label class="choose touch-target">
          {working === 'import' ? 'Import en cours…' : 'Choisir un fichier'}
          <input
            type="file"
            accept=".csv,text/csv"
            disabled={busy}
            onchange={(event) => chooseCSV(event.currentTarget)}
          />
        </label>
      </div>
      <p class="fact muted">
        Ce dépôt remplace toute la grille par le fichier apporté : il change ce que le poste
        vend, et le mot de passe est donc demandé au moment du dépôt.
      </p>
    </Panel>

    <FindingsPanel
      title="Anomalies à corriger dans Odoo"
      note="Chaque ligne porte le nom du produit, son numéro dans le CSV, son motif et la valeur fautive."
      list="anomalies"
      state={historyState}
      findings={anomalies}
      singular="anomalie"
      plural="anomalies"
      none="Aucune anomalie sur le dernier import."
      remedy="Corrigez celles-ci dans Odoo : l’import suivant ne signalera que ce qui reste."
    />

    <FindingsPanel
      title="Unités divergentes"
      note="Le produit reste proposé : le code-barres fait foi, seul le libellé du prix est faux."
      list="mismatches"
      state={historyState}
      findings={mismatches}
      singular="unité divergente"
      plural="unités divergentes"
      none="Aucune unité divergente sur le dernier import."
    />

    <FindingsPanel
      title="Produits non pesables"
      note="Un inventaire, pas une liste d’erreurs : ces produits portent déjà leur code-barres et n’ont aucune raison d’être pesés."
      list="not-weighable"
      state={historyState}
      findings={neutral}
      singular="produit non pesable"
      plural="produits non pesables"
      none="Aucun produit non pesable sur le dernier import."
    />

    <Panel
      title="Produits retirés depuis l’import précédent"
      note="Un produit absent du nouveau fichier est marqué retiré à sa date, jamais supprimé."
    >
      {#if health.catalog === null}
        <p class="fact">Aucun import enregistré : rien n’a encore pu être retiré.</p>
      {:else if withdrawnCount === 0}
        <p class="fact">Aucun produit retiré par le dernier import.</p>
      {:else}
        <p class="fact" data-withdrawn>{withdrawnSaid}</p>
        <p class="fact muted">
          Ils restent enregistrés avec leur historique : une étiquette déjà collée reste
          lisible en caisse, et un produit qui revient dans un prochain fichier retrouve sa
          tuile. Ce poste n’en publie encore que le nombre — leurs noms se lisent dans Odoo,
          en comparant avec l’export précédent.
        </p>
      {/if}
    </Panel>

    <ImportHistoryPanel {imports} state={historyState} />
  </div>

  <div class="subpanel" hidden={tab !== 'source'}>
    <CatalogSourcePanel {draft} station={health.station} />
  </div>
</div>

<style>
  .pages,
  .subpanel {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .subpanel[hidden] {
    display: none;
  }

  .fact {
    margin: 0.5rem 0;
    font-size: 1rem;
  }

  .muted {
    color: var(--ink-secondary);
    font-size: 0.9375rem;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--touch-gap);
    margin: 0.875rem 0 0;
  }

  .help-toggle {
    margin-top: 0.5rem;
  }

  .help-toggle summary {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 2.75rem;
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

  .scroll {
    max-height: 24rem;
    overflow: auto;
    border: 1px solid var(--border-soft);
    border-radius: var(--radius-sm);
    background: var(--bg);
  }

  .rows {
    margin: 0;
    padding: 0 0.75rem;
    list-style: none;
  }

  .rows li {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    align-items: baseline;
    padding: 0.375rem 0;
    border-top: 1px solid var(--border);
    font-size: 1rem;
  }

  .rows li:first-child {
    border-top: none;
  }

  .id,
  .value {
    color: var(--ink-secondary);
  }

  .what {
    font-weight: 700;
  }

  .pick {
    height: 2.75rem;
    padding: 0 0.5rem;
    font-weight: 700;
    color: var(--ink);
    text-decoration: underline;
    border-radius: var(--radius-sm);
    transition: background-color var(--tap) var(--ease);
  }

  @media (hover: hover) {
    .pick:hover:not(:disabled) {
      background: var(--surface);
    }
  }

  .search,
  label {
    display: block;
    margin-top: 0.5rem;
    font-size: 1.0625rem;
    font-weight: 700;
  }

  input {
    min-height: 2.75rem;
    width: 100%;
    max-width: 30rem;
    padding: 0 0.75rem;
    font: inherit;
    font-variant-numeric: inherit;
    color: var(--ink);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }

  .decision {
    margin-top: 0.75rem;
    padding-top: 0.75rem;
    border-top: 1px solid var(--border-soft);
  }

  .act-block {
    margin-top: 1rem;
    padding: 0.875rem 1rem 1rem;
    background: var(--surface-subtle);
    border-radius: var(--radius);
  }

  .act-block .what {
    margin: 0;
    font-size: 1.0625rem;
    font-weight: 700;
  }

  .drop {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 1.25rem;
    border: 2px dashed var(--border);
    border-radius: var(--radius);
    background: var(--surface-subtle);
    transition:
      border-color var(--tap) var(--ease),
      background-color var(--tap) var(--ease);
  }

  .drop.dropping {
    border-color: var(--focus);
    background: var(--waiting-wash);
  }

  .drop.working {
    border-color: var(--waiting);
    background: var(--waiting-wash);
  }

  .drop p {
    margin: 0;
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    font-size: 1.0625rem;
  }

  .choose {
    display: inline-flex;
    align-items: center;
    margin: 0;
    padding: 0 1.25rem;
    font-size: 1.0625rem;
    font-weight: 700;
    color: var(--surface);
    background: var(--danger);
    border: 1px solid var(--danger);
    border-radius: var(--radius-sm);
    box-shadow: var(--shadow-1);
    cursor: pointer;
    transition:
      transform var(--tap) var(--ease),
      border-color var(--tap) var(--ease);
  }

  .choose:active {
    transform: scale(0.975);
  }

  @media (prefers-reduced-motion: reduce) {
    .choose:active {
      transform: none;
    }
  }

  @media (hover: hover) {
    .choose:hover {
      filter: brightness(0.92);
    }
  }

  .choose input {
    display: none;
  }
</style>
