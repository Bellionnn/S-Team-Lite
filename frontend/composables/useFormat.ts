export const useFormat = () => {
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
    return new Intl.DateTimeFormat('id-ID', {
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
    formatRupiah,
    formatDate,
    calcDiscountPercent
  }
}
