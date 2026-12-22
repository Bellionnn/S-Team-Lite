// Shared-element FLIP transition: mencatat posisi gambar kartu game sebelum
// navigasi ke halaman detail, lalu memutar morph klon gambar menuju hero detail.
// Hanya memakai transform/opacity via Web Animations API; tidak menunggu
// View Transitions API dan menghormati prefers-reduced-motion.

interface MorphRect {
  top: number
  left: number
  width: number
  height: number
}

interface PendingMorph {
  slug: string
  rect: MorphRect
  src: string
  at: number
}

const MORPH_TTL_MS = 8000

let pendingMorph: PendingMorph | null = null
let activeCleanup: (() => void) | null = null

const isPlainLeftClick = (event: MouseEvent) =>
  event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey

const prefersReducedMotion = () =>
  typeof window !== 'undefined' &&
  typeof window.matchMedia === 'function' &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches

export const useSharedGameTransition = () => {
  const rememberGameCardMorph = (slug: string, image: Element | null, event?: MouseEvent) => {
    if (!import.meta.client || !slug || !image) return
    if (event && !isPlainLeftClick(event)) return
    const rect = image.getBoundingClientRect()
    if (rect.width < 1 || rect.height < 1) return
    const source = image as HTMLImageElement
    pendingMorph = {
      slug,
      rect: {
        top: rect.top,
        left: rect.left,
        width: rect.width,
        height: rect.height
      },
      src: source.currentSrc || source.src || '',
      at: Date.now()
    }
  }

  const clearSharedGameMorph = () => {
    if (activeCleanup) {
      activeCleanup()
      activeCleanup = null
    }
  }

  const playSharedGameMorph = (slug: string, target: Element | null) => {
    if (!import.meta.client || !slug || !target) return
    const pending = pendingMorph
    if (!pending || pending.slug !== slug) return
    pendingMorph = null

    if (prefersReducedMotion() || Date.now() - pending.at > MORPH_TTL_MS) return

    const targetRect = target.getBoundingClientRect()
    if (targetRect.width < 1 || targetRect.height < 1) return

    clearSharedGameMorph()

    const source = pending.rect
    const scaleX = targetRect.width / source.width
    const scaleY = targetRect.height / source.height
    const dx = targetRect.left - source.left
    const dy = targetRect.top - source.top

    if (!Number.isFinite(scaleX) || !Number.isFinite(scaleY)) return
    if (Math.abs(dx) < 2 && Math.abs(dy) < 2 && Math.abs(scaleX - 1) < 0.02) return

    const clone = document.createElement('img')
    clone.src = pending.src || (target as HTMLImageElement).currentSrc || (target as HTMLImageElement).src || ''
    clone.alt = ''
    clone.setAttribute('aria-hidden', 'true')
    Object.assign(clone.style, {
      position: 'fixed',
      top: `${source.top}px`,
      left: `${source.left}px`,
      width: `${source.width}px`,
      height: `${source.height}px`,
      transformOrigin: 'top left',
      objectFit: 'cover',
      borderRadius: '14px',
      pointerEvents: 'none',
      zIndex: '9998',
      willChange: 'transform, opacity',
      boxShadow: '0 18px 40px rgba(42, 43, 46, 0.18)'
    })
    document.body.appendChild(clone)

    let targetAnimation: Animation | null = null
    try {
      targetAnimation = target.animate(
        [
          { opacity: 0 },
          { opacity: 1 }
        ],
        {
          duration: 220,
          delay: 150,
          easing: 'ease-out',
          fill: 'both'
        }
      )
    } catch {
      targetAnimation = null
    }

    let cloneAnimation: Animation | null = null
    let finished = false
    const finish = () => {
      if (finished) return
      finished = true
      cloneAnimation?.cancel()
      clone.remove()
      try {
        targetAnimation?.cancel()
      } catch {}
      if (activeCleanup === cleanup) activeCleanup = null
    }
    const cleanup = () => finish()
    activeCleanup = cleanup

    try {
      cloneAnimation = clone.animate(
        [
          { transform: 'translate(0px, 0px) scale(1, 1)', opacity: 1, borderRadius: '14px' },
          {
            transform: `translate(${dx}px, ${dy}px) scale(${scaleX}, ${scaleY})`,
            opacity: 1,
            borderRadius: '0px'
          }
        ],
        {
          duration: 380,
          easing: 'cubic-bezier(0.22, 1, 0.36, 1)',
          fill: 'forwards'
        }
      )
      cloneAnimation.addEventListener('finish', finish)
      cloneAnimation.addEventListener('cancel', finish)
    } catch {
      finish()
    }
  }

  return {
    rememberGameCardMorph,
    playSharedGameMorph,
    clearSharedGameMorph
  }
}
