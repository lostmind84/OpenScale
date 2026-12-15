import type { PageID } from './session.svelte'

/** Navigation entry rendered in the admin left rail and mirrored in the page header. */
export interface NavPage {
  id: PageID
  label: string
  lead: string
}

/** Named group in the admin left rail. */
export interface NavGroup {
  id: string
  title: string
  daily?: boolean
  pages: NavPage[]
}

const DEFAULT_PAGE: NavPage = {
  id: 'dashboard',
  label: 'État du poste',
  lead: 'Vue rapide sans mot de passe pour vérifier que tout est vert avant ou pendant le service.',
}

/** Static ordered groups of the ten administration pages shown in the left rail. */
export const GROUPS: NavGroup[] = [
  {
    id: 'daily',
    title: 'Au quotidien',
    daily: true,
    pages: [
      DEFAULT_PAGE,
      {
        id: 'troubleshooting',
        label: 'Dépannage',
        lead: 'Gestes simples en cas de souci au comptoir.',
      },
    ],
  },
  {
    id: 'shop',
    title: 'Réglages du magasin',
    pages: [
      {
        id: 'screen',
        label: 'Écran client',
        lead: 'Choisissez comment l’écran des adhérents s’affiche et réagit au comptoir.',
      },
      {
        id: 'catalog',
        label: 'Catalogue & Produits',
        lead: 'Gérez la provenance du fichier Odoo, importez un catalogue ou posez une règle sur un produit.',
      },
      {
        id: 'rules',
        label: 'Tarifs & Règles',
        lead: 'Gérez les grilles de remise et les limites de pesée. Les réglages techniques sont rangés dans Paramètres experts.',
      },
      {
        id: 'label',
        label: 'Étiquettes',
        lead: 'Vérifiez l’aperçu 40 × 25 mm, recentrez l’impression au dot près et réglez le contraste thermique.',
      },
    ],
  },
  {
    id: 'hardware',
    title: 'Matériel',
    pages: [
      {
        id: 'hardware',
        label: 'Balance & Imprimante',
        lead: 'Détectez vos appareils branchés en USB, câble série ou réseau.',
      },
    ],
  },
  {
    id: 'system',
    title: 'Système & suivi',
    pages: [
      {
        id: 'journal',
        label: 'Journal',
        lead: 'Consultez ou exportez les dernières pesées et vérifiez le journal technique.',
      },
      {
        id: 'station',
        label: 'Poste & Sauvegardes',
        lead: 'Identifiez ce poste, clonez sa configuration ou revenez à une ancienne sauvegarde.',
      },
      {
        id: 'update',
        label: 'Mise à jour',
        lead: 'Vérifiez si une version plus récente d’OpenScale est disponible et installez-la depuis cet écran.',
      },
    ],
  },
]

const PAGES_BY_ID = new Map<PageID, NavPage>(
  GROUPS.flatMap((group) => group.pages).map((page) => [page.id, page]),
)

/** Looks up the navigation metadata for an admin page id, defaulting to the dashboard. */
export function pageMeta(id: PageID): NavPage {
  return PAGES_BY_ID.get(id) ?? DEFAULT_PAGE
}
