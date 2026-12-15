<script lang="ts">
  import Act from '../components/Act.svelte'
  import Field from '../components/Field.svelte'
  import Panel from '../components/Panel.svelte'
  import Subtabs from '../components/Subtabs.svelte'
  import * as api from '../lib/api'
  import type { Draft } from '../lib/draft.svelte'
  import { faultOf } from '../lib/faults'
  import { frenchInteger } from '../lib/format'
  import { dotsAt, refusalOf } from '../lib/preview'
  import type { Admin } from '../lib/session.svelte'
  import { numberTyped } from '../lib/typed-values'

  /**
   * The Label page of §14.4, and the one screen of the whole product that makes a setting
   * adjustable WITHOUT PRINTING.
   *
   * The preview is a PNG rendered by the SAME engine as the print path (A2), so the
   * offset is baked into the bitmap and is looked at rather than read: a 203 dpi setting
   * is not checked by reading a number, it is checked by seeing whether the text falls
   * inside the die-cut.
   *
   * What the route takes, exactly. `GET /admin/api/label/preview.png` reads `template`,
   * `template` and `demo` (`internal/web/devices.go`) and nothing else — the pricing grid is
   * always the station's own: a « two tiers » switch rendered La Coope's grid on every
   * station and was removed on 08/11/2026 (neutrality). The template is
   * therefore the one being EDITED here — it travels in the address — while the offsets
   * are those of the configuration IN SERVICE, recomposed into the geometry by
   * `templatesFor` (`cmd/openscale/serve.go`). The ±1 dot arrows write into the draft, so
   * the image does not move under them: this page says which offsets the image carries,
   * announces the gap for as long as the draft differs, and asks for the image again the
   * moment a save lands.
   *
   * The EAN-13 symbol shows up deliberately truncated: not a defect but an accepted
   * trade-off (ADR-003), a conforming symbol not fitting on 40 × 25 mm along with the
   * five text fields.
   */
  interface Props {
    admin: Admin
    draft: Draft
  }

  const { admin, draft }: Props = $props()

  /**
   * The template key, spelled the way the DOCUMENT spells it.
   *
   * `printer.template` is a field of `PrinterConfig`, not an entry of `printer.options`
   * (`internal/domain/config.go`), and control 29 names `printer.template` when it
   * refuses. Written under `printer.options`, the field read empty on a correctly
   * configured station, the fault of control 29 could never be paired with it, and every
   * keystroke added an option the service does not read.
   */
  const TEMPLATE = 'printer.template'

  /** The two offset keys, spelled once. */
  const OFFSET_X = 'printer.options.offset_x'
  const OFFSET_Y = 'printer.options.offset_y'

  /** The one key a cooperative's own gabarit lives under. */
  const CUSTOM_TEMPLATE = 'printer.custom_template'

  /** Which self-test to print (§8.6). */
  type SelfTest = 'alignment' | 'ruler'

  /** The two self-tests this page offers, and what each button says. */
  const SELF_TESTS: { what: SelfTest; label: string }[] = [
    { what: 'alignment', label: 'Imprimer la mire d’alignement' },
    { what: 'ruler', label: 'Imprimer la réglette' },
  ]

  /** One offset, in printer dots. */
  interface Offset {
    x: number
    y: number
  }

  type LabelTab = 'preview' | 'template'

  let tab = $state<LabelTab>('preview')
  let lastFaultMarker = ''

  /** Forces the browser to ask for the image again: the URL has to change to do so. */
  let nonce = $state(1)
  let demo = $state(true)
  /** Why the preview is missing, in French. Empty while the image is on screen. */
  let refusal = $state('')
  /** The offsets the image on screen carries, or null while they are not known. */
  let served = $state<Offset | null>(null)
  /** Which self-test is printing right now, or an empty string. */
  let printing = $state<SelfTest | ''>('')
  /**
   * The shipped gabarit « Partir du gabarit livré » (decision 12) copies, or null before
   * `GET /admin/api/label/geometry` has answered.
   */
  let starter = $state<Record<string, unknown> | null>(null)
  /**
   * The bound control 38 leaves on all four sides of the template IN SERVICE
   * (ADR-063), or null exactly when the route does not know it either — a station that
   * has not answered yet, or a template whose geometry is unusable. The safest floor in
   * that case is zero, never a negative number this screen made up.
   */
  let bounds = $state<{ min_x: number; max_x: number; min_y: number; max_y: number } | null>(
    null,
  )

  /**
   * The same value as {@link served}, OUTSIDE reactivity.
   *
   * The effect below writes `served`; comparing against `served` inside it would make the
   * effect depend on what it writes. This mirror is what keeps the comparison honest and
   * the effect free of itself.
   */
  let lastServed: Offset | null = null
  /** True while the station is being asked what the image carries. Outside reactivity too. */
  let asking = false

  /**
   * The same role as {@link lastServed}, for {@link bounds}/{@link starter}: the
   * config object last asked for, OUTSIDE reactivity so the effect that fetches it does
   * not depend on what it is about to overwrite.
   */
  let lastGeometryConfig: unknown = null

  const template = $derived(draft.text(TEMPLATE))
  const source = $derived(api.previewURL(template, demo, nonce))
  /**
   * Has the configuration arrived?
   *
   * Until it has, `draft.set` silently drops what is written into a document that is not
   * there yet, and `draft.number` answers zero for every key. A settings page does not
   * guess: it waits, and it says so.
   */
  const configRead = $derived(draft.config !== null)
  const offsetX = $derived(draft.number(OFFSET_X))
  const offsetY = $derived(draft.number(OFFSET_Y))
  const faultX = $derived(faultOf(draft, OFFSET_X))
  const faultY = $derived(faultOf(draft, OFFSET_Y))
  const staleSentence = $derived(staleSentenceOf())
  /** True while an act of this page is in flight: the print buttons disarm. */
  const busy = $derived(admin.busy || printing !== '')
  /**
   * The lowest offset each axis accepts, in dots.
   *
   * Control 38 refuses `offset < bounds.min_*` WHATEVER the template
   * (`internal/domain/config.go`) — ZERO only on a template whose geometry leaves no
   * margin, weighing_identical among them (Review Focus: la Coope ne bouge pas). Falling
   * back to zero while {@link bounds} is unknown is the SAFEST floor: a negative one
   * invented here would arm an arrow this screen cannot be sure control 38 accepts.
   */
  const floorX = $derived(bounds?.min_x ?? 0)
  const floorY = $derived(bounds?.min_y ?? 0)
  /** Whether the document already carries a cooperative's own gabarit. */
  const hasCustomTemplate = $derived(draft.value(CUSTOM_TEMPLATE) !== undefined)
  const previewAlert = $derived(
    faultX !== '' ||
      faultY !== '' ||
      faultOf(draft, 'printer.options.darkness') !== '' ||
      faultOf(draft, 'printer.options.speed') !== '' ||
      faultOf(draft, 'printer.options.copies') !== '',
  )
  const templateAlert = $derived(faultOf(draft, TEMPLATE) !== '')

  $effect(() => {
    const marker = [
      faultX,
      faultY,
      faultOf(draft, TEMPLATE),
      faultOf(draft, 'printer.options.darkness'),
      faultOf(draft, 'printer.options.speed'),
      faultOf(draft, 'printer.options.copies'),
    ].join('|')
    if (marker.replace(/\|/gu, '') !== '' && marker !== lastFaultMarker) {
      if (templateAlert && !previewAlert) tab = 'template'
      else if (previewAlert) tab = 'preview'
    }
    lastFaultMarker = marker
  })

  /**
   * Reads the offsets the preview actually renders, and refreshes the image when they
   * change.
   *
   * A CLEAN draft is, by definition, the configuration in service: that is the only
   * moment where this page knows what the route renders without asking the station. It
   * comes back on every save — `dirty` falls back to false and the document is replaced
   * by the one the station applied — which is exactly when the image has to be requested
   * again, and when a nudge finally becomes visible.
   *
   * The FIRST reading asks for nothing: the `<img>` has just been mounted on that very
   * address, and bumping the nonce here cost a second round trip to redraw the same
   * bitmap at every single mount of the page.
   *
   * A DIRTY draft is the case this effect used to walk away from, and App.svelte unmounts
   * this page on every navigation: going to « Règles » and coming back left the screen
   * showing « 1 dot » beside an image carrying 0, without a word. The document has been
   * written over, so the offsets in service cannot be read from it — they are read from
   * the station, on the open route that serves them.
   */
  $effect(() => {
    if (draft.config === null) return
    if (draft.dirty) {
      if (lastServed === null) void askWhatTheImageCarries()
      return
    }
    const inService: Offset = { x: draft.number(OFFSET_X), y: draft.number(OFFSET_Y) }
    if (lastServed !== null && lastServed.x === inService.x && lastServed.y === inService.y) {
      return
    }
    const first = lastServed === null
    lastServed = inService
    served = inService
    if (!first) refresh()
  })

  /**
   * Asks the station which offsets it is rendering, and says nothing rather than guessing.
   *
   * `GET /admin/api/config` is open (`internal/web/server.go`) and serves the
   * configuration IN SERVICE — the very one the preview draws. It is read here and NOT
   * through `draft.load`, which would throw away what the operator has typed. A station
   * that does not answer leaves {@link served} null, and the banner then says it does not
   * know: an invented zero would be a figure this screen made up.
   */
  async function askWhatTheImageCarries(): Promise<void> {
    if (asking) return
    asking = true
    try {
      const body = await api.fetchConfig()
      const inService: Offset = {
        x: dotsAt(body.config, OFFSET_X),
        y: dotsAt(body.config, OFFSET_Y),
      }
      lastServed = inService
      served = inService
    } catch {
      // Nothing readable came back. The banner says so, which is all that is known.
    } finally {
      asking = false
    }
  }

  /**
   * Reads the starting point and the bound, at the SAME moment as the image and for the
   * same reason: both describe the configuration IN SERVICE, so both are read at the
   * opening of this page — WHATEVER the draft's own dirty state, because this route
   * reads the STATION, not the document, and App.svelte remounts this page on every
   * navigation onto whatever the shared draft already carries — and again after every
   * save (`draft.config` is then a fresh object; `set` mutates the same object in place,
   * so nothing else moves this identity).
   *
   * The image is asked for again on every reading past the FIRST one, exactly for the
   * reason {@link askWhatTheImageCarries}'s own effect already is: a save can put a
   * fresh template IN SERVICE — the button below writes one — without moving a single
   * offset, and that effect's own comparison would then see the same two numbers and
   * say nothing. Without this, « Partir du gabarit livré » followed by a save left the
   * 422 « gabarit inconnu » on screen under a paragraph that promises the opposite.
   */
  $effect(() => {
    if (draft.config === null) return
    if (draft.config === lastGeometryConfig) return
    const first = lastGeometryConfig === null
    lastGeometryConfig = draft.config
    void fetchGeometry()
    if (!first) refresh()
  })

  /**
   * Asks the station for the shipped gabarit and the bound of the template in service,
   * and says NOTHING when it does not answer.
   *
   * A station that cannot be read leaves {@link starter} and {@link bounds} null: the
   * floor then falls back to zero (the safest one, never a negative number this screen
   * invented) and the button that copies {@link starter} stays disarmed — there is
   * nothing to copy. Unlike {@link askWhatTheImageCarries}, this failure is not worth a
   * banner: it changes nothing an operator was looking at a moment ago.
   */
  async function fetchGeometry(): Promise<void> {
    try {
      const body = await api.fetchLabelGeometry()
      starter = body.starter
      bounds = body.offset_bounds
    } catch {
      // Le plancher le plus prudent reste zéro ; rien à annoncer, voir ci-dessus.
    }
  }

  /**
   * Copies the shipped gabarit into the draft, under its own name, and selects it
   * (decision 12). It writes into the DOCUMENT, like every other field of this page: the
   * copy goes through the save and its 47 controls like any setting (ADR-033), it does
   * not reach the station on its own.
   *
   * Disarmed while the document already carries a cooperative's own gabarit: this button
   * never overwrites it (Review Focus).
   */
  function applyStarterTemplate(): void {
    if (starter === null || hasCustomTemplate) return
    draft.set(CUSTOM_TEMPLATE, starter)
    draft.set(TEMPLATE, String(starter.name))
    refresh()
  }

  /**
   * Moves one offset by one dot, and never below the floor.
   *
   * It does NOT ask for the image again, and that is the whole point of this page's
   * repair: the route renders the configuration in service, so re-requesting would cost a
   * round trip to redraw the very same bitmap — which is what made four arrows look
   * broken. What changes on screen is the announced gap; the image follows on save.
   *
   * Of the two bounds of control 38, this page disarms the arrow only at the FLOOR
   * ({@link floorX}/{@link floorY}, read from `GET /admin/api/label/geometry`,
   * ADR-063): the ceiling still comes back as a fault of §11.3 on
   * `PUT /admin/api/config`, with the admissible maximum written in its sentence, and
   * that sentence is displayed beside the arrow that caused it. The preview cannot carry
   * it either: it renders the offsets IN SERVICE, which have already passed control
   * 38, so it has nothing to refuse about the draft.
   *
   * @param path - the key to move, `printer.options.offset_x` or `…offset_y`.
   * @param step - the number of dots, +1 or -1.
   * @param floor - the lowest value this axis accepts, {@link floorX} or {@link floorY}.
   */
  function nudge(path: string, step: number, floor: number): void {
    const next = draft.number(path) + step
    if (next < floor) return
    draft.set(path, next)
  }

  /** Asks the browser for the image again. */
  function refresh(): void {
    nonce += 1
    refusal = ''
  }

  /**
   * Says why the preview is missing — with the ENGINE's sentence whenever it can.
   *
   * NOTHING is written before that answer comes back. Posting the fallback sentence up
   * front accused the station of a refusal it had not uttered, and left that accusation on
   * screen when the second request came back with a perfectly rendered image.
   *
   * @param url - the address that failed, kept to drop an answer that arrived too late.
   */
  async function explain(url: string): Promise<void> {
    const sentence = await refusalOf(url)
    // A newer request has already replaced the image: its refusal, or its success, is the
    // one that counts.
    if (url !== source) return
    refusal = sentence
  }

  /**
   * What the screen owes the operator while the draft and the image may disagree.
   *
   * Empty when they agree — which is the nominal case — so that nothing is said for the
   * sake of saying it. Not empty when the offsets in service are UNKNOWN and the document
   * has been edited: « I do not know yet » is the only true thing to say there, and it is
   * worth more than a silence that lets a figure on screen pass for the one on the label.
   */
  function staleSentenceOf(): string {
    if (served === null) {
      if (!draft.dirty) return ''
      return (
        'Cet écran ne sait pas encore quel décalage l’image ci-dessous porte : elle rend le ' +
        'décalage ENREGISTRÉ, et la configuration a été modifiée sans être enregistrée. ' +
        'Enregistrez-la pour que les deux coïncident.'
      )
    }
    if (served.x === offsetX && served.y === offsetY) return ''
    return (
      `L’image ci-dessous porte le décalage ENREGISTRÉ : ${dots(served.x)} en horizontal, ` +
      `${dots(served.y)} en vertical. Le réglage en cours vaut ${dots(offsetX)} et ` +
      `${dots(offsetY)} — enregistrez la configuration pour le voir sur l’étiquette.`
    )
  }

  /** An offset as it is read out loud: « 0 dot », « 1 dot », « 2 dots ». */
  function dots(value: number): string {
    return `${frenchInteger(value)} dot${Math.abs(value) >= 2 ? 's' : ''}`
  }

  /**
   * Writes a number the operator typed, and writes NOTHING when the field is empty.
   *
   * `Number('')` is 0. Clearing « Exemplaires » therefore wrote `copies: 0` — a station
   * that prints nothing at all, saved by a keystroke that looked like an erasure rather
   * than an edit. An emptied field keeps what the file holds.
   *
   * @param path - the key to write.
   * @param typed - what the field carries, exactly as it was typed.
   */
  function writeNumber(path: string, typed: string): void {
    const value = numberTyped(typed)
    if (value === null) return
    draft.set(path, value)
  }

  /**
   * Prints one of the self-tests of §8.6 — a PROTECTED act that costs a label.
   *
   * `POST /admin/api/printer/test` is in the guarded table of `internal/web/server.go`.
   * Passed through `admin.run`, an expired session answered a bare 401 in the banner: no
   * password panel, no replay, and a volunteer left in front of a printer that had not
   * moved. `admin.protect` asks for the password AT THE MOMENT OF ACTING and passes the
   * call a second time.
   *
   * @param what - which of the two self-tests.
   */
  async function selfTest(what: SelfTest): Promise<void> {
    if (busy) return
    printing = what
    try {
      const done = await admin.protect(() => api.printerSelfTest(what))
      if (done === null) return
      admin.notice = done.message
      await admin.refresh()
    } finally {
      printing = ''
    }
  }
</script>

<div class="pages">
  <Subtabs
    label="Sections Étiquettes"
    items={[
      { id: 'preview', label: 'Aperçu & impression', alert: previewAlert },
      { id: 'template', label: 'Gabarit & design', expert: true, alert: templateAlert },
    ]}
    active={tab}
    onchange={(id) => (tab = id as LabelTab)}
  />

  <div class="subpanel" hidden={tab !== 'preview'}>
    <Panel
      title="Aperçu et centrage sur le papier (40 × 25 mm)"
      note="L’image porte le gabarit en cours d’édition, mais le décalage ENREGISTRÉ — si le texte déborde un peu d’un bord, décalez-le d’un point à la fois puis enregistrez."
    >
      {#if staleSentence !== ''}
        <p class="stale" data-preview-stale>{staleSentence}</p>
      {/if}

      <div class="preview">
        <div class="sheet">
          <img
            src={source}
            alt="Aperçu de l’étiquette telle qu’elle serait imprimée"
            onload={() => (refusal = '')}
            onerror={() => void explain(source)}
          />
          {#if refusal !== ''}
            <p class="refused" data-preview-refused>{refusal}</p>
          {/if}
        </div>

        <div class="nudges">
          <p class="axis">
            <span>Décalage horizontal</span>
            <strong data-offset-x>{dots(offsetX)}</strong>
          </p>
          <div class="pair">
            <Act
              label="← 1 dot"
              disabled={!configRead || offsetX <= floorX}
              onrun={() => nudge(OFFSET_X, -1, floorX)}
            />
            <Act
              label="1 dot →"
              disabled={!configRead}
              onrun={() => nudge(OFFSET_X, 1, floorX)}
            />
          </div>
          {#if faultX !== ''}
            <p class="fault" data-fault-offset-x>{faultX}</p>
          {/if}

          <p class="axis">
            <span>Décalage vertical</span>
            <strong data-offset-y>{dots(offsetY)}</strong>
          </p>
          <div class="pair">
            <Act
              label="↑ 1 dot"
              disabled={!configRead || offsetY <= floorY}
              onrun={() => nudge(OFFSET_Y, -1, floorY)}
            />
            <Act
              label="1 dot ↓"
              disabled={!configRead}
              onrun={() => nudge(OFFSET_Y, 1, floorY)}
            />
          </div>
          {#if faultY !== ''}
            <p class="fault" data-fault-offset-y>{faultY}</p>
          {/if}

          <p class="bound">
            Marge du gabarit : jusqu’à {dots(-floorX)} en horizontal, {dots(-floorY)} en vertical.
          </p>

          <label class="check">
            <input type="checkbox" bind:checked={demo} onchange={() => refresh()} />
            <span>Valeurs de démonstration</span>
          </label>

          {#if !configRead}
            <p class="waiting" data-reading>
              Lecture de la configuration en cours… les flèches attendent qu’elle soit arrivée.
            </p>
          {/if}

          <div class="actions">
            {#each SELF_TESTS as test (test.what)}
              <Act
                act={test.what}
                label={test.label}
                protected
                busy={printing === test.what}
                disabled={busy}
                onrun={() => void selfTest(test.what)}
              />
            {/each}
          </div>
          <p class="cost">
            Chaque appui sort une étiquette pour de bon : le mot de passe est demandé au moment
            d’imprimer, et l’impression repart d’elle-même une fois la session ouverte.
          </p>
        </div>
      </div>

      <details class="help-toggle">
        <summary>Pourquoi le code-barres est-il coupé en hauteur ?</summary>
        <div class="help-body">
          <p class="truncation">
            Le symbole code-barres est volontairement tronqué : un symbole conforme n’entre pas
            sur 40 × 25 mm avec les cinq champs texte. Ce n’est pas un défaut de rendu et il n’y
            a rien à corriger.
          </p>
          <p class="absent" data-diagnose-absent>
            Le détail chiffré du symbole — largeur de module, modules rendus, modules attendus —
            n’est pas servi par ce poste. Cet écran n’affiche pas un chiffre qu’il aurait deviné.
          </p>
        </div>
      </details>
    </Panel>

    <Panel
      title="Qualité d’impression et papier"
      note="Règle le contraste thermique sur votre lot de rouleaux."
    >
      <div class="fields-grid">
        <Field
          label="Noircissement"
          path="printer.options.darkness"
          kind="number"
          unit="sur 15"
          value={draft.text('printer.options.darkness')}
          hint="Trop bas, l’étiquette pâlit ; trop haut, le code-barres bave et la caisse ne le lit plus."
          fault={faultOf(draft, 'printer.options.darkness')}
          disabled={!configRead}
          onchange={(value) => writeNumber('printer.options.darkness', value)}
        />
        <Field
          label="Vitesse d’impression"
          path="printer.options.speed"
          kind="number"
          unit="pouces/s"
          value={draft.text('printer.options.speed')}
          hint="Réduire si l’encre bave ou saute sur un rouleau épais."
          fault={faultOf(draft, 'printer.options.speed')}
          disabled={!configRead}
          onchange={(value) => writeNumber('printer.options.speed', value)}
        />
        <Field
          label="Exemplaires par pesée"
          path="printer.options.copies"
          kind="number"
          unit="étiquette(s)"
          value={draft.text('printer.options.copies')}
          hint="Laissez 1 pour un adhérent au comptoir (2 seulement si une étiquette part en fiche de suivi)."
          fault={faultOf(draft, 'printer.options.copies')}
          disabled={!configRead}
          onchange={(value) => writeNumber('printer.options.copies', value)}
        />
      </div>
    </Panel>
  </div>

  <div class="subpanel" hidden={tab !== 'template'}>
    <div class="expert-caution">
      <strong>Mise en page (design) de l’étiquette.</strong> Par défaut, OpenScale utilise le
      gabarit livré 40 × 25 mm déjà calé pour les douchettes. Ne touchez au gabarit personnalisé
      que si votre coopérative utilise un autre format de rouleau.
    </div>

    <Panel
      title="Gabarit d’étiquette utilisé"
      note="Choisit la disposition des zones (nom, poids, deux tarifs, date et code-barres)."
    >
      <Field
        label="Gabarit"
        path={TEMPLATE}
        value={template}
        hint="weighing_identical est le gabarit de production ; le gabarit de la coopérative porte le nom écrit dans printer.custom_template."
        fault={faultOf(draft, TEMPLATE)}
        disabled={!configRead}
        onchange={(value) => {
          draft.set(TEMPLATE, value)
          refresh()
        }}
      />
      <div class="starter">
        <Act
          label="Partir du gabarit livré"
          kind="write"
          disabled={!configRead || starter === null || hasCustomTemplate}
          onrun={applyStarterTemplate}
        />
        <p class="starter-help">
          {hasCustomTemplate
            ? 'Un gabarit de coopérative est déjà présent dans la configuration : ce bouton ne l’écrase pas. Retirez-le du document avant de repartir du gabarit livré.'
            : 'Copie le gabarit livré dans la configuration, sous le nom cooperative, et le choisit. Ajustez-le ensuite dans le document, puis enregistrez : l’aperçu le montre après l’enregistrement.'}
        </p>
      </div>
    </Panel>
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

  .expert-caution {
    padding: 0.875rem 1.125rem;
    background: var(--surface-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: 1rem;
    color: var(--ink-secondary);
  }

  .expert-caution strong {
    color: var(--ink);
  }

  .stale {
    margin: 0 0 0.75rem;
    padding: 0.5rem 0.75rem;
    background: var(--warning-wash);
    border-left: 0.375rem solid var(--warning);
    border-radius: var(--radius-sm);
    font-size: 1rem;
  }

  .preview {
    display: flex;
    flex-wrap: wrap;
    gap: 1.5rem;
    align-items: flex-start;
  }

  .sheet {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    min-width: 0;
    padding: 1rem;
    background: var(--waiting-wash);
    border: 1px solid var(--border-soft);
    border-radius: var(--radius);
  }

  /* Keep exact crisp pixels at 203 dpi while fitting cleanly on 1024px+ viewports. */
  img {
    width: min(100%, 28rem);
    max-width: 100%;
    image-rendering: pixelated;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    box-shadow: var(--shadow-1);
  }

  .refused {
    margin: 0;
    padding: 0.5rem 0.75rem;
    background: var(--fault-wash);
    border-left: 0.375rem solid var(--fault);
    border-radius: var(--radius-sm);
    font-size: 1rem;
  }

  .nudges {
    flex: 1 1 16rem;
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
    min-width: 0;
  }

  .axis {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    align-items: baseline;
    margin: 0;
    font-size: 1rem;
  }

  .pair {
    display: flex;
    flex-wrap: wrap;
    gap: var(--touch-gap);
  }

  .fault {
    margin: 0;
    padding: 0.375rem 0.75rem;
    background: var(--fault-wash);
    border-left: 0.25rem solid var(--fault);
    border-radius: var(--radius-sm);
    font-size: 0.9375rem;
    color: var(--ink);
  }

  .check {
    display: flex;
    gap: 0.625rem;
    align-items: center;
    min-height: 2.75rem;
    font-size: 1rem;
    cursor: pointer;
  }

  .check input {
    width: 1.25rem;
    height: 1.25rem;
    flex: 0 0 auto;
    accent-color: var(--action);
  }

  .fields-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 18rem), 1fr));
    gap: 0.75rem 1.75rem;
  }

  .help-toggle {
    margin-top: 0.75rem;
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

  .truncation,
  .absent,
  .waiting,
  .bound,
  .cost,
  .starter-help {
    margin: 0;
    font-size: 0.9375rem;
    color: var(--ink-secondary);
  }

  .absent {
    margin-top: 0.5rem;
  }

  .starter {
    margin-top: 0.75rem;
  }

  .starter-help {
    margin-top: 0.5rem;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--touch-gap);
    margin-top: 0.25rem;
  }
</style>
