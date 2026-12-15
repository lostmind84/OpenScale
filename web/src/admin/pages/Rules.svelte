<script lang="ts">
  import { fetchCatalog } from '../../lib/api'
  import Field from '../components/Field.svelte'
  import Panel from '../components/Panel.svelte'
  import SafeguardList from '../components/SafeguardList.svelte'
  import Subtabs from '../components/Subtabs.svelte'
  import TierGrid from '../components/TierGrid.svelte'
  import Toggle from '../components/Toggle.svelte'
  import WaiverList from '../components/WaiverList.svelte'
  import type { Draft } from '../lib/draft.svelte'
  import type { HealthDTO } from '../lib/dto'
  import { frenchInteger } from '../lib/format'
  import { productNameOf, type ReadState } from '../lib/read-state'
  import { frenchSeverity, labelOfCode } from '../lib/safeguards'
  import { roundingChoices, setPrimaryCode, tierChoices, tiersOf } from '../lib/tiers'

  /**
   * Pricing rules, weighing limits, rounding, barcode guardrails, and product waivers,
   * organized into three tabs so everyday pricing stays clear from expert calculation settings.
   */
  interface Props {
    draft: Draft
    health: HealthDTO
  }

  const { draft, health }: Props = $props()

  type RulesTab = 'tiers' | 'limits' | 'experts'

  let tab = $state<RulesTab>('tiers')
  let lastFaultMarker = ''

  const diagnostics = $derived(health.state.diagnostics)
  const waivers = $derived(health.decisions.filter((decision) => decision.min_weight_g !== null))
  const tiers = $derived(tiersOf(draft))
  const primaryChoices = $derived(tierChoices(tiers, draft.text('pricing.primary_code')))
  const referenceChoices = $derived(tierChoices(tiers, draft.text('pricing.reference_code')))
  const unitRoundingChoices = $derived(roundingChoices(draft.text('pricing.unit_price_rounding')))
  const amountRoundingChoices = $derived(roundingChoices(draft.text('pricing.amount_rounding')))

  const tiersAlert = $derived(
    draft.faults.some(
      (fault) =>
        fault.field.startsWith('pricing.tiers') ||
        fault.field === 'pricing.primary_code' ||
        fault.field === 'pricing.secondary_codes',
    ),
  )
  const limitsAlert = $derived(
    draft.faults.some((fault) => fault.field.startsWith('limits.')),
  )
  const expertsAlert = $derived(
    draft.faults.some(
      (fault) =>
        fault.field === 'pricing.reference_code' ||
        fault.field === 'pricing.unit_price_rounding' ||
        fault.field === 'pricing.amount_rounding' ||
        fault.field.startsWith('barcode.'),
    ),
  )

  $effect(() => {
    const marker = draft.faults.map((fault) => fault.field).join(',')
    if (marker !== '' && marker !== lastFaultMarker) {
      if (expertsAlert) tab = 'experts'
      else if (limitsAlert) tab = 'limits'
      else if (tiersAlert) tab = 'tiers'
    }
    lastFaultMarker = marker
  })

  let names = $state<Record<string, string>>({})
  let namesState = $state<ReadState>('loading')

  void loadNames()

  async function loadNames(): Promise<void> {
    try {
      const catalog = await fetchCatalog()
      names = Object.fromEntries(
        catalog.products.map((product): [string, string] => [product.id, product.name]),
      )
      namesState = 'read'
    } catch {
      namesState = 'unread'
    }
  }

  function nameOf(id: string): string {
    return productNameOf(names[id], namesState, 'Nom non lu')
  }

  const verdictCount = $derived(
    `${frenchInteger(diagnostics.length)} ` +
      `${diagnostics.length > 1 ? 'verdicts' : 'verdict'} sur les quatorze garde-fous.`,
  )
</script>

<div class="pages">
  <Subtabs
    label="Sections de Tarifs et Règles"
    items={[
      { id: 'tiers', label: 'Tarifs', alert: tiersAlert },
      { id: 'limits', label: 'Limites de pesée', alert: limitsAlert },
      { id: 'experts', label: 'Paramètres experts', expert: true, alert: expertsAlert },
    ]}
    active={tab}
    onchange={(id) => (tab = id as RulesTab)}
  />

  <div class="subpanel" hidden={tab !== 'tiers'}>
    <Panel
      title="Grille de tarifs"
      note="Un second tarif n’est pas une case à cocher : c’est une ligne de plus dans cette grille."
    >
      <TierGrid {draft} />
      <div class="field-sep">
        <Field
          label="Tarif imprimé en grand"
          path="pricing.primary_code"
          value={draft.text('pricing.primary_code')}
          choices={primaryChoices}
          hint="Le prix que le client lit en premier sur l’étiquette."
          onchange={(value) => setPrimaryCode(draft, value)}
        />
      </div>
    </Panel>
  </div>

  <div class="subpanel" hidden={tab !== 'limits'}>
    <Panel
      title="Les quatorze garde-fous, dans l’ordre d’évaluation"
      note="Le seuil se modifie ici. La sévérité ne se règle pas : elle dit si le poste refuse ou avertit, et cela ne dépend pas du magasin. Le message affiché au client n’est pas encore modifiable depuis cet écran."
    >
      <p class="fact muted">
        L’ordre compte : le premier verdict bloquant décide de ce que le client lit. Les
        garde-fous 1 à 7 portent sur l’état de la balance, c’est-à-dire le poids brut ; les
        garde-fous 8 à 14 portent sur la vente, c’est-à-dire le net. Le code en gris est
        celui du journal, celui qu’on lit au téléphone.
      </p>

      <SafeguardList {draft} />

      <h3>Ce que les garde-fous disent de la pesée en cours</h3>
      {#if diagnostics.length === 0}
        <p class="fact" data-verdicts="0">
          Aucun verdict en ce moment : ces lignes portent sur la pesée EN COURS, et le poste
          est au repos. Elles apparaissent le temps d’un cycle, quand un client pose son sac
          et touche une tuile.
        </p>
      {:else}
        <p class="fact muted" data-verdicts={String(diagnostics.length)}>{verdictCount}</p>
        <ul class="verdicts">
          {#each diagnostics as verdict (verdict.code)}
            <li data-blocking={String(verdict.blocking)}>
              <span class="what">{labelOfCode(verdict.code)}</span>
              <code class="token">{verdict.code}</code>
              <span class="detail">{frenchSeverity(verdict.severity)}</span>
              {#if verdict.message !== ''}<span class="message">« {verdict.message} »</span>{/if}
              {#if verdict.product_id !== ''}
                <span class="detail">{nameOf(verdict.product_id)}</span>
                <code class="token">{verdict.product_id}</code>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </Panel>

    <Panel
      title="Dérogations de poids minimum"
      note="En lecture ici ; elles se modifient depuis l’onglet Catalogue, là où se trouve le produit."
    >
      <WaiverList {waivers} {names} {namesState} />
    </Panel>
  </div>

  <div class="subpanel" hidden={tab !== 'experts'}>
    <div class="expert-caution">
      <strong>Réglés à l’installation du poste.</strong> Inutile d’y toucher au quotidien : ces
      paramètres touchent à l’arrondi au centime et aux sécurités bas niveau de la caisse.
    </div>

    <Panel
      title="Tarif de référence et arrondis"
      note="Paramètres de calcul alignés sur votre caisse Odoo."
    >
      <Field
        label="Tarif qui serait encodé si le code-barres portait un prix"
        path="pricing.reference_code"
        value={draft.text('pricing.reference_code')}
        choices={referenceChoices}
        hint="Le plan livré ne porte pas de prix, mais un poids ou un nombre d’unités : la caisse retrouve le prix par la référence, dans Odoo, et ne doit jamais sous-facturer."
        onchange={(value) => draft.set('pricing.reference_code', value)}
      />
      <Field
        label="Arrondi du prix unitaire dérivé"
        path="pricing.unit_price_rounding"
        value={draft.text('pricing.unit_price_rounding')}
        choices={unitRoundingChoices}
        hint="Il s’applique au prix au kilo calculé par la remise."
        onchange={(value) => draft.set('pricing.unit_price_rounding', value)}
      />
      <Field
        label="Arrondi du montant"
        path="pricing.amount_rounding"
        value={draft.text('pricing.amount_rounding')}
        choices={amountRoundingChoices}
        hint="Il s’applique au montant de l’étiquette."
        onchange={(value) => draft.set('pricing.amount_rounding', value)}
      />
      <p class="fact muted">
        Les deux arrondis sont distincts parce qu’ils tombent à des endroits différents du
        calcul : arrondir le prix au kilo puis le multiplier, ou multiplier puis arrondir, ne
        donne pas le même centime sur une étiquette. L’écart se voit au centime près sur la
        même pesée.
      </p>
    </Panel>

    <Panel
      title="Code-barres"
      note="Un seul réglage, et c’est voulu : le reste du plan de numérotation n’est pas de la configuration."
    >
      <Toggle
        path="barcode.verify_reference_check_digit"
        label="Refuser une référence dont la clé de contrôle est fausse"
        hint="Décoché, le poste recalcule une clé juste sur une référence fausse, en silence — et la caisse encaisse un autre article."
        on={draft.flag('barcode.verify_reference_check_digit')}
        onchange={(on) => draft.set('barcode.verify_reference_check_digit', on)}
      />
      <p class="fact muted">
        Le plan de numérotation n’est PAS ici, et c’est tout l’intérêt : préfixes, largeur de
        la référence, largeur de la charge utile, décimales et mode de vente sont une
        constante du binaire, indexée par préfixe et vérifiée au démarrage.
        Un champ qui change le SENS du code lu par la caisse n’est pas un réglage, c’est un
        contrat externe : il change avec une version du binaire, relue et testée, jamais
        depuis l’écran d’un poste.
      </p>
    </Panel>
  </div>
</div>

<style>
  .pages,
  .subpanel {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .subpanel[hidden] {
    display: none;
  }

  .field-sep {
    margin-top: 1rem;
    padding-top: 0.75rem;
    border-top: 1px solid var(--border-soft);
  }

  .expert-caution {
    padding: 0.875rem 1.125rem;
    background: var(--surface-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: 1rem;
    color: var(--ink-secondary);
  }

  .expert-caution strong {
    color: var(--ink);
  }

  .fact {
    margin: 0.5rem 0;
    font-size: 1rem;
  }

  .muted {
    color: var(--ink-secondary);
    font-size: 0.9375rem;
  }

  h3 {
    margin: 1.5rem 0 0.5rem;
    font-size: 1.125rem;
  }

  .verdicts {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .verdicts li {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    align-items: baseline;
    padding: 0.5rem 0;
    border-top: 1px solid var(--border-soft);
    font-size: 1rem;
  }

  .verdicts li[data-blocking='true'] {
    border-left: 0.25rem solid var(--warning);
    background: var(--warning-wash);
    padding-left: 0.625rem;
  }

  .token {
    color: var(--ink-secondary);
    font-size: 0.875rem;
  }

  .what,
  .message {
    font-weight: 700;
  }

  .detail {
    color: var(--ink-secondary);
  }
</style>
