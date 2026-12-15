<script lang="ts">
  import NavIcon from './NavIcon.svelte'

  /**
   * Segmented subtab navigation separating everyday settings from expert controls.
   */
  export interface SubtabItem {
    id: string
    label: string
    expert?: boolean
    alert?: boolean
  }

  interface Props {
    label: string
    items: SubtabItem[]
    active: string
    onchange: (id: string) => void
  }

  const { label, items, active, onchange }: Props = $props()
</script>

<div class="subtabs" role="tablist" aria-label={label}>
  {#each items as item (item.id)}
    <button
      type="button"
      class="subtab"
      role="tab"
      data-subtab={item.id}
      aria-selected={active === item.id}
      onclick={() => onchange(item.id)}
    >
      {#if item.expert}<NavIcon name="gear" />{/if}
      <span>{item.label}</span>
      {#if item.alert}<span class="alert-dot" aria-label="Erreur à corriger"></span>{/if}
    </button>
  {/each}
</div>

<style>
  .subtabs {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 0.25rem;
    align-self: flex-start;
    padding: 0.25rem;
    background: var(--waiting-wash);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    max-width: 100%;
  }

  .subtab {
    min-height: 2.75rem;
    padding: 0 1rem;
    border-radius: calc(var(--radius-sm) - 2px);
    font-size: 1rem;
    font-weight: 600;
    color: var(--ink-secondary);
    background: transparent;
    display: inline-flex;
    align-items: center;
    gap: 0.4375rem;
    white-space: nowrap;
  }

  @media (hover: hover) {
    .subtab:hover {
      background: var(--surface-subtle);
      color: var(--ink);
    }
  }

  .subtab[aria-selected='true'] {
    background: var(--surface);
    color: var(--ink);
    font-weight: 700;
    box-shadow: var(--shadow-1);
  }

  .alert-dot {
    width: 0.5rem;
    height: 0.5rem;
    border-radius: 50%;
    background: var(--fault);
    flex: none;
  }
</style>
