<script lang="ts">
  import { onMount } from 'svelte'
  import { Draft } from './lib/draft.svelte'
  import { blockLabelOf, labelOf } from './lib/fields'
  import { GROUPS, pageMeta } from './lib/navigation'
  import { preferences } from './lib/preferences.svelte'
  import { Admin, needsPassword, type PageID } from './lib/session.svelte'
  import Act from './components/Act.svelte'
  import NavIcon from './components/NavIcon.svelte'
  import PasswordPanel from './components/PasswordPanel.svelte'
  import Catalog from './pages/Catalog.svelte'
  import Dashboard from './pages/Dashboard.svelte'
  import Hardware from './pages/Hardware.svelte'
  import Journal from './pages/Journal.svelte'
  import Label from './pages/Label.svelte'
  import Rules from './pages/Rules.svelte'
  import Screen from './pages/Screen.svelte'
  import Station from './pages/Station.svelte'
  import Troubleshooting from './pages/Troubleshooting.svelte'
  import Update from './pages/Update.svelte'

  /**
   * Administration shell mounted over the client window.
   *
   * Two open counter pages ("Au quotidien") require no password; eight configuration and
   * history pages stay inspectable freely and prompt for credentials when saving or acting.
   */
  interface Props {
    /** Called when returning to the client weighing grid; omitted when served on /admin. */
    onclose?: () => void
  }

  const { onclose }: Props = $props()

  const admin = new Admin()
  const draft = new Draft(admin)

  let catalogTab = $state<'products' | 'import' | 'source'>('products')

  const currentPage = $derived(pageMeta(admin.page))

  const title = $derived(
    admin.health === null || admin.health.station_name === ''
      ? `Poste ${String(admin.health?.station ?? '')}`
      : admin.health.station_name,
  )

  const changedBlocks = $derived(
    (draft.pending?.changed_blocks ?? []).map((block) => blockLabelOf(block)).join(', '),
  )

  const changedBlockTokens = $derived((draft.pending?.changed_blocks ?? []).join(', '))

  const showSaveBar = $derived(
    needsPassword(admin.page) &&
      draft.config !== null &&
      (draft.dirty || draft.retired.length > 0 || draft.faults.length > 0),
  )

  onMount(() => {
    admin.start()
    return () => admin.stop()
  })

  /** Opens a page and fetches configuration lazily the first time a settings screen opens. */
  async function open(page: PageID, sub?: 'products' | 'import' | 'source'): Promise<void> {
    if (page === 'catalog') catalogTab = sub ?? 'products'
    admin.open(page)
    if (needsPassword(page) && draft.config === null) await draft.load()
  }

  /** Saves draft edits through the password gate so cancelled prompts never lose work. */
  async function save(): Promise<void> {
    const done = await admin.protect(() => draft.save())
    if (done === true) admin.notice = 'La configuration est enregistrée et appliquée.'
  }

  /** Discards unsaved local edits by reloading the active document from the station. */
  async function discard(): Promise<void> {
    await draft.load()
    admin.notice = 'Les modifications non enregistrées ont été annulées.'
  }
</script>

<div class="admin" data-admin>
  <nav class="rail" aria-label="Pages de l’administration">
    <div class="rail-head">
      <h1>Administration</h1>
      {#if admin.health !== null}
        <p class="rail-station">{title}</p>
      {/if}
    </div>

    <div class="nav-groups">
      {#each GROUPS as group, idx (group.id)}
        <section
          class="nav-section"
          class:nav-section--daily={group.daily}
          class:nav-section--separated={!group.daily && idx > 1}
          aria-labelledby={`grp-${group.id}`}
        >
          <p class="group" id={`grp-${group.id}`}>{group.title}</p>
          <ul class="nav-list">
            {#each group.pages as page (page.id)}
              <li>
                <button
                  type="button"
                  class="entry"
                  class:current={admin.page === page.id}
                  aria-current={admin.page === page.id ? 'page' : undefined}
                  onclick={() => void open(page.id)}
                >
                  <NavIcon name={page.id} />
                  <span class="nav-label">{page.label}</span>
                  {#if page.id === 'update' && admin.health !== null && admin.health.new_version !== ''}
                    <span class="nav-tag-update">{admin.health.new_version}</span>
                  {/if}
                </button>
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    </div>

    <div class="foot">
      {#if admin.health !== null}
        <p class="build">
          {admin.health.coop} · v{admin.health.version} · <code>{admin.health.config_fingerprint}</code>
        </p>
      {/if}
      <label class="technical">
        <input
          type="checkbox"
          checked={preferences.showTechnicalNames}
          onchange={() => preferences.toggleTechnicalNames()}
        />
        <span>Montrer les noms techniques</span>
      </label>
      {#if onclose !== undefined}
        <button type="button" class="back" onclick={onclose}>← Revenir à l’écran client</button>
      {/if}
    </div>
  </nav>

  <div class="body">
    {#if admin.notice !== ''}
      <p class="banner notice" data-notice>{admin.notice}</p>
    {/if}
    {#if admin.linkError !== ''}
      <p class="banner failure" data-link-failure>{admin.linkError}</p>
    {/if}
    {#if admin.actionError !== ''}
      <p class="banner failure" data-failure>{admin.actionError}</p>
    {/if}

    {#if draft.pending !== null}
      <div class="banner pending" data-pending>
        <p>
          Configuration appliquée mais NON CONFIRMÉE. Ce qui a changé : {changedBlocks}.
          {#if preferences.showTechnicalNames}<code data-blocks>{changedBlockTokens}</code>{/if}
          Le poste reviendra tout seul à la version précédente dans
          {draft.pending.seconds_left} secondes si personne ne confirme.
        </p>
        <Act
          kind="write"
          label="Tout fonctionne : confirmer"
          protected
          onrun={() => void admin.protect(() => draft.confirm())}
        />
      </div>
    {/if}

    <main class="page">
      <header class="page-header">
        <h2 class="page-title">{currentPage.label}</h2>
        <p class="page-lead">{currentPage.lead}</p>
      </header>

      {#if admin.health === null}
        <p class="waiting">Lecture de l’état du poste…</p>
      {:else if admin.page === 'dashboard'}
        <Dashboard
          health={admin.health}
          onshowrows={() => void open('catalog', 'import')}
          onshowupdate={() => void open('update')}
        />
      {:else if admin.page === 'troubleshooting'}
        <Troubleshooting {admin} health={admin.health} />
      {:else if admin.page === 'screen'}
        <Screen {draft} />
      {:else if admin.page === 'hardware'}
        <Hardware {admin} {draft} health={admin.health} />
      {:else if admin.page === 'label'}
        <Label {admin} {draft} />
      {:else if admin.page === 'rules'}
        <Rules {draft} health={admin.health} />
      {:else if admin.page === 'catalog'}
        <Catalog {admin} {draft} health={admin.health} initialTab={catalogTab} />
      {:else if admin.page === 'journal'}
        <Journal {admin} />
      {:else if admin.page === 'station'}
        <Station {admin} {draft} health={admin.health} />
      {:else if admin.page === 'update'}
        <Update {admin} />
      {/if}
    </main>

    {#if showSaveBar}
      <footer class="save-bar">
        {#if draft.retired.length > 0}
          <p class="retired">
            Ce fichier porte des réglages que cette version du poste ne connaît plus :
            {draft.retired.map((key) => labelOf(key)).join(', ')}.
            {#each draft.retired as key (key)}
              <Act kind="write" label={`retirer ${key}`} onrun={() => draft.dropRetired(key)} />
            {/each}
          </p>
        {/if}
        {#if draft.faults.length > 0}
          <ul class="faults" data-faults>
            {#each draft.faults as fault (fault.field)}
              <li>
                <strong>{labelOf(fault.field)}</strong>
                {#if preferences.showTechnicalNames}<code>{fault.field}</code>{/if}
                {fault.message}
                {#if fault.allowed !== undefined && fault.allowed.length > 0}
                  — valeurs acceptées : {fault.allowed.join(', ')}
                {/if}
              </li>
            {/each}
          </ul>
        {/if}
        <div class="save-actions">
          {#if draft.dirty}
            <Act
              kind="read"
              label="Annuler les modifications"
              disabled={admin.busy}
              onrun={() => void discard()}
            />
          {/if}
          <Act
            kind="write"
            label={draft.dirty ? 'Enregistrer la configuration' : 'Aucune modification à enregistrer'}
            protected
            disabled={!draft.dirty || admin.busy}
            onrun={() => void save()}
          />
        </div>
      </footer>
    {/if}
  </div>

  {#if admin.pending !== null}
    <PasswordPanel {admin} />
  {/if}
</div>

<style>
  .admin {
    position: fixed;
    inset: 0;
    z-index: 90;
    display: grid;
    grid-template-columns: var(--rail-width) minmax(0, 1fr);
    background: var(--bg);
    color: var(--ink);
    overflow: hidden;
  }

  .rail {
    display: flex;
    flex-direction: column;
    padding: 1rem 0.625rem 0.875rem;
    overflow-y: auto;
    min-height: 0;
    background: var(--surface);
    border-right: 1px solid var(--border);
  }

  .rail-head {
    padding: 0 0.5rem 0.5rem;
    border-bottom: 1px solid var(--border);
  }

  h1 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 700;
    letter-spacing: -0.015em;
  }

  .rail-station {
    margin: 0.1875rem 0 0;
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--ink-secondary);
  }

  .nav-groups {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 0.625rem 0 0.75rem;
  }

  .nav-section {
    display: flex;
    flex-direction: column;
  }

  .nav-section--daily {
    padding-bottom: 0.625rem;
    border-bottom: 1px solid var(--border);
  }

  .nav-section--separated {
    padding-top: 0.5rem;
    border-top: 1px solid var(--border-soft);
  }

  .group {
    margin: 0 0 0.375rem;
    padding: 0 0.5rem;
    color: var(--ink-secondary);
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .nav-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
  }

  .entry {
    width: 100%;
    min-height: 2.75rem;
    padding: 0.375rem 0.5rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    text-align: left;
    font-size: 0.9375rem;
    font-weight: 500;
    border-radius: var(--radius-sm);
    color: var(--ink);
    white-space: nowrap;
    transition:
      background-color var(--tap) var(--ease),
      color var(--tap) var(--ease);
  }

  .entry :global(.nav-ico) {
    color: var(--ink-secondary);
  }

  .nav-label {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  @media (hover: hover) {
    .entry:hover {
      background: var(--bg);
    }

    .entry:hover :global(.nav-ico) {
      color: var(--ink);
    }
  }

  .entry.current {
    background: var(--action-wash);
    color: var(--ink);
    font-weight: 700;
    box-shadow: inset 0.1875rem 0 0 0 var(--action);
  }

  .entry.current :global(.nav-ico) {
    color: var(--action);
  }

  .nav-tag-update {
    flex: none;
    font-size: 0.8125rem;
    font-weight: 700;
    color: var(--ink);
    background: var(--ready-wash);
    border: 1px solid var(--border);
    border-radius: var(--radius-pill);
    padding: 0.0625rem 0.5rem;
  }

  .foot {
    margin-top: auto;
    padding-top: 0.875rem;
    border-top: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .build {
    margin: 0;
    padding: 0 0.375rem;
    font-size: 0.8125rem;
    color: var(--ink-secondary);
  }

  .build code {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }

  .technical {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-height: 2.75rem;
    padding: 0.25rem 0.375rem;
    color: var(--ink-secondary);
    font-size: 0.9375rem;
    border-radius: var(--radius-sm);
    cursor: pointer;
  }

  .technical input {
    width: 1.25rem;
    height: 1.25rem;
    flex: 0 0 auto;
    accent-color: var(--action);
  }

  .back {
    min-height: 2.75rem;
    padding: 0.375rem 0.625rem;
    display: flex;
    align-items: center;
    font-size: 0.9375rem;
    font-weight: 600;
    color: var(--ink-secondary);
    background: var(--surface-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    text-align: left;
  }

  @media (hover: hover) {
    .back:hover {
      border-color: var(--ink-secondary);
      color: var(--ink);
    }
  }

  .body {
    display: flex;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
  }

  .page {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: clamp(1.25rem, 2.5vw, 2rem) clamp(1.25rem, 3vw, 2.5rem) 4rem;
  }

  .page :global(> *) {
    max-width: 60rem;
  }

  .page-header {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    margin-bottom: 1.5rem;
  }

  .page-title {
    margin: 0;
    font-size: 1.75rem;
    letter-spacing: -0.02em;
    line-height: 1.2;
  }

  .page-lead {
    margin: 0;
    font-size: 1.0625rem;
    color: var(--ink-secondary);
  }

  .waiting {
    margin: 0;
    font-size: 1.125rem;
    color: var(--ink-secondary);
  }

  .banner {
    flex: none;
    margin: 0;
    padding: 0.75rem clamp(1.25rem, 3vw, 2.5rem);
    font-size: 1rem;
    background: var(--surface);
    border-bottom: 1px solid var(--border);
  }

  .notice {
    border-left: 0.375rem solid var(--ready);
    background: var(--ready-wash);
  }

  .failure {
    border-left: 0.375rem solid var(--fault);
    background: var(--fault-wash);
  }

  .pending {
    display: flex;
    flex-wrap: wrap;
    gap: 1rem;
    align-items: center;
    border-left: 0.375rem solid var(--warning);
    background: var(--warning-wash);
  }

  .pending p {
    margin: 0;
    flex: 1 1 24rem;
  }

  .save-bar {
    flex: none;
    padding: 0.875rem clamp(1.25rem, 3vw, 2.5rem);
    background: var(--surface);
    border-top: 1px solid var(--border);
    box-shadow: var(--shadow-1);
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
  }

  .save-actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 0.75rem;
  }

  .retired {
    margin: 0;
    font-size: 0.9375rem;
    color: var(--ink-secondary);
  }

  .faults {
    margin: 0;
    padding: 0.5rem 0.75rem 0.5rem 1.75rem;
    background: var(--fault-wash);
    border-left: 0.25rem solid var(--fault);
    border-radius: var(--radius-sm);
    font-size: 0.9375rem;
  }
</style>
