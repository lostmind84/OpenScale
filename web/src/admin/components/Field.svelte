<script lang="ts">
  import { preferences } from '../lib/preferences.svelte'

  /**
   * A field of the configuration: its label, its value, and the why beside it.
   *
   * The path of the key is only shown when it has been asked for. The controls of §11.3
   * do name a KEY when they refuse, but it is now the refusal bar that translates it into
   * French: repeating it under every field of the screen taught something to one person
   * in a hundred, and cluttered the reading of the ninety-nine others.
   */
  interface Props {
    label: string
    path: string
    value: string
    /** Ce que ce réglage décide, en une phrase. */
    hint?: string
    /**
     * `password` masks what is typed and only ever WRITES: the service never serves a
     * password to the browser, so a field opened on its value would open empty and read
     * as a secret that had been wiped.
     */
    kind?: 'text' | 'number' | 'password'
    disabled?: boolean
    /** Le message du contrôle qui a refusé cette clé, vide quand il n'y en a pas. */
    fault?: string
    /** Les valeurs qui MARCHERAIENT, quand le contrôle les connaît (§11.3). */
    allowed?: string[]
    /**
     * Les valeurs entre lesquelles CHOISIR, quand la clé n'en accepte pas d'autres.
     *
     * Vide — le cas ordinaire — laisse le champ de saisie. Non vide, le champ devient une
     * liste déroulante : c'est ce qu'il faut quand la valeur décide de la SUITE du
     * formulaire, comme `printer.options.transport`, qui décide dans quelle clé le champ
     * d'en dessous écrit. Une faute de frappe y coûtait un poste qui n'imprime pas.
     *
     * `allowed` est autre chose et les deux cohabitent : il vient d'un REFUS et suggère,
     * là où celui-ci contraint.
     */
    choices?: { value: string; label: string }[]
    /** Optional display unit rendered beside a numeric input (e.g. "g", "€"). */
    unit?: string
    /** Optional HTML step attribute for numeric inputs (e.g. "0.01"). */
    step?: string
    onchange: (value: string) => void
  }

  const {
    label,
    path,
    value,
    hint = '',
    kind = 'text',
    disabled = false,
    fault = '',
    allowed = [],
    choices = [],
    unit = '',
    step = undefined,
    onchange,
  }: Props = $props()

  /** L'identifiant du champ, dérivé du chemin de sa clé : un `label` a besoin d'un `for`. */
  const id = $derived(`field-${path.replace(/\./gu, '-')}`)
</script>

<div class="field" class:refused={fault !== ''}>
  <label for={id}>
    <span class="name">{label}</span>
    {#if preferences.showTechnicalNames}<code>{path}</code>{/if}
  </label>
  {#if choices.length > 0}
    <!--
      La liste ne porte QUE ce que l'appelant lui donne, la valeur en cours comprise : c'est
      à lui de la faire figurer quand le poste ne la connaît pas. Un `<select>` dont la
      valeur n'est dans aucune option se rabat sur la première, et l'écran afficherait alors
      un réglage que le poste n'applique pas.
    -->
    <select {id} {value} {disabled} onchange={(event) => onchange(event.currentTarget.value)}>
      {#each choices as candidate (candidate.value)}
        <option value={candidate.value}>{candidate.label}</option>
      {/each}
    </select>
  {:else}
    <div class="input-row">
      <input
        {id}
        type={kind}
        {step}
        class:num-with-unit={kind === 'number' && unit !== ''}
        class:num-plain={kind === 'number' && unit === ''}
        {value}
        {disabled}
        list={allowed.length > 0 ? id + '-allowed' : undefined}
        oninput={(event) => onchange(event.currentTarget.value)}
      />
      {#if unit !== ''}<span class="unit">{unit}</span>{/if}
    </div>
  {/if}
  {#if allowed.length > 0}
    <datalist id={id + '-allowed'}>
      {#each allowed as candidate (candidate)}
        <option value={candidate}></option>
      {/each}
    </datalist>
  {/if}
  {#if hint !== ''}<p class="hint">{hint}</p>{/if}
  {#if fault !== ''}
    <p class="fault">
      {fault}
      {#if allowed.length > 0}<span>Valeurs acceptées : {allowed.join(', ')}.</span>{/if}
    </p>
  {/if}
</div>

<style>
  .field {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    padding: 0.625rem 0;
  }

  .field.refused {
    background: var(--fault-wash);
    margin: 0 -0.75rem;
    padding: 0.75rem;
    border-radius: var(--radius-sm);
  }

  label {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.5rem;
  }

  .name {
    font-size: 1.0625rem;
    font-weight: 700;
  }

  code {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 0.875rem;
    color: var(--ink-secondary);
    background: var(--waiting-wash);
    padding: 0.0625rem 0.375rem;
    border-radius: var(--radius-inner);
  }

  .input-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 0.75rem;
  }

  input,
  select {
    min-height: 2.75rem;
    padding: 0 0.75rem;
    font: inherit;
    font-variant-numeric: inherit;
    color: var(--ink);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }

  input:not([type='number']) {
    width: min(100%, 30rem);
  }

  input.num-with-unit {
    width: min(100%, 8.5rem);
  }

  input.num-plain {
    width: min(100%, 14rem);
  }

  select {
    width: min(100%, 30rem);
    appearance: none;
    padding-right: 2.5rem;
    background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 16 16' fill='none'%3E%3Cpath d='M4 6l4 4 4-4' stroke='%234a4740' stroke-width='1.75' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
    background-repeat: no-repeat;
    background-position: right 0.75rem center;
    cursor: pointer;
  }

  input:disabled,
  select:disabled {
    color: var(--ink-secondary);
    background-color: var(--waiting-wash);
    cursor: default;
  }

  .unit {
    font-size: 1rem;
    color: var(--ink-secondary);
  }

  .refused input,
  .refused select {
    border-left: 0.375rem solid var(--fault);
  }

  .hint,
  .fault {
    margin: 0;
    font-size: 0.9375rem;
    color: var(--ink-secondary);
  }

  .fault {
    padding: 0.375rem 0.75rem;
    background: var(--surface);
    border-left: 0.25rem solid var(--fault);
    border-radius: var(--radius-sm);
    color: var(--ink);
  }
</style>
