import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { flushSync, mount, unmount } from 'svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Screen from '../src/admin/pages/Screen.svelte'
import { Draft } from '../src/admin/lib/draft.svelte'
import { Admin } from '../src/admin/lib/session.svelte'
import { GRID_COLUMNS_AUTO, gridTemplateColumns } from '../src/lib/grid'
import { nominalHealth } from './fixtures/health'

/**
 * La page Écran client : comportement au comptoir et affichage de la grille (`ui.*`).
 *
 * Ces cinq réglages d'affichage ont quitté Poste et Catalogue pour vivre sur une page
 * dédiée, sans jamais relancer la source du catalogue quand on les modifie :
 *  - `ui.touch_mode` et `ui.container_label` ;
 *  - `ui.show_by_unit_products` et le décompte exact issu du catalogue en service ;
 *  - `ui.grid_columns` (Automatique = 0 ou 3..12) et les sondes réelles de grille ;
 *  - `ui.min_products_for_chip`.
 */

const HERE = dirname(fileURLToPath(import.meta.url))

/** La page elle-même, pour les garanties qui portent sur la source. */
const PAGE = readFileSync(resolve(HERE, '../src/admin/pages/Screen.svelte'), 'utf8')

let host: HTMLElement
let component: unknown

/** Ce que le banc a vu passer : la route, la méthode et le corps. */
interface Call {
  url: string
  method: string
  body: unknown
}

let calls: Call[] = []
/** Les produits que la route CLIENT sert : elle ne sert jamais un produit retiré. */
let catalogProducts: { id: string; name: string; search: string; mode: string }[] = []
/** Vrai quand la route CLIENT du catalogue ne répond pas. */
let catalogFails = false

beforeEach(() => {
  calls = []
  catalogProducts = []
  catalogFails = false
  host = document.createElement('div')
  document.body.appendChild(host)
  vi.stubGlobal('fetch', fakeFetch)
})

afterEach(() => {
  if (component !== undefined) unmount(component as Parameters<typeof unmount>[0])
  component = undefined
  host.remove()
  vi.unstubAllGlobals()
})

/** Les routes que cette page touche, et rien d'autre. */
function fakeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const url = String(input)
  const method = init?.method ?? 'GET'
  const raw = init?.body
  calls.push({ url, method, body: typeof raw === 'string' ? JSON.parse(raw) : raw })

  if (url === '/api/v1/catalog') {
    if (catalogFails) {
      return json({ code: '', message: 'Le catalogue n’est pas lisible.' }, 503)
    }
    return json({
      products: catalogProducts.map((product) => ({
        category_code: 'vegetables',
        unit_price_cents: 250,
        unit_price_text: '2,50',
        price_suffix: ' €/kg',
        image_url: '',
        prices: [{ code: 'A', text: '2,50' }],
        ...product,
      })),
      categories: [],
      tiers: [],
      pricing: { primary_code: 'A', primary_label: 'Adhérent', tiers: [] },
      presentation: {
        show_grid_prices: true,
        show_by_unit_products: false,
        grid_columns: 0,
        idle_timeout_s: 60,
        reprint_window_s: 120,
        sound: true,
      },
    })
  }
  if (url === '/admin/api/health') {
    return json(nominalHealth())
  }
  return json({ done: true, message: 'Fait.' })
}

/** Une réponse JSON, comme le service en écrit. */
function json(body: unknown, status = 200): Promise<Response> {
  return Promise.resolve(new Response(JSON.stringify(body), { status }))
}

/** Le bloc catalogue laissé intact quand on ne modifie que l'écran client. */
function localDropConfig(): Record<string, unknown> {
  return { catalog: { type: 'local_drop', options: {} } }
}

/** Monte la page sur un brouillon donné, et rend ce brouillon. */
function openWith(ui: Record<string, unknown> = {}): Draft {
  const admin = new Admin()
  const draft = new Draft(admin)
  draft.config = { ...localDropConfig(), ui }
  component = mount(Screen, { target: host, props: { draft } })
  flushSync()
  return draft
}

/** Laisse les lectures se terminer, puis met le DOM à jour. */
async function settle(): Promise<void> {
  for (let round = 0; round < 6; round += 1) {
    await new Promise((done) => setTimeout(done, 0))
    flushSync()
  }
}

/** Réduit les blancs et ramène toute apostrophe à une seule forme. */
function collapse(text: string): string {
  return text.replace(/\s+/gu, ' ').replace(/[’´`]/gu, "'").trim()
}

/** Le texte de la page entière, prêt à être cherché. */
function pageText(): string {
  return collapse(host.textContent ?? '')
}

/** Tape dans un champ, exactement comme un exploitant le fait. */
function type(selector: string, value: string): void {
  const field = host.querySelector<HTMLInputElement>(selector)
  if (field === null) throw new Error(`aucun champ ${selector}`)
  field.value = value
  field.dispatchEvent(new Event('input', { bubbles: true }))
  flushSync()
}

describe('le mode écran tactile (ui.touch_mode)', () => {
  it('reflète la configuration et bascule dans le brouillon sans enregistrer tout seul', () => {
    const draft = openWith({ touch_mode: false })

    const toggle = host.querySelector<HTMLInputElement>('[data-flag="ui.touch_mode"] input')
    expect(toggle, 'aucun interrupteur pour ui.touch_mode').not.toBeNull()
    expect(toggle?.checked).toBe(false)

    toggle?.click()
    flushSync()

    expect(draft.flag('ui.touch_mode')).toBe(true)
    expect(calls.some((call) => call.method === 'PUT')).toBe(false)
  })
})

describe('l’étiquette de contenant vide (ui.container_label)', () => {
  it('reflète la configuration et bascule dans le brouillon sans enregistrer tout seul', () => {
    const draft = openWith({ container_label: false })

    const toggle = host.querySelector<HTMLInputElement>('[data-flag="ui.container_label"] input')
    expect(toggle, 'aucun interrupteur pour ui.container_label').not.toBeNull()
    expect(toggle?.checked).toBe(false)

    toggle?.click()
    flushSync()

    expect(draft.flag('ui.container_label')).toBe(true)
    expect(calls.some((call) => call.method === 'PUT')).toBe(false)
  })
})

/**
 * Le panneau qui dit ce que la grille montre, et ce qu'elle ne montre pas.
 *
 * Sans le nombre RÉEL de produits concernés, l'écart entre « 331 pesables » de
 * l'inventaire et « 316 produits pesables » du bandeau client n'est explicable par
 * personne au téléphone. Ce nombre est donc DÉRIVÉ du catalogue en service : un chiffre
 * écrit en dur passerait un test de rendu sans broncher, et mentirait au premier import.
 */
describe('ce que la grille montre des produits vendus à l’unité', () => {
  /** Un catalogue en service : quinze produits à l'unité parmi des produits au poids. */
  function mixedCatalog(): void {
    catalogProducts = [
      ...Array.from({ length: 15 }, (_unused, index) => ({
        id: `u${String(index)}`,
        name: `MELON ${String(index)}`,
        search: `melon ${String(index)}`,
        mode: 'by_unit',
      })),
      ...Array.from({ length: 20 }, (_unused, index) => ({
        id: `w${String(index)}`,
        name: `TOMATE ${String(index)}`,
        search: `tomate ${String(index)}`,
        mode: 'by_weight',
      })),
    ]
  }

  it('écrit le réglage dans le brouillon, sans toucher au bloc catalogue', async () => {
    mixedCatalog()
    const draft = openWith()
    await settle()

    const box = host.querySelector<HTMLInputElement>('[data-flag="ui.show_by_unit_products"] input')
    expect(box, 'aucun interrupteur pour les produits vendus à l’unité').not.toBeNull()
    expect(box?.checked).toBe(false)

    box?.click()
    flushSync()

    expect(draft.flag('ui.show_by_unit_products')).toBe(true)
    expect(draft.config?.catalog).toEqual(localDropConfig().catalog)
  })

  it('compte les produits vraiment concernés par le dernier import', async () => {
    mixedCatalog()
    openWith()
    await settle()

    expect(pageText()).toContain("15 produits vendus à l'unité sont masqués sur ce poste")
  })

  it('dit qu’ils sont montrés quand le poste les montre', async () => {
    mixedCatalog()
    openWith({ show_by_unit_products: true })
    await settle()

    expect(pageText()).toContain("15 produits vendus à l'unité sont montrés dans la grille")
  })

  it('n’affirme aucun nombre quand le catalogue n’a pas pu être lu', async () => {
    catalogFails = true
    openWith()
    await settle()

    const said = pageText()
    expect(said).not.toMatch(/\d+ produits vendus à l'unité/u)
    expect(said).toContain("Le catalogue en service n'a pas pu être lu")
  })

  it('dit ce qu’un poste perd en masquant ces produits', async () => {
    mixedCatalog()
    openWith()
    await settle()

    expect(pageText()).toContain('sans jamais lire la balance')
  })
})

/**
 * Le nombre de colonnes de la grille, et la phrase qui dit ce qu'il donne.
 *
 * Ce qui se vérifie ici n'est PAS le compte : jsdom ne fait aucune mise en page — ni
 * `clamp()`, ni `auto-fill`, ni `gridTemplateColumns` résolu, ni `clientWidth` de sonde —
 * et les trois sondes de cette page répondent donc zéro, exactement comme `document.fonts`
 * est absent pour la grille du client. Ce qui se vérifie est le REPLI : la phrase se
 * réduit à ce qu'elle sait, et elle n'écrit jamais « 0 colonnes × 0 rangées ».
 */
describe('les colonnes de la grille, réglables sans cesser d’être automatiques', () => {
  /** Le groupe des onze choix, ou null quand la page ne le dessine pas. */
  function choices(): HTMLInputElement[] {
    return [
      ...host.querySelectorAll<HTMLInputElement>('[role="radiogroup"] input[name="grid-columns"]'),
    ]
  }

  /** Ce que la phrase chiffrée dit, ramenée à une seule forme d'apostrophe. */
  function countText(): string {
    return collapse(host.querySelector('[data-grid-count]')?.textContent ?? '')
  }

  it('offre exactement les valeurs que le noyau accepte, sans les recopier de tête', () => {
    const configGo = readFileSync(resolve(HERE, '../../internal/domain/config.go'), 'utf8')
    const bound = (name: string): number => {
      const found = new RegExp(String.raw`\b${name}\s*=\s*(\d+)`, 'u').exec(configGo)
      if (found === null) throw new Error(`${name} introuvable dans config.go`)
      return Number(found[1])
    }

    const declared = /GRID_COLUMNS_CHOICES = \[([\d, ]+)\]/u.exec(PAGE)?.[1]
    if (declared === undefined) throw new Error('GRID_COLUMNS_CHOICES introuvable dans la page')
    const offered = declared.split(',').map((n) => Number(n.trim()))

    const min = bound('MinGridColumns')
    const max = bound('MaxGridColumns')
    const expected = Array.from({ length: max - min + 1 }, (_, i) => min + i)
    expect(offered).toEqual(expected)

    expect(bound('GridColumnsAutomatic')).toBe(0)
    expect(offered).not.toContain(0)
  })

  it('offre onze choix visibles d’un coup, et non une glissière', async () => {
    openWith()
    await settle()

    expect(choices()).toHaveLength(11)
    expect(host.querySelector('input[type="range"]')).toBeNull()
    expect(pageText()).toContain('Automatique')
    expect(choices().map((box) => box.value)).toEqual([
      '0',
      '3',
      '4',
      '5',
      '6',
      '7',
      '8',
      '9',
      '10',
      '11',
      '12',
    ])
  })

  it('s’ouvre sur « Automatique » quand le fichier ne porte pas la clé', async () => {
    openWith()
    await settle()

    expect(choices()[0]?.checked).toBe(true)
    expect(choices().filter((box) => box.checked)).toHaveLength(1)
  })

  it('écrit le nombre choisi dans le brouillon, sans toucher au bloc catalogue', async () => {
    const draft = openWith({})
    await settle()

    const seven = choices().find((box) => box.value === '7')
    expect(seven, 'aucun choix à 7 colonnes').not.toBeUndefined()
    seven?.click()
    flushSync()

    expect(draft.number('ui.grid_columns')).toBe(7)
    expect(draft.config?.catalog).toEqual(localDropConfig().catalog)
  })

  it('revient à « Automatique » en écrivant zéro, et non en effaçant la clé', async () => {
    const draft = openWith({ grid_columns: 7 })
    await settle()

    choices()[0]?.click()
    flushSync()

    expect(draft.number('ui.grid_columns')).toBe(0)
  })

  it('relit le réglage en vigueur plutôt que de partir du premier choix', async () => {
    openWith({ grid_columns: 9 })
    await settle()

    expect(choices().find((box) => box.value === '9')?.checked).toBe(true)
    expect(choices().filter((box) => box.checked)).toHaveLength(1)
  })

  it('n’écrit jamais « 0 colonnes × 0 rangées » quand rien n’a pu être mesuré', async () => {
    openWith({ grid_columns: 7 })
    await settle()

    const said = countText()
    expect(said).not.toContain('0 colonnes')
    expect(said).not.toContain('0 rangées')
    expect(said).not.toMatch(/× 0/u)
    expect(said).not.toContain("tuiles d'un coup")
  })

  it('dit tout de même les 7 colonnes, qui sont le contrat et non une mesure', async () => {
    openWith({ grid_columns: 7 })
    await settle()

    expect(countText()).toContain('7 colonnes sur tous les écrans')
    expect(countText()).toContain('ne sait pas dire combien de rangées')
  })

  it('n’affirme aucun nombre sur « Automatique » quand rien n’a pu être mesuré', async () => {
    openWith()
    await settle()

    const said = countText()
    expect(said).toContain("la grille suit la largeur de l'écran")
    expect(said).toContain("sans qu'on y revienne")
    expect(said).not.toMatch(/\d+ colonnes ×/u)
  })

  it('ne prétend pas mesurer l’écran du poste depuis un portable', async () => {
    openWith()
    await settle()

    expect(host.querySelector('[data-other-screen]')).toBeNull()
  })

  it('porte la déclaration de grille du BROUILLON sur sa sonde, et pas une autre', () => {
    expect(PAGE).toContain("from '../../lib/grid'")
    expect(PAGE).toContain('gridBox.style.gridTemplateColumns = gridTemplateColumns(columns)')
    expect(gridTemplateColumns(GRID_COLUMNS_AUTO)).toBe(
      'repeat(auto-fill, minmax(var(--tile-min), 1fr))',
    )
    expect(gridTemplateColumns(7)).toBe('repeat(7, minmax(0, 1fr))')
  })

  it('lit les hauteurs des trois barres dans leurs jetons, jamais en pixels', () => {
    expect(PAGE).toMatch(
      /100vh - var\(--banner-height\) - var\(--category-height\) - var\(--status-height\)/u,
    )
    expect(PAGE).toContain('grid-auto-rows: minmax(var(--tile-height), auto)')
    expect(PAGE).toContain('width: var(--tile-min)')
  })

  it('mesure une TUILE et jamais un jeton de hauteur', () => {
    expect(PAGE).toContain('<Tile')
    expect(PAGE).toContain('offsetHeight')
    expect(PAGE).toMatch(/draftedFlag\(\s*'ui\.show_grid_prices',/u)
  })

  it('ne tombe pas sur un poste qui publie moins que ce que le contrat déclare', async () => {
    vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
      if (String(input) === '/api/v1/catalog') {
        return json({
          products: [{ id: 'p1', name: 'TOMATE', search: 'tomate', mode: 'by_weight' }],
        })
      }
      return fakeFetch(input, init)
    })
    openWith()
    await settle()

    expect(pageText()).toContain('Grille des produits')
    expect(host.querySelector('[data-grid-count]')).not.toBeNull()
  })

  it('n’écrit aucun plancher typographique en dur : il vient du module qui le déclare', () => {
    expect(PAGE).toContain('NAME_SIZE_MIN_PX')
    expect(PAGE).not.toMatch(/plancher de 1[468] px/u)
  })
})

/** Le seuil de puce (ADR-059), réglé juste à côté des colonnes de la grille. */
describe('le seuil de puce, réglable à côté des colonnes de la grille', () => {
  it('écrit le seuil tapé dans le brouillon, sans toucher au bloc catalogue', async () => {
    const draft = openWith({})
    await settle()

    type('#chip-threshold', '3')

    expect(draft.number('ui.min_products_for_chip')).toBe(3)
    expect(draft.config?.catalog).toEqual(localDropConfig().catalog)
  })

  it('relit le seuil en vigueur plutôt que d’afficher zéro', async () => {
    openWith({ min_products_for_chip: 7 })
    await settle()

    expect(host.querySelector<HTMLInputElement>('#chip-threshold')?.value).toBe('7')
  })
})

/** La phrase chiffrée, sur une mise en page FEINTE. */
describe('ce que la phrase dit quand le navigateur, lui, a répondu', () => {
  const LAYOUT = {
    tracks: Array.from({ length: 7 }, () => '260px').join(' '),
    rowGap: '8px',
    calibrationWidth: 352,
    viewportHeight: 700,
    rowHeight: 220,
    nameBoxWidth: 200,
    nameBoxHeight: 90,
  }

  let realLocation: PropertyDescriptor | undefined

  beforeEach(() => {
    const real = window.getComputedStyle.bind(window)
    vi.stubGlobal('getComputedStyle', (element: Element, pseudo?: string | null) => {
      if (element.classList.contains('grid-probe')) {
        return {
          gridTemplateColumns: LAYOUT.tracks,
          rowGap: LAYOUT.rowGap,
        } as unknown as CSSStyleDeclaration
      }
      return real(element as Element, pseudo)
    })
    Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
      configurable: true,
      get(this: HTMLElement): number {
        if (this.classList.contains('calibration-probe')) return LAYOUT.calibrationWidth
        if (this.classList.contains('name-box')) return LAYOUT.nameBoxWidth
        return 0
      },
    })
    Object.defineProperty(HTMLElement.prototype, 'clientHeight', {
      configurable: true,
      get(this: HTMLElement): number {
        if (this.classList.contains('viewport-probe')) return LAYOUT.viewportHeight
        if (this.classList.contains('name-box')) return LAYOUT.nameBoxHeight
        return 0
      },
    })
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', {
      configurable: true,
      get(this: HTMLElement): number {
        return this.classList.contains('row-probe') ? LAYOUT.rowHeight : 0
      },
    })
  })

  afterEach(() => {
    Reflect.deleteProperty(HTMLElement.prototype, 'clientWidth')
    Reflect.deleteProperty(HTMLElement.prototype, 'clientHeight')
    Reflect.deleteProperty(HTMLElement.prototype, 'offsetHeight')
    if (realLocation !== undefined) Object.defineProperty(window, 'location', realLocation)
    realLocation = undefined
  })

  function readFromTheLan(): void {
    realLocation = Object.getOwnPropertyDescriptor(window, 'location')
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { hostname: '192.168.1.20' },
    })
  }

  function hundredTiles(): void {
    catalogProducts = Array.from({ length: 100 }, (_unused, index) => ({
      id: `w${String(index)}`,
      name: `TOMATE ${String(index)}`,
      search: `tomate ${String(index)}`,
      mode: 'by_weight',
    }))
  }

  function countText(): string {
    return collapse(host.querySelector('[data-grid-count]')?.textContent ?? '')
  }

  it('dit les colonnes AVANT les rangées, et ce que cela fait de tuiles', async () => {
    hundredTiles()
    openWith({ grid_columns: 7 })
    await settle()

    expect(countText()).toContain("7 colonnes × 3 rangées — 21 tuiles d'un coup")
  })

  it('dit en combien d’écrans la grille entière tient', async () => {
    hundredTiles()
    openWith({ grid_columns: 7 })
    await settle()

    expect(countText()).toContain('Les 100 tuiles de la grille tiennent en 5 écrans.')
  })

  it('compte les tuiles que le BROUILLON montre, l’interrupteur d’à côté compris', async () => {
    catalogProducts = [
      ...Array.from({ length: 85 }, (_unused, index) => ({
        id: `w${String(index)}`,
        name: `TOMATE ${String(index)}`,
        search: `tomate ${String(index)}`,
        mode: 'by_weight',
      })),
      ...Array.from({ length: 15 }, (_unused, index) => ({
        id: `u${String(index)}`,
        name: `MELON ${String(index)}`,
        search: `melon ${String(index)}`,
        mode: 'by_unit',
      })),
    ]
    openWith({ grid_columns: 7 })
    await settle()

    expect(countText()).toContain('Les 85 tuiles de la grille tiennent en 5 écrans.')
  })

  it('dit sur « Automatique » ce que l’écran fait ET que ce n’est pas figé', async () => {
    hundredTiles()
    openWith({})
    await settle()

    const said = countText()
    expect(said).toContain('Automatique : 7 colonnes × 3 rangées sur cet écran.')
    expect(said).toContain("Un écran plus large en montrera davantage sans qu'on y revienne.")
  })

  it('ne nomme pas l’écran du poste quand la page est lue sur celui du poste', async () => {
    hundredTiles()
    openWith({ grid_columns: 7 })
    await settle()

    expect(host.querySelector('[data-other-screen]')).toBeNull()
  })

  it('dit que le compte vaut pour l’écran qu’on lit, quand ce n’est pas celui du poste', async () => {
    readFromTheLan()
    hundredTiles()
    openWith({ grid_columns: 7 })
    await settle()

    expect(collapse(host.querySelector('[data-other-screen]')?.textContent ?? '')).toBe(
      "Cet écran n'est pas celui du poste : ce compte vaut pour l'écran que vous lisez.",
    )
  })
})
