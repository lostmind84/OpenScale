<script lang="ts">
  import Banner from './components/Banner.svelte'
  import CategoryBar from './components/CategoryBar.svelte'
  import ContainerPad from './components/ContainerPad.svelte'
  import FullScreen from './components/FullScreen.svelte'
  import Grid from './components/Grid.svelte'
  import SearchField from './components/SearchField.svelte'
  import SearchPanel from './components/SearchPanel.svelte'
  import StatusBar from './components/StatusBar.svelte'
  import TarePad from './components/TarePad.svelte'
  import * as api from './lib/api'
  import { ALL_CATEGORIES, chips, filterProducts, visibleProducts, type Product } from './lib/catalog'
  import { catalogStamp } from './lib/format'
  import { hardwareIsHealthy } from './lib/health'
  import { Session } from './lib/session.svelte'
  import { ulid } from './lib/ulid'

  /** The client screen: one grid, one banner, two bottom bars, nothing modal. */
  const session = new Session()

  let activeCategory = $state(ALL_CATEGORIES)
  let query = $state('')
  /** True once the search key has been used to reveal the field with nothing typed yet. */
  let typedOpen = $state(false)
  /** The field shows as soon as either something is typed or it was opened empty. */
  const fieldVisible = $derived(query !== '' || typedOpen)
  /** The tile disabled from the validated click until the stream answers (§14.3). */
  let busyID = $state<string | null>(null)
  let busySinceRevision = $state(-1)
  /** Maximum digits typed on the tare pad (matches domain.MaxWeight = 99 999 g). */
  const MAX_TARE_DIGITS = 5
  let tareEntry = $state<string | null>(null)
  let containerPadOpen = $state(false)
  let containerBusy = $state(false)
  let containerError = $state('')

  const catalog = $derived(session.catalog)
  const products = $derived(catalog === null ? [] : visibleProducts(catalog))
  const bar = $derived(catalog === null ? [] : chips(catalog))
  const shown = $derived(filterProducts(products, activeCategory, query))
  const colors = $derived.by(() => {
    const map: Record<string, string> = {}
    for (const c of catalog?.categories ?? []) map[c.code] = c.color
    return map
  })

  // Named `snapshot` and not `state`: a variable called `state` makes every
  // `$state` rune ambiguous with the `$store` prefix, and svelte-check says so.
  const snapshot = $derived(session.state)
  const settings = $derived(session.presentation)
  const touchMode = $derived(settings.touch_mode ?? false)
  const containerLabelEnabled = $derived(settings.container_label ?? false)
  const weightVisible = $derived(
    session.link.showWeight &&
      snapshot !== null &&
      snapshot.weight.available &&
      !snapshot.weight.expired,
  )
  const containerWeightReady = $derived(
    weightVisible && snapshot?.state !== 'idle' && (snapshot?.weight.gross_g ?? 0) > 0,
  )
  const healthy = $derived(hardwareIsHealthy(snapshot))
  /**
   * What the grid says when it has nothing to draw — and the four cases differ.
   *
   * « Aucun produit ne correspond » is true of a filter that matched nothing and
   * FALSE of a station whose catalog has not arrived: there is nothing to
   * correspond to, nobody typed anything, and the sentence sends a volunteer
   * looking for a search box. §14.4 fixes the wording of that second case, and
   * the name of the awaited file is DERIVED from the station number — never
   * written in a message.
   *
   * The third case is the one this station creates for itself: the file arrived and
   * everything it carried is hidden here. Announcing an awaited file would send a
   * volunteer looking for one that has been on the disk since the morning.
   */
  const empty = $derived.by(() => {
    if (session.catalogError !== '') {
      return { message: session.catalogError, hint: 'Le poste réessaie tout seul.' }
    }
    if (products.length > 0) {
      return { message: 'Aucun produit ne correspond.', hint: 'Effacez des lettres ou changez de rayon.' }
    }
    if (catalog !== null && catalog.products.length > 0) {
      const byUnitOnly = catalog.products.every((p) => p.mode === 'by_unit')
      return {
        message:
          byUnitOnly && !settings.show_by_unit_products
            ? 'Aucun produit à montrer : ce poste masque les produits vendus à l’unité, et le catalogue reçu ne contient que ceux-là.'
            : 'Aucun produit à montrer : les réglages d’affichage de ce poste masquent tout ce qu’il a reçu.',
        hint: 'Le fichier est bien arrivé : prévenez un responsable, c’est un réglage de ce poste qui vide la grille.',
      }
    }
    // The name comes from the service, which derives it from catalog.options.file_name:
    // composing it here would name a file nobody reads as soon as a cooperative chose
    // its own. Empty only before the first state, or against a service that predates it.
    const file = snapshot?.catalog_file ?? ''
    return {
      message:
        file !== ''
          ? `Catalogue vide. En attente du fichier ${file}.`
          : 'Catalogue vide. En attente du fichier du poste.',
      hint: 'Prévenez un responsable : aucun produit ne peut être pesé.',
    }
  })

  /** The tile a refusal points at: an orange ribbon, and the grid stays visible. */
  const rejectedID = $derived(snapshot?.state === 'rejected' ? (snapshot.product?.id ?? null) : null)

  /**
   * The two states that take the WHOLE screen, and the only ones (§14.3).
   *
   * Derived once and read twice — by the keyboard guard and by the template
   * below — so that a state added to one can never be forgotten by the other.
   */
  const screenTaken = $derived(
    snapshot?.state === 'faulted' || snapshot?.state === 'out_of_service',
  )

  /**
   * The states in which a tile is still IN HAND, and therefore still ringed.
   *
   * `succeeded` is not one of them, and that is the whole point: the label has come
   * out, the sale is over, and the acknowledgement §14.3 asks for is in the banner
   * and on the paper. Ringing the tile after the fact left it green until the bag
   * was taken off the plate — which on a station without a scale, and on any
   * station whose customer walks away, is forever.
   */
  const HOLDING: readonly string[] = [
    'product_armed',
    'weight_present',
    'weight_stable',
    'awaiting_stability',
    'validating',
    'printing',
  ]
  const selectedID = $derived(
    snapshot !== null && HOLDING.includes(snapshot.state) ? (snapshot.product?.id ?? null) : null,
  )

  /** When the catalog on screen was imported, shown permanently (§14.3, ADR-053). */
  const catalogAt = $derived(catalogStamp(catalog?.updated_at ?? ''))

  $effect(() => {
    session.start()
    return () => session.stop()
  })

  // The tile is re-enabled by the STREAM, not by the HTTP answer: what the customer
  // must see acknowledged is the state of the station, not the acceptance of a POST.
  $effect(() => {
    const revision = session.state?.revision ?? -1
    if (busyID !== null && revision > busySinceRevision) {
      busyID = null
      busySinceRevision = -1
    }
  })

  $effect(() => {
    if (!containerLabelEnabled && containerPadOpen) {
      containerPadOpen = false
      containerError = ''
    }
  })

  /**
   * One tap, one label — including by unit.
   *
   * The key is generated HERE, on the validated click, and the Hub keeps the last 32:
   * a double tap prints once (§4, failure test 15).
   */
  async function pick(product: Product): Promise<void> {
    if (busyID !== null) return
    busyID = product.id
    busySinceRevision = session.state?.revision ?? -1
    try {
      const accepted = await api.weigh({
        product_id: product.id,
        tare_g: session.state?.weight.tare_g ?? 0,
        units: 1,
        manual_weight_g: 0,
        seen_weight_g: session.state?.weight.gross_g ?? 0,
        measurement_seq: session.state?.weight.seq ?? 0,
        key: ulid(),
      })
      if (!accepted) {
        // An immediate unaccepted reply (e.g. ReweighCooldown HTTP 200) emits no SSE
        // revision bump, so the tile must unlock right away.
        busyID = null
        busySinceRevision = -1
      }
    } catch {
      // The stream is what says whether anything happened; a failed POST only
      // means this tap did not reach the station, so the tile comes back.
      busyID = null
      busySinceRevision = -1
    }
  }

  /** Asks for the last label again. One reprint, and the label says RÉIMPRESSION. */
  async function reprint(): Promise<void> {
    const jobID = session.state?.reprint.job_id
    if (jobID === undefined || jobID === '') return
    await api.reprint(jobID, ulid())
  }

  /** Clears the query and hides the field. Closing IS the clearing (§14.3-3). */
  function clearQuery(): void {
    query = ''
    typedOpen = false
  }

  /** Reveals the search bar/keyboard, or closes it again on a second tap in touch mode. */
  function openTyped(): void {
    if (touchMode && fieldVisible) {
      clearQuery()
      return
    }
    typedOpen = true
  }

  /** A single match: Enter weighs it, physical keyboard or click alike. */
  function pickIfSingleMatch(): void {
    const only = shown.length === 1 ? shown[0] : undefined
    if (only !== undefined) void pick(only)
  }

  /** Toggles the tare pad anchored under the banner. */
  function toggleTare(): void {
    tareEntry = tareEntry === null ? '' : null
    if (tareEntry !== null) {
      containerPadOpen = false
      containerError = ''
    }
  }

  /** Toggles the empty-container confirmation bar anchored under the banner. */
  function toggleContainer(): void {
    if (!containerLabelEnabled) return
    containerPadOpen = !containerPadOpen
    containerError = ''
    if (containerPadOpen) tareEntry = null
  }

  /** Submits a barcode-free container label request using the displayed gross weight. */
  async function confirmContainerLabel(): Promise<void> {
    if (
      containerBusy ||
      !containerLabelEnabled ||
      snapshot?.state === 'printing' ||
      !containerWeightReady
    ) {
      return
    }
    const gross = snapshot?.weight.gross_g ?? 0
    containerBusy = true
    containerError = ''
    try {
      const result = await api.containerLabel({ seen_weight_g: gross, key: ulid() })
      if (result.accepted) {
        containerPadOpen = false
      } else {
        containerPadOpen = true
        containerError =
          result.message !== ''
            ? result.message
            : 'Impression refusée. Vérifiez le contenant et recommencez.'
      }
    } catch {
      containerPadOpen = true
      containerError = 'Impression impossible pour le moment. Réessayez.'
    } finally {
      containerBusy = false
    }
  }

  /** Appends one digit to the tare entry, stripping a sole leading zero. */
  function appendTareDigit(digit: string): void {
    if (tareEntry === null) return
    const base = tareEntry === '0' ? '' : tareEntry
    if (base.length >= MAX_TARE_DIGITS) return
    tareEntry = base + digit
  }

  /** Submits the typed tare in grams and closes the pad. */
  async function confirmTare(): Promise<void> {
    const raw = tareEntry
    if (raw === null) return
    const grams = raw === '' ? 0 : Number.parseInt(raw, 10)
    tareEntry = null
    if (!Number.isFinite(grams) || grams < 0) return
    try {
      await api.tare(grams)
    } catch {
      /* The SSE stream is the single source of truth for the active tare. */
    }
  }

  /** Routes physical keyboard keys to the open tare pad instead of search. */
  function handleTareKey(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
      event.preventDefault()
      tareEntry = null
      return
    }
    if (event.key === 'Backspace') {
      event.preventDefault()
      tareEntry = (tareEntry ?? '').slice(0, -1)
      return
    }
    if (event.key === 'Enter') {
      if (
        event.target instanceof HTMLElement &&
        event.target.closest('[aria-label="Tare en grammes"] .actions button') !== null
      ) {
        return
      }
      event.preventDefault()
      void confirmTare()
      return
    }
    if (/^[0-9]$/.test(event.key)) {
      event.preventDefault()
      appendTareDigit(event.key)
    }
  }

  /**
   * Global PHYSICAL keyboard listener: works in both mouse mode and touch mode
   * whenever a physical keyboard is attached. Ignored while a real `<input>` has
   * focus: SearchField then handles its own typing natively.
   *
   * Two things on this screen come BEFORE the grid, and typing must not reach
   * the search behind them:
   *
   *   - the tare pad is made of KEYS and not of an `<input>`, so keystrokes while
   *     it is open are routed to it directly (`0`-`9`, `Backspace`, `Enter`,
   *     `Escape`) instead of opening the search field over the entry in progress.
   *   - a full screen is the only moment this screen is TAKEN (§14.3): what is
   *     typed behind it has no addressee, and a volunteer who dismisses the
   *     fault would find the grid filtered by letters nobody meant for it.
   */
  function onGlobalKey(event: KeyboardEvent): void {
    if (event.metaKey || event.ctrlKey || event.altKey) return
    if (document.querySelector('[data-admin]') !== null) return
    if (event.target instanceof Element && event.target.closest('[data-admin]') !== null) return
    if (
      event.target instanceof HTMLElement &&
      (event.target.tagName === 'INPUT' ||
        event.target.tagName === 'TEXTAREA' ||
        event.target.tagName === 'SELECT')
    ) {
      return
    }
    if (screenTaken) return
    if (tareEntry !== null) {
      handleTareKey(event)
      return
    }
    if (containerPadOpen) {
      if (event.key === 'Escape') {
        event.preventDefault()
        containerPadOpen = false
        containerError = ''
        return
      }
      if (event.key === 'Enter') {
        if (
          event.target instanceof HTMLElement &&
          event.target.closest('[aria-label="Étiquette contenant"] button') !== null
        ) {
          return
        }
        event.preventDefault()
        void confirmContainerLabel()
      }
      return
    }
    if (event.key === 'Escape') {
      event.preventDefault()
      clearQuery()
      return
    }
    if (event.key === 'Backspace') {
      event.preventDefault()
      query = query.slice(0, -1)
      return
    }
    if (event.key === 'Enter') {
      pickIfSingleMatch()
      return
    }
    if (event.key.length !== 1) return
    if (!/[a-zA-Z0-9 ]/.test(event.key)) return
    if (event.key === ' ' && query === '') return
    event.preventDefault()
    query += event.key
  }

  $effect(() => {
    window.addEventListener('keydown', onGlobalKey)
    return () => window.removeEventListener('keydown', onGlobalKey)
  })

  /**
   * Loads the administration bundle, lazily, into this same window (§14.1).
   *
   * `mountAdmin` refuses a second mount BY ITSELF, and releases that refusal when the
   * screen closes. A guard kept here instead — as ADR-032 first shipped — never released,
   * so the key answered exactly once per page load: after one trip to the administration
   * and back, the way in was dead for good.
   */
  async function openAdmin(): Promise<void> {
    containerPadOpen = false
    containerError = ''
    tareEntry = null
    const module = await import('./admin/mount')
    module.mountAdmin(document.body)
  }
</script>

<main class="screen">
  <Banner
    {snapshot}
    showWeight={session.link.showWeight}
    linkBanner={session.link.banner}
    taring={tareEntry !== null}
    {containerLabelEnabled}
    labelingContainer={containerPadOpen}
    ontare={toggleTare}
    oncontainer={toggleContainer}
  />

  {#if containerPadOpen && containerLabelEnabled}
    <ContainerPad
      grossG={snapshot?.weight.gross_g ?? 0}
      weightAvailable={containerWeightReady}
      busy={containerBusy || snapshot?.state === 'printing'}
      errorMessage={containerError}
      oncancel={() => {
        containerPadOpen = false
        containerError = ''
      }}
      onconfirm={() => void confirmContainerLabel()}
    />
  {/if}

  {#if tareEntry !== null}
    <TarePad
      grams={tareEntry}
      ondigit={appendTareDigit}
      onclear={() => (tareEntry = '')}
      oncancel={() => (tareEntry = null)}
      onconfirm={() => void confirmTare()}
    />
  {/if}

  <Grid
    products={shown}
    {colors}
    primaryCode={catalog?.pricing.primary_code ?? ''}
    tierAbbrev={Object.fromEntries((catalog?.pricing.tiers ?? []).map((t) => [t.code, t.abbrev]))}
    {selectedID}
    {rejectedID}
    {busyID}
    showPrices={settings.show_grid_prices}
    gridColumns={settings.grid_columns}
    {touchMode}
    loading={catalog === null && session.catalogError === ''}
    emptyMessage={empty.message}
    emptyHint={empty.hint}
    onpick={pick}
  />

  {#if fieldVisible}
    {#if touchMode}
      <SearchPanel
        {query}
        matches={shown.length}
        onquery={(q) => (query = q)}
        onclose={clearQuery}
      />
    {:else}
      <SearchField
        {query}
        onquery={(q) => (query = q)}
        onclose={clearQuery}
        onenter={pickIfSingleMatch}
      />
    {/if}
  {/if}

  <CategoryBar
    chips={bar}
    active={activeCategory}
    searchFieldOpen={fieldVisible}
    onselect={(code) => (activeCategory = code)}
    onopensearch={openTyped}
  />

  <StatusBar
    label={snapshot?.last_label ?? null}
    available={snapshot?.reprint.available ?? false}
    {catalogAt}
    productCount={products.length}
    appVersion={catalog?.app_version ?? ''}
    {healthy}
    onreprint={reprint}
    onadmin={openAdmin}
  />

  <!-- Les deux seules prises de l'écran entier, et `screenTaken` les compte
       toutes les deux pour la garde clavier plus haut. -->
  {#if snapshot?.state === 'faulted'}
    <FullScreen
      title="Poste indisponible"
      detail={snapshot.message?.text ?? 'Prévenez un responsable.'}
      code={snapshot.fault_code}
      action={{ label: 'J’ai compris', run: () => void api.dismiss() }}
    />
  {:else if snapshot?.state === 'out_of_service'}
    <FullScreen
      title="Poste hors service"
      detail="Ce poste ne peut pas peser. Prévenez un responsable."
      code={snapshot.fault_code}
    />
  {/if}
</main>

<style>
  .screen {
    display: flex;
    flex-direction: column;
    height: 100%;
    /*
     * The four bands keep their height and the grid takes what is left, which is
     * why each of them declares `flex: 0 0 auto` and the grid `min-height: 0`.
     * Left to the default `flex-shrink: 1`, the overflow of a 331 tile grid is
     * spent on the elements that must not move: the banner loses its weight
     * display and the two PERMANENT bars of §14.3 are squeezed to nothing.
     */
    overflow: hidden;
  }
</style>
