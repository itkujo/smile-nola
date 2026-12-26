import data from '../../../../api/internal/catalog/catalog.json'

/**
 * The package builder's price list. The data is the API's own file, so the
 * total a client sees is worked out from the same prices the API charges by.
 * Edit prices in apps/api/internal/catalog/catalog.json. Prices are in cents.
 */

export type PriceType = 'fixed' | 'starting' | 'custom'

export interface AddonConfig {
  id: string
  name: string
  /** Cents per unit. null when priceType is "custom" (quoted later). */
  priceCents: number | null
  priceType: PriceType
  /** When true the UI renders a quantity stepper. */
  qty?: boolean
  /** Optional cap on the quantity stepper (e.g., LED expansion max 4). */
  qtyMax?: number
  /** Short caption rendered next to the price (e.g., "client keeps after event"). */
  note?: string
}

export interface PackageConfig {
  id: string
  name: string
  priceCents: number
  /**
   * "fixed" (default) — the price is final as published; the gold rail
   *   shows it verbatim.
   * "starting" — the package's real price is a conversation (e.g. the
   *   Concert Package, where line array / monitor / engineering all vary).
   *   The card renders "Starts at $X" and the gold rail still includes
   *   priceCents as the floor.
   */
  priceType?: 'fixed' | 'starting'
  duration?: string
  description?: string
  includes?: Array<string>
}

export type CollectionId =
  'smile' | 'visionary' | 'digital-atelier' | 'aurora' | 'resonance'

export interface CollectionConfig {
  id: CollectionId
  displayName: string
  /**
   * Plain-English subtitle rendered under the collection name on the
   * toggle chips at the top of the builder. Keeps the marketing names
   * legible to first-time visitors who don't yet know what each suite
   * is. Kept intentionally short — 1–3 words.
   */
  tagline: string
  shortDescription: string
  /** Rendering order across the builder; lower = higher on the page. */
  displayOrder: number
  rules: {
    /** Smile / Visionary: must pick exactly one base package. */
    requireOneBasePackage?: boolean
    /** Digital Atelier / Resonance: may pick one or more services as "packages". */
    allowMultiplePackages?: boolean
    /**
     * Aurora and Resonance: 200_000 cents = $2,000 project minimum,
     * evaluated against TOTAL fixed subtotal (across all collections).
     * Triggers a soft warning if not met.
     */
    projectMinimumCents?: number
    /**
     * Resonance: addons that bypass the project minimum entirely. When the
     * only Resonance items selected are exception addons (e.g. a ceremony
     * speaker) and no Resonance package is picked, the minimum warning is
     * suppressed because we genuinely want to serve the "just a speaker
     * for the outdoor ceremony" client without forcing a $2k floor.
     */
    minimumExceptionAddonIds?: Array<string>
  }
  /**
   * Heading rendered above the addon list inside this collection's section.
   * Defaults to "Add-ons" — appropriate when the items are accessories
   * (e.g. Smile's backdrops, Visionary's Travel Fee). Set to "Additional
   * Packages" on Aurora and Resonance, where the items are standalone
   * production services (LED wall, ceremony speaker) that read more like
   * packages than accessories.
   */
  addonsSectionLabel?: string
  packages: Array<PackageConfig>
  addons: Array<AddonConfig>
}

export const COLLECTIONS = data as Array<CollectionConfig>

/* ============================================================================
 * Lookup helpers — both client and server import these.
 * ========================================================================== */

const _collectionById = new Map<CollectionId, CollectionConfig>()
for (const c of COLLECTIONS) _collectionById.set(c.id, c)

export function getCollection(id: string): CollectionConfig | undefined {
  return _collectionById.get(id as CollectionId)
}

export function getPackage(
  collectionId: string,
  packageId: string,
): PackageConfig | undefined {
  return getCollection(collectionId)?.packages.find((p) => p.id === packageId)
}

export function getAddon(
  collectionId: string,
  addonId: string,
): AddonConfig | undefined {
  return getCollection(collectionId)?.addons.find((a) => a.id === addonId)
}

/** All collection ids, in display order. Useful for rendering. */
export const COLLECTION_DISPLAY_ORDER: Array<CollectionId> = [...COLLECTIONS]
  .sort((a, b) => a.displayOrder - b.displayOrder)
  .map((c) => c.id)
