/**
 * Gesture discrimination for the client product grid.
 *
 * On a touchscreen, scrolling starts with a `pointerdown` on the tile under the
 * finger. Firing selection on `pointerdown` prints a label on every swipe; these
 * helpers ensure a tile activates only on a validated tap or click, while also
 * supporting drag-to-scroll on touchscreens configured in mouse-emulation mode.
 */

/** Maximum pointer travel in CSS px that still counts as a tap. */
export const TAP_SLOP_PX = 15

/** Vertical scroller delta in CSS px tolerated during a tap. */
const SCROLL_TOLERANCE_PX = 1

/**
 * Per-tile pointer and scroll guard distinguishing a deliberate tap or click
 * from a swipe, scroll, or multi-touch gesture.
 */
export class TapGuard {
  #active = false
  #pointerId = -1
  #startX = 0
  #startY = 0
  #startScrollTop = 0
  #scroller: Element | null = null
  #suppressed = false

  /**
   * Records the start of a pointer press on a tile.
   *
   * Never calls `preventDefault()` or `setPointerCapture()`, so native browser
   * touch scrolling on the enclosing container remains undisturbed.
   *
   * @param event - pointerdown event on the tile.
   * @param scroller - enclosing scrollable grid container, if any.
   */
  onPointerDown(event: PointerEvent, scroller: Element | null): void {
    if (!event.isPrimary) {
      // A second simultaneous finger (pinch or palm) suppresses any tap on this tile.
      this.#active = true
      this.#suppressed = true
      return
    }
    if (event.button !== 0) return

    this.#active = true
    this.#pointerId = event.pointerId
    this.#startX = event.clientX
    this.#startY = event.clientY
    this.#scroller = scroller
    this.#startScrollTop = scroller?.scrollTop ?? 0
    this.#suppressed = false
  }

  /**
   * Marks the gesture as a drag once pointer travel exceeds {@link TAP_SLOP_PX}.
   *
   * @param event - pointermove event on the tile.
   */
  onPointerMove(event: PointerEvent): void {
    if (!this.#active || event.pointerId !== this.#pointerId || this.#suppressed) return
    if (this.#movedBeyondSlop(event)) {
      this.#suppressed = true
    }
  }

  /**
   * Checks both pointer travel and scroller movement when the pointer lifts.
   *
   * Re-checking on `pointerup` catches drivers that skip intermediate
   * `pointermove` events.
   *
   * @param event - pointerup event on the tile.
   */
  onPointerUp(event: PointerEvent): void {
    if (!this.#active || event.pointerId !== this.#pointerId) return
    if (this.#movedBeyondSlop(event) || this.#hasScrolled()) {
      this.#suppressed = true
    }
  }

  /**
   * Suppresses the click when the browser cancels the pointer for native scroll.
   *
   * Keeps `#active = true` so an immediate stray synthetic `click` after
   * `pointercancel` is still blocked; the next primary `pointerdown` resets it.
   *
   * @param event - pointercancel event on the tile.
   */
  onPointerCancel(event: PointerEvent): void {
    if (!this.#active || event.pointerId !== this.#pointerId) return
    this.#suppressed = true
  }

  /** Clears the current pointer tracking state. */
  reset(): void {
    this.#active = false
    this.#pointerId = -1
    this.#scroller = null
    this.#suppressed = false
  }

  /**
   * Decides whether an incoming `click` event represents a genuine tap.
   *
   * When no pointer press is active (keyboard activation or programmatic
   * `.click()`), returns `true`. Always resets state afterwards.
   *
   * @returns `true` if the tile click should pick the product.
   */
  allowClick(): boolean {
    if (!this.#active) return true
    const allowed = !this.#suppressed && !this.#hasScrolled()
    this.reset()
    return allowed
  }

  #movedBeyondSlop(event: PointerEvent): boolean {
    return Math.hypot(event.clientX - this.#startX, event.clientY - this.#startY) > TAP_SLOP_PX
  }

  #hasScrolled(): boolean {
    return (
      this.#scroller !== null &&
      Math.abs(this.#scroller.scrollTop - this.#startScrollTop) > SCROLL_TOLERANCE_PX
    )
  }
}

/**
 * Reports whether pointer coordinates fall outside the scroller's client content
 * box (for example, on its native scrollbar track or border).
 */
function isOnScrollbar(scroller: HTMLElement, clientX: number, clientY: number): boolean {
  if (scroller.clientWidth <= 0 || scroller.clientHeight <= 0) return false
  const rect = scroller.getBoundingClientRect()
  const contentLeft = rect.left + scroller.clientLeft
  const contentTop = rect.top + scroller.clientTop
  return (
    clientX < contentLeft ||
    clientX >= contentLeft + scroller.clientWidth ||
    clientY < contentTop ||
    clientY >= contentTop + scroller.clientHeight
  )
}

/**
 * Attaches vertical drag-to-scroll on `scroller` strictly for mouse pointers
 * (`pointerType === 'mouse'`).
 *
 * Industrial touchscreens configured in mouse-emulation mode emit mouse pointer
 * events and do not natively scroll `overflow-y: auto` containers on drag.
 * Native touch pointers (`pointerType === 'touch'`) are left untouched so
 * inertial browser scrolling runs unimpeded.
 *
 * @param scroller - vertical scrollable container element.
 * @returns cleanup function that detaches all event listeners and timers.
 */
export function attachDragScroll(scroller: HTMLElement): () => void {
  let tracking = false
  let pointerId = -1
  let startX = 0
  let startY = 0
  let startScrollTop = 0
  let dragging = false
  let suppressClick = false
  let suppressTimer: ReturnType<typeof setTimeout> | null = null

  function clearSuppressTimer(): void {
    if (suppressTimer !== null) {
      clearTimeout(suppressTimer)
      suppressTimer = null
    }
  }

  function stopTracking(): void {
    if (!tracking) return
    tracking = false
    pointerId = -1
    dragging = false
    window.removeEventListener('pointermove', onWindowPointerMove)
    window.removeEventListener('pointerup', onWindowPointerEnd)
    window.removeEventListener('pointercancel', onWindowPointerEnd)
    window.removeEventListener('blur', stopTracking)
  }

  function onPointerDown(event: PointerEvent): void {
    if (event.pointerType !== 'mouse' || !event.isPrimary || event.button !== 0) return
    if (isOnScrollbar(scroller, event.clientX, event.clientY)) return

    stopTracking()
    clearSuppressTimer()
    suppressClick = false

    tracking = true
    pointerId = event.pointerId
    startX = event.clientX
    startY = event.clientY
    startScrollTop = scroller.scrollTop
    dragging = false

    window.addEventListener('pointermove', onWindowPointerMove)
    window.addEventListener('pointerup', onWindowPointerEnd)
    window.addEventListener('pointercancel', onWindowPointerEnd)
    window.addEventListener('blur', stopTracking)
  }

  function onWindowPointerMove(event: PointerEvent): void {
    if (!tracking || event.pointerId !== pointerId) return
    const dx = event.clientX - startX
    const dy = event.clientY - startY
    if (!dragging && Math.hypot(dx, dy) <= TAP_SLOP_PX) return
    dragging = true
    scroller.scrollTop = startScrollTop - dy
  }

  function onWindowPointerEnd(event: PointerEvent): void {
    if (!tracking || event.pointerId !== pointerId) return
    const wasDragging = dragging
    stopTracking()
    if (wasDragging) {
      suppressClick = true
      clearSuppressTimer()
      suppressTimer = setTimeout(() => {
        suppressClick = false
        suppressTimer = null
      }, 0)
    }
  }

  function onClickCapture(event: MouseEvent): void {
    if (!suppressClick) return
    suppressClick = false
    clearSuppressTimer()
    event.preventDefault()
    event.stopPropagation()
  }

  scroller.addEventListener('pointerdown', onPointerDown)
  scroller.addEventListener('click', onClickCapture, true)

  return () => {
    stopTracking()
    clearSuppressTimer()
    suppressClick = false
    scroller.removeEventListener('pointerdown', onPointerDown)
    scroller.removeEventListener('click', onClickCapture, true)
  }
}
