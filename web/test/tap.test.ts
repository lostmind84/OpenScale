import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { flushSync, mount, unmount } from 'svelte'
import { afterEach, describe, expect, it } from 'vitest'
import Grid from '../src/components/Grid.svelte'
import SearchPanel from '../src/components/SearchPanel.svelte'
import Tile from '../src/components/Tile.svelte'
import type { Product } from '../src/lib/catalog'
import { TAP_SLOP_PX } from '../src/lib/tap'
import { catalogFromExport } from './fixtures/odoo'

const products = catalogFromExport('flv.csv').products.slice(0, 12) as Product[]
const firstProduct = products[0] as Product
const secondProduct = products[1] as Product

let host: HTMLElement | null = null
let component: Record<string, unknown> | null = null

afterEach(() => {
  if (component !== null) unmount(component)
  host?.remove()
  component = null
  host = null
})

function pointer(type: string, init: PointerEventInit = {}): PointerEvent {
  return new PointerEvent(type, {
    bubbles: true,
    cancelable: true,
    isPrimary: true,
    button: 0,
    pointerId: 1,
    pointerType: 'touch',
    clientX: 100,
    clientY: 200,
    ...init,
  })
}

function mountTile(onpick: (product: Product) => void, touchMode = true): HTMLElement {
  host = document.createElement('div')
  document.body.appendChild(host)
  component = mount(Tile, {
    target: host,
    props: { product: firstProduct, touchMode, onpick },
  })
  flushSync()
  return host.querySelector('button[data-product-id]') as HTMLElement
}

function mountGrid(
  onpick: (product: Product) => void,
  touchMode = true,
): {
  scroller: HTMLElement
  tiles: HTMLElement[]
} {
  host = document.createElement('div')
  document.body.appendChild(host)
  component = mount(Grid, {
    target: host,
    props: { products, touchMode, onpick },
  })
  flushSync()
  return {
    scroller: host.querySelector('.grid-scroll') as HTMLElement,
    tiles: [...host.querySelectorAll<HTMLElement>('button[data-product-id]')],
  }
}

describe('mode souris par défaut (ui.touch_mode = false)', () => {
  it('déclenche la tuile sur click sans poser la classe .touch ni le glisser-défiler', () => {
    const picked: Product[] = []
    const { scroller, tiles } = mountGrid((p) => picked.push(p), false)
    const tile = tiles[0] as HTMLElement

    expect(scroller.classList.contains('touch')).toBe(false)

    // pointerdown seul ne déclenche rien, mais un click après déplacement reste accepté en mode souris.
    scroller.scrollTop = 10
    tile.dispatchEvent(pointer('pointerdown', { pointerType: 'mouse', clientY: 200 }))
    expect(picked).toHaveLength(0)

    window.dispatchEvent(pointer('pointermove', { pointerType: 'mouse', clientY: 140 }))
    expect(scroller.scrollTop).toBe(10)

    window.dispatchEvent(pointer('pointerup', { pointerType: 'mouse', clientY: 140 }))
    tile.click()
    expect(picked).toHaveLength(1)
    expect(picked[0]?.id).toBe(firstProduct.id)
  })
})

describe('garde tactile des tuiles (ui.touch_mode = true)', () => {
  it('ne déclenche jamais la sélection sur le seul pointerdown', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown'))
    expect(picked).toHaveLength(0)
  })

  it('sélectionne une fois sur un toucher franc, y compris avec un léger jeu du doigt ≤ 15 px', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { clientX: 100, clientY: 200 }))
    tile.dispatchEvent(pointer('pointermove', { clientX: 106, clientY: 208 }))
    tile.dispatchEvent(pointer('pointerup', { clientX: 106, clientY: 208 }))
    tile.click()

    expect(picked).toHaveLength(1)
    expect(picked[0]?.id).toBe(firstProduct.id)
  })

  it('n’imprime pas sur un swipe annulé par pointercancel, même suivi d’un click parasite, puis accepte le toucher suivant', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { pointerId: 1, clientY: 200 }))
    tile.dispatchEvent(pointer('pointermove', { pointerId: 1, clientY: 160 }))
    tile.dispatchEvent(pointer('pointercancel', { pointerId: 1, clientY: 160 }))
    tile.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))

    expect(picked).toHaveLength(0)

    tile.dispatchEvent(pointer('pointerdown', { pointerId: 2, clientY: 200 }))
    tile.dispatchEvent(pointer('pointerup', { pointerId: 2, clientY: 200 }))
    tile.click()

    expect(picked).toHaveLength(1)
    expect(picked[0]?.id).toBe(firstProduct.id)
  })

  it('refuse le click après un glissement > TAP_SLOP_PX sans pointercancel (bord de liste ou glissement latéral)', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { clientX: 100, clientY: 200 }))
    tile.dispatchEvent(pointer('pointermove', { clientX: 100 + TAP_SLOP_PX + 25, clientY: 200 }))
    tile.dispatchEvent(pointer('pointerup', { clientX: 100 + TAP_SLOP_PX + 25, clientY: 200 }))
    tile.click()

    expect(picked).toHaveLength(0)
  })

  it('refuse le click si le pointeur saute au-delà du seuil directement entre pointerdown et pointerup', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { clientX: 100, clientY: 200 }))
    tile.dispatchEvent(pointer('pointerup', { clientX: 100, clientY: 200 - (TAP_SLOP_PX + 10) }))
    tile.click()

    expect(picked).toHaveLength(0)
  })

  it('refuse le click si le conteneur .grid-scroll a défilé pendant le geste', () => {
    const picked: Product[] = []
    const { scroller, tiles } = mountGrid((p) => picked.push(p), true)
    const tile = tiles[0] as HTMLElement

    expect(scroller.classList.contains('touch')).toBe(true)

    scroller.scrollTop = 20
    tile.dispatchEvent(pointer('pointerdown', { clientY: 200 }))
    scroller.scrollTop = 25
    tile.dispatchEvent(pointer('pointerup', { clientY: 200 }))
    tile.click()

    expect(picked).toHaveLength(0)
  })

  it('refuse le click lors d’un geste multi-doigts (isPrimary: false)', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { pointerId: 1, isPrimary: true }))
    tile.dispatchEvent(pointer('pointerdown', { pointerId: 2, isPrimary: false }))
    tile.dispatchEvent(pointer('pointerup', { pointerId: 1, isPrimary: true }))
    tile.click()

    expect(picked).toHaveLength(0)
  })

  it('ignore un bouton souris secondaire sans perturber un toucher principal en cours', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { pointerType: 'mouse', button: 2 }))
    expect(picked).toHaveLength(0)

    tile.dispatchEvent(pointer('pointerdown', { pointerId: 1, isPrimary: true, button: 0 }))
    tile.dispatchEvent(pointer('pointerdown', { pointerId: 3, pointerType: 'mouse', button: 2 }))
    tile.dispatchEvent(pointer('pointerup', { pointerId: 1, isPrimary: true, button: 0 }))
    tile.click()

    expect(picked).toHaveLength(1)
  })

  it('laisse fonctionner l’activation au clavier juste après un swipe annulé sur la même tuile', () => {
    const picked: Product[] = []
    const tile = mountTile((p) => picked.push(p), true)

    tile.dispatchEvent(pointer('pointerdown', { pointerId: 1, clientY: 200 }))
    tile.dispatchEvent(pointer('pointermove', { pointerId: 1, clientY: 140 }))
    tile.dispatchEvent(pointer('pointercancel', { pointerId: 1, clientY: 140 }))

    tile.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    tile.click()

    expect(picked).toHaveLength(1)

    tile.dispatchEvent(pointer('pointerdown', { pointerId: 2, clientY: 200 }))
    tile.dispatchEvent(pointer('pointercancel', { pointerId: 2, clientY: 150 }))

    tile.dispatchEvent(new KeyboardEvent('keydown', { key: ' ', bubbles: true }))
    tile.click()

    expect(picked).toHaveLength(2)
  })
})

describe('défilement par glisser souris (attachDragScroll)', () => {
  it('fait défiler .grid-scroll sur un glisser souris et bloque le click consécutif sans bloquer le toucher suivant', async () => {
    const picked: Product[] = []
    const { scroller, tiles } = mountGrid((p) => picked.push(p), true)
    const tile0 = tiles[0] as HTMLElement
    const tile1 = tiles[1] as HTMLElement

    scroller.scrollTop = 10
    tile0.dispatchEvent(
      pointer('pointerdown', { pointerType: 'mouse', pointerId: 5, clientX: 100, clientY: 200 }),
    )
    window.dispatchEvent(
      pointer('pointermove', { pointerType: 'mouse', pointerId: 5, clientX: 100, clientY: 150 }),
    )
    expect(scroller.scrollTop).toBe(60)

    window.dispatchEvent(
      pointer('pointerup', { pointerType: 'mouse', pointerId: 5, clientX: 100, clientY: 150 }),
    )
    tile0.click()
    expect(picked).toHaveLength(0)

    // Un second glisser qui se termine sur un autre élément (aucun événement click émis)
    // ne doit avaler ni un clic immédiat suivant ni un clic au tour suivant.
    tile0.dispatchEvent(
      pointer('pointerdown', { pointerType: 'mouse', pointerId: 6, clientX: 100, clientY: 200 }),
    )
    window.dispatchEvent(
      pointer('pointermove', { pointerType: 'mouse', pointerId: 6, clientX: 100, clientY: 140 }),
    )
    window.dispatchEvent(
      pointer('pointerup', { pointerType: 'mouse', pointerId: 6, clientX: 100, clientY: 140 }),
    )

    tile1.dispatchEvent(
      pointer('pointerdown', { pointerType: 'mouse', pointerId: 7, clientX: 250, clientY: 200 }),
    )
    tile1.dispatchEvent(
      pointer('pointerup', { pointerType: 'mouse', pointerId: 7, clientX: 250, clientY: 200 }),
    )
    tile1.click()
    expect(picked).toHaveLength(1)
    expect(picked[0]?.id).toBe(secondProduct.id)

    // Et après expiration du timer de nettoyage, un nouveau clic aboutit également.
    tile0.dispatchEvent(
      pointer('pointerdown', { pointerType: 'mouse', pointerId: 8, clientX: 100, clientY: 200 }),
    )
    window.dispatchEvent(
      pointer('pointermove', { pointerType: 'mouse', pointerId: 8, clientX: 100, clientY: 140 }),
    )
    window.dispatchEvent(
      pointer('pointerup', { pointerType: 'mouse', pointerId: 8, clientX: 100, clientY: 140 }),
    )
    await new Promise((resolve) => setTimeout(resolve, 0))
    tile1.dispatchEvent(
      pointer('pointerdown', { pointerType: 'mouse', pointerId: 9, clientX: 250, clientY: 200 }),
    )
    tile1.dispatchEvent(
      pointer('pointerup', { pointerType: 'mouse', pointerId: 9, clientX: 250, clientY: 200 }),
    )
    tile1.click()
    expect(picked).toHaveLength(2)
  })

  it('n’intervient jamais sur pointerType: touch (laisse le défilement natif intact)', () => {
    const picked: Product[] = []
    const { scroller, tiles } = mountGrid((p) => picked.push(p), true)
    const tile = tiles[0] as HTMLElement

    scroller.scrollTop = 10
    tile.dispatchEvent(pointer('pointerdown', { pointerType: 'touch', pointerId: 1, clientY: 200 }))
    window.dispatchEvent(
      pointer('pointermove', { pointerType: 'touch', pointerId: 1, clientY: 140 }),
    )
    expect(scroller.scrollTop).toBe(10)

    window.dispatchEvent(pointer('pointerup', { pointerType: 'touch', pointerId: 1, clientY: 140 }))
    expect(picked).toHaveLength(0)
  })

  it('ignore un pointerdown sur la barre de défilement', () => {
    const picked: Product[] = []
    const { scroller } = mountGrid((p) => picked.push(p), true)

    Object.defineProperty(scroller, 'clientWidth', { configurable: true, value: 800 })
    Object.defineProperty(scroller, 'clientHeight', { configurable: true, value: 600 })
    Object.defineProperty(scroller, 'clientLeft', { configurable: true, value: 0 })
    Object.defineProperty(scroller, 'clientTop', { configurable: true, value: 0 })
    scroller.getBoundingClientRect = () =>
      ({ left: 0, top: 0, right: 820, bottom: 600, width: 820, height: 600 }) as DOMRect

    scroller.scrollTop = 10
    scroller.dispatchEvent(
      pointer('pointerdown', { pointerType: 'mouse', pointerId: 1, clientX: 805, clientY: 100 }),
    )
    window.dispatchEvent(
      pointer('pointermove', { pointerType: 'mouse', pointerId: 1, clientX: 805, clientY: 40 }),
    )
    expect(scroller.scrollTop).toBe(10)

    window.dispatchEvent(
      pointer('pointerup', { pointerType: 'mouse', pointerId: 1, clientX: 805, clientY: 40 }),
    )
  })
})

describe('clavier virtuel AZERTY intégré (SearchPanel)', () => {
  function mountPanel(
    query: string,
    matches: number,
    onquery: (q: string) => void,
    onclose: () => void,
  ): HTMLElement {
    if (component !== null) unmount(component)
    host?.remove()
    const el = document.createElement('div')
    host = el
    document.body.appendChild(el)
    component = mount(SearchPanel, {
      target: el,
      props: { query, matches, onquery, onclose },
    })
    flushSync()
    return el
  }

  function keyNamed(panel: HTMLElement, label: string): HTMLButtonElement {
    const button = [...panel.querySelectorAll<HTMLButtonElement>('button')].find(
      (b) => b.textContent?.trim() === label,
    )
    if (button === undefined) throw new Error(`touche « ${label} » introuvable`)
    return button
  }

  it('compose les lettres, l’espace et le retour arrière, affiche le compteur et ferme sur Fermer', () => {
    const updates: string[] = []
    let closed = 0

    const one = mountPanel(
      'AI',
      1,
      (q) => updates.push(q),
      () => {
        closed += 1
      },
    )

    expect(one.querySelector('.matches')?.textContent?.trim()).toBe('1 produit')

    keyNamed(one, 'L').click()
    keyNamed(one, 'Espace').click()
    one.querySelector<HTMLButtonElement>('button.wide')?.click()
    keyNamed(one, 'Fermer').click()

    expect(updates).toEqual(['AIL', 'AI ', 'A'])
    expect(closed).toBe(1)

    const zero = mountPanel(
      '',
      0,
      () => {},
      () => {},
    )
    expect(zero.querySelector('.matches')?.textContent?.trim()).toBe('0 produit')

    const many = mountPanel(
      'A',
      12,
      () => {},
      () => {},
    )
    expect(many.querySelector('.matches')?.textContent?.trim()).toBe('12 produits')
  })
})

describe('invariants source du swipe tactile', () => {
  const here = dirname(fileURLToPath(import.meta.url))
  const gridSource = readFileSync(resolve(here, '../src/components/Grid.svelte'), 'utf8')
  const tileSource = readFileSync(resolve(here, '../src/components/Tile.svelte'), 'utf8')

  it('déclare touch-action: pan-y sur .grid-scroll.touch uniquement', () => {
    expect(gridSource).toMatch(/\.grid-scroll\.touch\s*\{[^}]*touch-action:\s*pan-y;/u)
  })

  it('ne déclenche pas onpick dans onpointerdown sur Tile.svelte', () => {
    expect(tileSource).not.toMatch(/onpointerdown=\{\(\)\s*=>\s*onpick\(/u)
    expect(tileSource).toContain('onclick={onClick}')
  })
})
