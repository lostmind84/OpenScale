<script lang="ts">
  /**
   * Compact padlock badge shown before click on password-protected controls.
   *
   * Keeps the accessible French keyword « clé » inside `.sr-only` so screen
   * readers and test assertions continue to read it while keeping buttons clean.
   */
  interface Props {
    /** Class name applied to the outer span (`key` inside Act, `guarded` inside BigButton). */
    variant?: 'key' | 'guarded'
  }

  const { variant = 'key' }: Props = $props()
</script>

<span class={variant} title="Demande le mot de passe">
  <svg
    class="lock-icon"
    viewBox="0 0 16 16"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <rect x="3" y="7" width="10" height="7" rx="1.5" />
    <path d="M5.25 7V5a2.75 2.75 0 0 1 5.5 0v2" />
  </svg>
  <span class="sr-only">clé</span>
</span>

<style>
  .key,
  .guarded {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    color: inherit;
    opacity: 0.9;
  }

  .guarded {
    margin-left: 0.125rem;
  }

  .lock-icon {
    width: 0.9375rem;
    height: 0.9375rem;
    display: block;
  }
</style>
