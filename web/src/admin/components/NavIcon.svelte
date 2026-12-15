<script lang="ts">
  import type { PageID } from '../lib/session.svelte'

  /**
   * Monochrome outline icons shared by the navigation rail and technical subtabs.
   */
  interface Props {
    name: PageID | 'gear'
  }

  const { name }: Props = $props()
</script>

<svg
  class={name === 'gear' ? 'subtab-ico' : 'nav-ico'}
  viewBox="0 0 20 20"
  fill="none"
  aria-hidden="true"
>
  {#if name === 'dashboard'}
    <circle cx="10" cy="10" r="7.25" stroke="currentColor" stroke-width="1.75" />
    <path
      d="M7 10.25l2 2 4-4.25"
      stroke="currentColor"
      stroke-width="1.75"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
  {:else if name === 'troubleshooting'}
    <path
      d="M12.5 3.5a4 4 0 0 0-3.7 5.5l-5 5a1.5 1.5 0 1 0 2.1 2.1l5-5a4 4 0 0 0 5.5-3.7l-2.3 2.3-2.1-.4-.4-2.1 2.3-2.3a4 4 0 0 0-1.4-1.4Z"
      stroke="currentColor"
      stroke-width="1.6"
      stroke-linejoin="round"
    />
  {:else if name === 'screen'}
    <rect
      x="2.5"
      y="3.5"
      width="15"
      height="10.5"
      rx="1.75"
      stroke="currentColor"
      stroke-width="1.75"
    />
    <path d="M7 17h6M10 14v3" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" />
  {:else if name === 'catalog'}
    <rect x="3" y="3" width="6" height="6" rx="1.25" stroke="currentColor" stroke-width="1.75" />
    <rect x="11" y="3" width="6" height="6" rx="1.25" stroke="currentColor" stroke-width="1.75" />
    <rect x="3" y="11" width="6" height="6" rx="1.25" stroke="currentColor" stroke-width="1.75" />
    <rect x="11" y="11" width="6" height="6" rx="1.25" stroke="currentColor" stroke-width="1.75" />
  {:else if name === 'rules'}
    <path
      d="M4 6h12M4 10h12M4 14h12"
      stroke="currentColor"
      stroke-width="1.75"
      stroke-linecap="round"
    />
    <circle
      cx="7.5"
      cy="6"
      r="1.5"
      fill="var(--surface)"
      stroke="currentColor"
      stroke-width="1.75"
    />
    <circle
      cx="13"
      cy="10"
      r="1.5"
      fill="var(--surface)"
      stroke="currentColor"
      stroke-width="1.75"
    />
    <circle
      cx="9"
      cy="14"
      r="1.5"
      fill="var(--surface)"
      stroke="currentColor"
      stroke-width="1.75"
    />
  {:else if name === 'label'}
    <path
      d="M3.5 5.5A1.5 1.5 0 0 1 5 4h5.4a1.5 1.5 0 0 1 1.06.44l5.1 5.1a1.5 1.5 0 0 1 0 2.12l-4.9 4.9a1.5 1.5 0 0 1-2.12 0l-5.1-5.1A1.5 1.5 0 0 1 3.5 10.4V5.5Z"
      stroke="currentColor"
      stroke-width="1.75"
    />
    <circle cx="7" cy="7.5" r="1" fill="currentColor" />
  {:else if name === 'hardware'}
    <path d="M5.5 7V3.5h9V7" stroke="currentColor" stroke-width="1.75" stroke-linejoin="round" />
    <rect x="3" y="7" width="14" height="6.5" rx="1.5" stroke="currentColor" stroke-width="1.75" />
    <path d="M6 12v4.5h8V12" stroke="currentColor" stroke-width="1.75" stroke-linejoin="round" />
  {:else if name === 'journal'}
    <rect x="4" y="3" width="12" height="14" rx="1.5" stroke="currentColor" stroke-width="1.75" />
    <path
      d="M7 7h6M7 10.25h6M7 13.5h4"
      stroke="currentColor"
      stroke-width="1.75"
      stroke-linecap="round"
    />
  {:else if name === 'station'}
    <rect x="4" y="3" width="12" height="5.5" rx="1.25" stroke="currentColor" stroke-width="1.75" />
    <rect
      x="4"
      y="11.5"
      width="12"
      height="5.5"
      rx="1.25"
      stroke="currentColor"
      stroke-width="1.75"
    />
    <circle cx="7" cy="5.75" r="0.9" fill="currentColor" />
    <circle cx="7" cy="14.25" r="0.9" fill="currentColor" />
  {:else if name === 'update'}
    <path
      d="M10 14V4m0 0L6.5 7.5M10 4l3.5 3.5"
      stroke="currentColor"
      stroke-width="1.75"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
    <path d="M4 15.5h12" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" />
  {:else}
    <circle cx="10" cy="10" r="2.75" stroke="currentColor" stroke-width="1.75" />
    <path
      d="M10 2.75v1.5M10 15.75v1.5M3.72 6.38l1.3.75M14.98 12.88l1.3.75M3.72 13.62l1.3-.75M14.98 7.12l1.3-.75"
      stroke="currentColor"
      stroke-width="1.75"
      stroke-linecap="round"
    />
  {/if}
</svg>

<style>
  .nav-ico {
    width: 1.125rem;
    height: 1.125rem;
    flex: none;
  }

  .subtab-ico {
    width: 1rem;
    height: 1rem;
    flex: none;
  }
</style>
