export const useFormat = () => {
  const { language, t } = useLanguage()
  const locale = computed(() => language.value === 'English' ? 'en-GB' : 'id-ID')
  const formatNumber = (value: number) => new Intl.NumberFormat(locale.value).format(value)
  const formatRating = (average: number, count: number) => count > 0
    ? `${Number(average).toLocaleString(locale.value, { minimumFractionDigits: 1, maximumFractionDigits: 1 })} / 5`
    : t('noUserReviews')
  const platformLabel = (platform: string) => {
    switch (platform.toLowerCase()) {
      case 'windows': return 'Windows'
      case 'mac': case 'macos': return 'macOS'
      case 'linux': return 'Linux'
      default: return platform
    }
  }
  const paymentLabel = (method: string) => {
    switch (method) {
      case 'transfer_bank': return t('gameCheckout.bankTransfer')
      case 'e_wallet': return t('gameCheckout.ewallet')
      case 'qris': return t('gameCheckout.qris')
      case 'simulated_card': return t('payment.simCard')
      case 'simulated_ewallet': return t('payment.simEwallet')
      case 'manual_transfer': return t('payment.manualTransfer')
      default: return method
    }
  }
  const gamePrice = (game?: { price: number; discount_price: number; is_free: boolean; effective_price?: number }) => {
    if (!game || game.is_free) return 0
    if (typeof game.effective_price === 'number' && Number.isFinite(game.effective_price)) return game.effective_price
    return game.discount_price > 0 && game.discount_price < game.price ? game.discount_price : game.price
  }
  const formatRupiah = (amount: number | null | undefined): string => {
    if (amount === null || amount === undefined || isNaN(amount)) return 'Rp 0'
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0
    }).format(amount)
  }

  const formatDate = (dateString: string | undefined): string => {
    if (!dateString) return '-'
    const date = new Date(dateString)
    if (Number.isNaN(date.getTime())) return '-'
    return new Intl.DateTimeFormat(locale.value, {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    }).format(date)
  }

  const calcDiscountPercent = (original: number, discount: number): number => {
    if (!original || !discount || discount >= original) return 0
    return Math.round(((original - discount) / original) * 100)
  }

  return {
    locale, formatNumber, formatRating, platformLabel, paymentLabel, gamePrice,
    formatRupiah,
    formatDate,
    calcDiscountPercent
  }
}
