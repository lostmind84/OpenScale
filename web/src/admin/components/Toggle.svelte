<script lang="ts">
  import { preferences } from '../lib/preferences.svelte'

  /**
   * A configuration flag, drawn the same way wherever one is offered.
   *
   * `Field` has no boolean kind and should not grow one: a switch is not a box one types
   * in, and the two do not read alike. What this component exists for is that the Rules
   * page and the Catalogue page each drew their own, by hand, and the two had drifted.
   *
   * THE DRIFT WAS ON THE HINT, and merging them made a choice that is worth stating.
   * Rules wrote `{#if hint !== ''}<span class="hint">…`, the Catalogue page wrote the span
   * unconditionally. This component keeps Rules' version: `.hint` carries `flex: 1 1 20rem`,
   * so an empty span there still claims a flex track — a blank column beside a switch that
   * has nothing to explain.
   *
   * That case is NOT hypothetical, and that is what settles the choice. Of the three
   * callers, two pass a sentence — the by-unit switch of the Catalogue page and the check
   * digit of the Rules page — and the third passes none: `SafeguardList` draws the switch
   * of safeguard 3, whose whole explanation is the rule around it. Rules already fed it an
   * empty string (`{@render toggle(rule.switchPath, rule.switchLabel, '')}`), so its
   * conditional was the version that carried the case. Keeping the other one would have
   * added an empty span, and a flex track, under safeguard 3.
   *
   * A NOTE ON HOW THIS PARAGRAPH WAS WRONG BEFORE, because the mistake is easy to repeat.
   * It used to claim the drift was that "one of them showed its key even with the switch
   * off". Neither did: both pages carried the same `{#if preferences.showTechnicalNames}`.
   * The sentence had been lifted from a comment in Rules.svelte written in the PAST tense
   * about a defect already fixed — and a past-tense sentence, moved into a new file, is
   * read in the present. A comment that travels can turn false without a word of it
   * changing.
   *
   * It IS a field, so the same rule applies: the technical name sits behind « Montrer les
   * noms techniques », or it sits nowhere.
   *
   * The key travels as a NAMED property and never as a positional argument, so that it
   * reads as `path=` — the form the field index checks for, and the only thing that keeps
   * a switch from being added without its French name.
   */
  interface Props {
    /** The dotted path of the key, shown only when the technical names are asked for. */
    path: string
    label: string
    /** Ce que ce réglage décide, en une phrase. */
    hint?: string
    /** Whether the flag is on, as the draft holds it. */
    on: boolean
    onchange: (on: boolean) => void
  }

  const { path, label, hint = '', on, onchange }: Props = $props()
</script>

<label class="toggle" data-flag={path} data-on={String(on)}>
  <input
    type="checkbox"
    class="sr-only"
    checked={on}
    onchange={(event) => onchange(event.currentTarget.checked)}
  />
  <span class="toggle-head">
    <span class="toggle-title">
      <span class="toggle-label">{label}</span>
      {#if preferences.showTechnicalNames}<code>{path}</code>{/if}
    </span>
    <span class="switch-pill" aria-hidden="true">
      <span class="switch-track"><span class="switch-thumb"></span></span>
      <span class="switch-state">{on ? 'Activé' : 'Désactivé'}</span>
    </span>
  </span>
  {#if hint !== ''}<span class="hint">{hint}</span>{/if}
</label>

<style>
  .toggle {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    padding: 0.75rem 0;
    border-top: 1px solid var(--border-soft);
    cursor: pointer;
  }

  .toggle-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem 1.25rem;
  }

  .toggle-title {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.5rem;
    flex: 1 1 18rem;
  }

  .toggle-label {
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

  .switch-pill {
    display: inline-flex;
    align-items: center;
    gap: 0.625rem;
    min-height: 2.75rem;
    padding: 0.25rem 0.875rem 0.25rem 0.375rem;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--waiting-wash);
    color: var(--ink);
    font-weight: 600;
    font-size: 0.9375rem;
    flex: none;
    transition:
      background-color var(--tap) var(--ease),
      border-color var(--tap) var(--ease);
  }

  .toggle[data-on='true'] .switch-pill {
    background: var(--ready-wash);
    border-color: var(--ready);
  }

  @media (hover: hover) {
    .toggle:hover .switch-pill {
      border-color: var(--ink-secondary);
    }
  }

  input:focus-visible + .toggle-head .switch-pill {
    outline: 3px solid var(--focus);
    outline-offset: 2px;
  }

  .switch-track {
    width: 2.5rem;
    height: 1.5rem;
    border-radius: var(--radius-pill);
    background: var(--waiting);
    padding: 0.1875rem;
    display: inline-flex;
    align-items: center;
    justify-content: flex-start;
    transition: background-color var(--tap) var(--ease);
  }

  .toggle[data-on='true'] .switch-track {
    background: var(--ready);
    justify-content: flex-end;
  }

  .switch-thumb {
    width: 1.125rem;
    height: 1.125rem;
    border-radius: 50%;
    background: var(--surface);
    box-shadow: var(--shadow-1);
  }

  .hint {
    color: var(--ink-secondary);
    font-size: 0.9375rem;
    max-width: 46rem;
  }
</style>
