import type { ExploreGame } from '~/types/explore'

export const EARLY_ACCESS_SLUG = 'early-access'

// Memastikan harga yang ditampilkan selalu mengikuti aturan prioritas backend:
// gratis = 0, seasonal sale aktif menang atas diskon reguler, lalu diskon reguler.
export const getEffectivePrice = (game?: ExploreGame | null): number => {
  if (!game) return 0
  if (game.is_free) return 0
  if (typeof game.effective_price === 'number' && Number.isFinite(game.effective_price)) {
    return game.effective_price
  }
  if (!game.price) return 0
  if (game.discount_price > 0 && game.discount_price < game.price) return game.discount_price
  return game.price
}

export const getBasePrice = (game?: ExploreGame | null): number => {
  if (!game) return 0
  if (game.is_free) return 0
  if (typeof game.base_price === 'number' && Number.isFinite(game.base_price)) {
    return game.base_price
  }
  return game.price
}

export const hasEffectiveDiscount = (game?: ExploreGame | null): boolean => {
  if (!game || game.is_free) return false
  const base = getBasePrice(game)
  const effective = getEffectivePrice(game)
  return base > 0 && effective < base
}

export const getDiscountPercent = (game?: ExploreGame | null): number => {
  if (!game || !hasEffectiveDiscount(game)) return 0
  const base = getBasePrice(game)
  const effective = getEffectivePrice(game)
  if (!base) return 0
  return Math.round(((base - effective) / base) * 100)
}

export const hasEarlyAccessTag = (game?: ExploreGame | null): boolean => {
  if (!game?.tags?.length) return false
  return game.tags.some(tag => {
    const slug = String(tag.slug || '').toLowerCase()
    const name = String(tag.name || '').toLowerCase()
    return slug === EARLY_ACCESS_SLUG || name === 'early access'
  })
}

export const isDemoGame = (game?: ExploreGame | null): boolean =>
  String(game?.content_type || '').toLowerCase() === 'demo'

export const getGameBadgeKind = (game?: ExploreGame | null): 'demo' | 'early-access' | '' => {
  if (!game) return ''
  if (isDemoGame(game)) return 'demo'
  if (hasEarlyAccessTag(game)) return 'early-access'
  return ''
}

export const formatGameDate = (value: string | null | undefined, locale: string): string => {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat(locale, {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    timeZone: 'UTC'
  }).format(date)
}

export const firstImage = (game?: ExploreGame | null): string => {
  if (!game) return ''
  return game.header_image_url || game.cover_image_url || ''
}

export const initialOf = (value?: string | null): string => {
  const trimmed = String(value || '').trim()
  return trimmed ? trimmed.charAt(0).toUpperCase() : '?'
}
