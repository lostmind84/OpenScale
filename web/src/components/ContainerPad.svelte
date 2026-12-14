<script lang="ts">
  import Icon from './Icon.svelte'

  /**
   * The empty-container label confirmation bar, anchored directly below the
   * banner (§14.3, ADR-067). Shows the live gross weight in whole grams so a
   * cooperative member sees the exact value before printing a barcode-free
   * tare sticker.
   */
  interface Props {
    grossG: number
    weightAvailable: boolean
    busy?: boolean
    errorMessage?: string
    onconfirm: () => void
    oncancel: () => void
  }

  const {
    grossG,
    weightAvailable,
    busy = false,
    errorMessage = '',
    onconfirm,
    oncancel,
  }: Props = $props()

  const printable = $derived(weightAvailable && grossG > 0)
</script>

<section class="pad" aria-label="Étiquette contenant">
  <p class="value">
    <span class="label">Contenant</span>
    <span class="grams">{printable ? grossG : '—'}<span class="unit"> g</span></span>
  </p>

  {#if errorMessage !== ''}
    <p class="prompt error" role="alert">{errorMessage}</p>
  {:else}
    <p class="prompt">
      {printable
        ? 'Imprimer une étiquette pour mon contenant'
        : 'Posez votre contenant vide sur la balance'}
    </p>
  {/if}

  <div class="actions">
    <button type="button" class="key touch-target action" onclick={oncancel}>Annuler</button>
    <button
      type="button"
      class="key touch-target action confirm"
      disabled={!printable || busy}
      onclick={onconfirm}
    >
      <Icon name="check" size="1.5rem" />
      Imprimer
    </button>
  </div>
</section>

<style>
  .pad {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: 1.5rem;
    padding: 0.75rem 1.75rem;
    background: var(--surface);
    border-bottom: 1px solid var(--border);
    box-shadow: var(--shadow-1);
    z-index: 1;
    animation: drop var(--slide) var(--ease);
  }

  @keyframes drop {
    from {
      transform: translateY(-1rem);
      opacity: 0;
    }
  }

  .value {
    display: flex;
    flex-direction: column;
    flex: 0 0 auto;
    min-width: 11rem;
    margin: 0;
    padding-right: 1.5rem;
    border-right: 1px solid var(--border-soft);
  }

  .label {
    color: var(--ink-muted);
    font-size: 1rem;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .grams {
    font-size: 2.5rem;
    font-weight: 700;
    line-height: 1.1;
  }

  .unit {
    font-size: 1.5rem;
    font-weight: 400;
    color: var(--ink-muted);
  }

  .prompt {
    margin: 0;
    font-size: 1.375rem;
    font-weight: 600;
  }

  .prompt.error {
    color: var(--ink);
    background: var(--warning-wash);
    border-left: 0.375rem solid var(--warning);
    padding: 0.35rem 0.75rem;
    border-radius: 0.25rem;
    font-weight: 700;
  }

  .actions {
    display: flex;
    gap: var(--touch-gap);
    margin-left: auto;
  }

  .key {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    width: auto;
    padding: 0 1.5rem;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--surface);
    box-shadow: var(--shadow-1);
    font-size: 1.375rem;
    font-weight: 500;
  }

  .key:active {
    background: var(--bg);
  }

  .key.confirm {
    border: 2px solid var(--ready);
    background: var(--ready-wash);
    font-weight: 700;
  }

  .key:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
</style>
