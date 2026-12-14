<template>
  <div ref="pageRoot" class="info-page community-page">
    <canvas ref="halftoneCanvas" class="halftone-canvas" aria-hidden="true"></canvas>
    <TheHeader />

    <main class="info-main">
      <section class="info-hero community-hero">
        <div class="hero-pattern"></div>
        <div class="hero-content">
          <span class="eyebrow">[GS] GAME STORE / COMMUNITY</span>
          <h1>GAMES ARE BETTER <span>TOGETHER.</span></h1>
          <p>
            Welcome to the [GS] Game Store Community.
            Discover what other players enjoy, share your experiences,
            and find your next favorite adventure.
          </p>
          <NuxtLink to="/games" class="manga-link">EXPLORE GAMES <span>→</span></NuxtLink>
        </div>
        <div class="hero-stamp">PLAYER<br />COMMUNITY</div>
      </section>

      <section class="info-section">
        <div class="section-heading">
          <span class="eyebrow">CONNECT THROUGH GAMES</span>
          <h2>BUILT FOR PLAYERS.</h2>
          <p>Every game has a story. Every player has an experience worth sharing.</p>
        </div>

        <div class="info-cards">
          <article class="info-card">
            <span class="card-number">01</span>
            <div class="card-symbol">✦</div>
            <h3>PLAYER REVIEWS</h3>
            <p>Read opinions and ratings from players before choosing your next game.</p>
          </article>

          <article class="info-card">
            <span class="card-number">02</span>
            <div class="card-symbol">◎</div>
            <h3>DISCOVER GAMES</h3>
            <p>Explore different genres, discover new releases, and find hidden favorites.</p>
          </article>

          <article class="info-card">
            <span class="card-number">03</span>
            <div class="card-symbol">★</div>
            <h3>SHARE YOUR EXPERIENCE</h3>
            <p>Join the community by sharing your thoughts about games you have played.</p>
          </article>
        </div>
      </section>

      <section class="info-banner">
        <div>
          <span class="eyebrow">YOUR VOICE MATTERS</span>
          <h2>BE PART OF THE COMMUNITY.</h2>
          <p>Sign in and share your gaming experiences with other players.</p>
        </div>
        <NuxtLink to="/login" class="manga-link">JOIN NOW <span>→</span></NuxtLink>
      </section>
    </main>

    <TheFooter />
  </div>
</template>

<script setup>
// Referensi halaman dan canvas halftone.
const pageRoot = ref(null)
const halftoneCanvas = ref(null)

// Menggambar halftone yang muncul mengikuti gelombang kursor.
onMounted(() => {
  const root = pageRoot.value
  const canvas = halftoneCanvas.value
  const ctx = canvas?.getContext("2d")

  if (!root || !canvas || !ctx) return

  let width = 0
  let height = 0
  let dpr = 1
  let pointerX = 0
  let pointerY = 0
  let targetX = 0
  let targetY = 0
  let visibility = 0
  let pointerActive = false
  let animationFrame = 0
  let startTime = performance.now()

  const spacing = 12
  const dotRadius = 2
  const revealRadius = 190

  // Menyesuaikan canvas dengan ukuran halaman.
  const resizeCanvas = () => {
    width = root.clientWidth
    height = root.scrollHeight
    dpr = Math.min(window.devicePixelRatio || 1, 2)

    canvas.width = Math.round(width * dpr)
    canvas.height = Math.round(height * dpr)
    canvas.style.width = `${width}px`
    canvas.style.height = `${height}px`

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  }

  // Mengikuti posisi kursor.
  const handlePointerMove = (event) => {
    const rect = root.getBoundingClientRect()
    targetX = event.clientX - rect.left
    targetY = event.clientY - rect.top
    pointerActive = true
  }

  const handlePointerLeave = () => {
    pointerActive = false
  }

  // Menggambar titik dengan intensitas gelombang.
  const drawHalftone = (time) => {
    visibility += ((pointerActive ? 1 : 0) - visibility) * 0.075

    pointerX += (targetX - pointerX) * 0.16
    pointerY += (targetY - pointerY) * 0.16

    ctx.clearRect(0, 0, width, height)

    const elapsed = (time - startTime) * 0.001

    for (let y = spacing / 2; y < height; y += spacing) {
      for (let x = spacing / 2; x < width; x += spacing) {
        const dx = x - pointerX
        const dy = y - pointerY
        const distance = Math.sqrt(dx * dx + dy * dy)
        const influence = Math.max(0, 1 - distance / revealRadius)
        const wave = Math.sin(distance * 0.055 - elapsed * 3)
        const reveal = influence * (0.7 + wave * 0.3) * visibility
        const alpha = 0.025 + reveal * 0.38

        ctx.beginPath()
        ctx.arc(x, y, dotRadius, 0, Math.PI * 2)
        ctx.fillStyle = `rgba(18, 18, 18, ${alpha})`
        ctx.fill()
      }
    }

    animationFrame = requestAnimationFrame(drawHalftone)
  }

  const observer = new ResizeObserver(resizeCanvas)

  observer.observe(root)
  root.addEventListener("pointermove", handlePointerMove)
  root.addEventListener("pointerleave", handlePointerLeave)

  resizeCanvas()
  animationFrame = requestAnimationFrame(drawHalftone)

  // Membersihkan animasi ketika halaman ditinggalkan.
  onBeforeUnmount(() => {
    cancelAnimationFrame(animationFrame)
    observer.disconnect()
    root.removeEventListener("pointermove", handlePointerMove)
    root.removeEventListener("pointerleave", handlePointerLeave)
  })
})
</script>
<style scoped>
.info-page {
  position: relative;
  isolation: isolate;
  min-height: 100vh;
  color: var(--manga-ink);
  background: var(--manga-paper);
}

/* Halftone interaktif di seluruh background */
.halftone-canvas {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 0;
  width: 100%;
  pointer-events: none;
}

.info-page > :not(.halftone-canvas) {
  position: relative;
  z-index: 1;
}

.info-main {
  position: relative;
  z-index: 1;
}

.info-main {
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 48px 0 90px;
}

.info-hero {
  position: relative;
  display: flex;
  min-height: 390px;
  align-items: center;
  overflow: hidden;
  padding: 55px;
  border: 2px solid #111;
  background: #e8e8e8;
  color: #111;
  box-shadow: 8px 8px 0 #dc143c;
}

.hero-pattern {
  position: absolute;
  inset: 0 0 0 55%;
  opacity: .22;
  background-image: radial-gradient(#111 1.5px, transparent 1.5px);
  background-size: 9px 9px;
  mask-image: linear-gradient(to right, transparent, #000);
}

.hero-content {
  position: relative;
  z-index: 1;
  max-width: 720px;
}

.eyebrow {
  display: block;
  margin-bottom: 15px;
  color: #dc143c;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 2px;
}

.info-hero h1 {
  max-width: 680px;
  margin: 0;
  font-size: clamp(38px, 6vw, 66px);
  font-weight: 1000;
  line-height: .98;
  letter-spacing: -2px;
}

.info-hero h1 span {
  color: #dc143c;
}

.info-hero p {
  max-width: 570px;
  margin: 22px 0;
  color: #444;
  font-size: 15px;
  line-height: 1.8;
}

.manga-link {
  display: inline-flex;
  align-items: center;
  gap: 20px;
  padding: 14px 20px;
  border: 2px solid #111;
  background: #dc143c;
  color: white;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 1px;
  text-decoration: none;
  box-shadow: 4px 4px 0 #111;
  transition: transform .2s, box-shadow .2s;
}

.manga-link:hover {
  transform: translate(3px, 3px);
  box-shadow: 1px 1px 0 #111;
}

.hero-stamp {
  position: absolute;
  right: 35px;
  bottom: 30px;
  transform: rotate(-9deg);
  padding: 12px 17px;
  border: 3px solid #dc143c;
  color: #dc143c;
  font-size: 17px;
  font-weight: 1000;
  text-align: center;
}

.info-section {
  padding: 85px 0 65px;
}

.section-heading {
  margin-bottom: 30px;
}

.section-heading h2 {
  margin: 0;
  color: #121212;
  font-size: clamp(27px, 4vw, 38px);
  font-weight: 1000;
}

.info-banner h2 {
  margin: 0;
  color: #fff;
  font-size: clamp(27px, 4vw, 38px);
  font-weight: 1000;
}

.section-heading p,
.info-banner p {
  color: #444;
  font-size: 14px;
  line-height: 1.7;
}

.info-cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.info-card {
  position: relative;
  min-height: 220px;
  padding: 28px;
  border: 1px solid #46525d;
  background: #1b2838;
  box-shadow: 5px 5px 0 #080d12;
}

.card-number {
  color: #dc143c;
  font-size: 12px;
  font-weight: 900;
}

.card-symbol {
  margin: 20px 0 12px;
  color: #dc143c;
  font-size: 32px;
}

.info-card h3 {
  margin: 0 0 12px;
  color: #121212;
  font-size: 16px;
  font-weight: 900;
}

.info-card p {
  margin: 0;
  color: #aeb9c4;
  font-size: 13px;
  line-height: 1.7;
}

.info-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 25px;
  padding: 32px;
  border-left: 5px solid #dc143c;
  background: #1b2838;
}

.info-banner p {
  margin-bottom: 0;
}

@media (max-width: 700px) {
  .info-main {
    width: min(100% - 28px, 1200px);
    padding-top: 28px;
  }

  .info-hero {
    min-height: 390px;
    padding: 30px 24px;
  }

  .hero-stamp {
    right: 15px;
    bottom: 15px;
    font-size: 12px;
  }

  .info-cards {
    grid-template-columns: 1fr;
  }

  .info-banner {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>