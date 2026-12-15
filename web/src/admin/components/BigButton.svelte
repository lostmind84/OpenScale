<script lang="ts">
  import LockBadge from './LockBadge.svelte'

  /**
   * Un des gros boutons de la page Dépannage (§14.4).
   *
   * Gros, espacés, tactiles : c'est un bénévole DEBOUT devant un poste en panne, pas un
   * administrateur assis. La hauteur est de 6rem, soit 96 px sur l'écran de référence —
   * au-delà de la cible tactile de 72 px de §14.2, parce que ces boutons se touchent
   * sans lunettes et parfois avec un sac dans l'autre main.
   */
  interface Props {
    label: string
    /**
     * What the act does to the station — the same vocabulary as {@link Act}, and the same
     * colour.
     *
     * This component keeps its own markup: two lines and 96 px of height are not what
     * `Act` draws. It borrows nothing from it but the tokens.
     */
    kind?: 'read' | 'write' | 'destructive'
    /** Ce que le bouton fait, en une phrase. Il n'y a pas de deuxième écran pour l'expliquer. */
    hint?: string
    disabled?: boolean
    /** Un bouton qui change un état du poste plutôt que de lire quelque chose. */
    engaged?: boolean
    /**
     * Vrai pendant que CE bouton travaille.
     *
     * Trois des neuf actions n'en avaient pas : on appuyait, le port s'ouvrait pendant
     * trois secondes, rien ne bougeait, et on appuyait de nouveau.
     */
    busy?: boolean
    /**
     * Vrai quand l'acte demandera le mot de passe (ADR-033).
     *
     * Dit AVANT le clic, pas après : un bénévole qui n'a pas le mot de passe doit savoir
     * lesquels de ces boutons lui sont accessibles sans aller chercher quelqu'un.
     */
    protected?: boolean
    onrun: () => void
  }

  const {
    label,
    kind = 'read',
    hint = '',
    disabled = false,
    engaged = false,
    busy = false,
    protected: guarded = false,
    onrun,
  }: Props = $props()
</script>

<button
  type="button"
  class="big touch-target {kind}"
  data-kind={kind}
  class:engaged
  class:busy
  disabled={disabled || busy}
  onclick={onrun}
>
  <span class="label">
    {label}
    {#if guarded}<LockBadge variant="guarded" />{/if}
  </span>
  {#if hint !== ''}<span class="hint">{busy ? 'En cours…' : hint}</span>{/if}
</button>

<style>
  .big {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 0.25rem;
    min-height: 6rem;
    padding: 1rem 1.25rem;
    text-align: left;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }

  .write {
    color: var(--surface);
    background: var(--action);
    border-color: var(--action);
  }

  .destructive {
    color: var(--surface);
    background: var(--danger);
    border-color: var(--danger);
  }

  /* Over a solid fill the hint keeps its contrast: --ink-secondary would vanish into it. */
  .write .hint,
  .destructive .hint {
    color: var(--surface);
    opacity: 0.92;
  }

  .big:disabled {
    opacity: 0.55;
  }

  /* Le bouton qui travaille reste LISIBLE : c'est celui qu'on regarde. */
  .big.busy {
    opacity: 1;
    border-color: var(--waiting);
    background: var(--waiting-wash);
  }

  /* The two solid fills KEEP their colour while the work runs: the pale wash of `.busy`
     under the white ink of their family would fall below 2:1. The waiting rim is enough
     to say which one is working. */
  .big.busy.write {
    background: var(--action);
  }

  .big.busy.destructive {
    background: var(--danger);
  }

  /* Un état ENGAGÉ se voit au liseré : la saisie manuelle et l'imprimante de secours sont
     des états dans lesquels le poste RESTE, et un bouton qui n'en dirait rien laisserait
     un poste en mode dégradé jusqu'au lendemain (§11.4). */
  .big.engaged {
    border-left: 0.5rem solid var(--warning);
  }

  .label {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 1.25rem;
    font-weight: 700;
  }

  .hint {
    font-size: 0.9375rem;
    color: var(--ink-secondary);
  }
</style>
