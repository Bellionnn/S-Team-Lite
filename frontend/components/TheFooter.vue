<template>
  <footer class="manga-footer">
    <div class="footer-inner">
      <div class="footer-top">
        <div class="footer-brand">
          <NuxtLink to="/" class="brand-logo">
            <span class="brand-mark">GS</span>
            <span class="brand-name">
              <strong>[GS]</strong> Game Store
            </span>
          </NuxtLink>

          <p>{{ t('footer.description') }}</p>
          <div class="brand-stamp">{{ t('footer.playDiscoverRepeat') }}</div>
        </div>

        <div class="footer-links">
          <div class="footer-column">
            <h3>{{ t('footer.store') }}</h3>
            <NuxtLink to="/">{{ t('footer.home') }}</NuxtLink>
            <NuxtLink to="/games">{{ t('footer.browseGames') }}</NuxtLink>
            <NuxtLink to="/games?sort=latest">{{ t('footer.newReleases') }}</NuxtLink>
            <NuxtLink to="/games?sort=popular">{{ t('footer.popularGames') }}</NuxtLink>
          </div>

          <div class="footer-column">
            <h3>{{ t('footer.account') }}</h3>
            <template v-if="!authStore.isAuthenticated">
              <NuxtLink to="/login">{{ t('footer.signIn') }}</NuxtLink>
              <NuxtLink to="/register">{{ t('footer.createAccount') }}</NuxtLink>
            </template>
            <template v-else>
              <NuxtLink to="/wishlist">{{ t('footer.wishlist') }}</NuxtLink>
              <NuxtLink to="/game-orders">{{ t('footer.orderHistory') }}</NuxtLink>
              <NuxtLink to="/games">{{ t('footer.continueBrowsing') }}</NuxtLink>
            </template>
          </div>

          <div class="footer-column">
            <h3>{{ t('footer.support') }}</h3>
            <span>{{ t('footer.contactSupport') }} · {{ t('common.unavailable') }}</span>
          </div>

          <div class="footer-column">
            <h3>{{ t('footer.more') }}</h3>
            <NuxtLink to="/games">{{ t('footer.exploreAll') }}</NuxtLink>
            <NuxtLink to="/games?sort=latest">{{ t('footer.whatsNew') }}</NuxtLink>
            <NuxtLink to="/games?sort=popular">{{ t('footer.topGames') }}</NuxtLink>
            <NuxtLink to="/library">{{ t('footer.collection') }}</NuxtLink>
            <NuxtLink to="/game-orders">{{ t('footer.purchases') }}</NuxtLink>
          </div>
        </div>
      </div>

      <section v-if="!authStore.isAuthenticated" class="footer-cta">
        <div class="cta-copy">
          <span class="cta-kicker">{{ t('footer.nextAdventure') }}</span>
          <h2>{{ t('footer.join') }}</h2>
          <p>{{ t('footer.joinDescription') }}</p>
        </div>
        <div class="cta-actions">
          <NuxtLink to="/login" class="cta-primary">{{ t('footer.signIn') }}</NuxtLink>
          <NuxtLink to="/register" class="cta-secondary">{{ t('footer.createAccount') }}</NuxtLink>
        </div>
        <span class="cta-decoration">GO!</span>
      </section>

      <section v-else class="footer-cta">
        <div class="cta-copy">
          <span class="cta-kicker">{{ t('footer.welcome') }}</span>
          <h2>{{ t('footer.ready') }}</h2>
          <p>{{ t('footer.continue') }}</p>
        </div>
        <div class="cta-actions">
          <NuxtLink to="/games" class="cta-primary">{{ t('footer.explore') }}</NuxtLink>
          <NuxtLink to="/wishlist" class="cta-secondary">{{ t('footer.myWishlist') }}</NuxtLink>
        </div>
        <span class="cta-decoration">GO!</span>
      </section>

      <div class="footer-legal">
        <p>
          © {{ currentYear }} [GS] Game Store. {{ t('footer.rights') }}
          {{ t('footer.trademarks') }}
        </p>

        <div class="footer-legal-links">
          <NuxtLink to="/about">{{ t('footer.about') }}</NuxtLink>
          <span>/</span>
          <NuxtLink to="/games">{{ t('footer.browseGames') }}</NuxtLink>
        </div>
      </div>

      <div class="footer-bottom">
        <span>[GS] GAME STORE — {{ t('footer.digitalStore') }}</span>
        <span>{{ t('footer.discoverPlayEnjoy') }}</span>
      </div>
    </div>
  </footer>
</template>
<script setup>
import { useAuthStore } from '~/stores/auth'

// Mengambil teks sesuai bahasa aktif.
const { t } = useLanguage()

const authStore = useAuthStore()
const currentYear = new Date().getFullYear()
</script>

<style scoped>
.manga-footer {
  position: relative;
  width: 100%;
  overflow: hidden;
  padding: 48px 28px 25px;
  background: #F5F4EE;
  color: #121212;
  border-top: 4px solid #121212;
  font-family: Arial, Helvetica, sans-serif;
}

.manga-footer::before {
  position: absolute;
  top: 0;
  right: 0;
  width: 190px;
  height: 190px;
  content: "";
  opacity: 0.12;
  pointer-events: none;
  background-image: radial-gradient(#121212 1.2px, transparent 1.2px);
  background-size: 7px 7px;
  mask-image: linear-gradient(135deg, #000, transparent 75%);
}

.footer-inner {
  position: relative;
  max-width: 1180px;
  margin: 0 auto;
}

.footer-top {
  display: flex;
  justify-content: space-between;
  gap: 55px;
  padding: 8px 0 38px;
}

.footer-brand {
  flex: 0 0 245px;
}

.brand-logo {
  display: inline-flex;
  align-items: center;
  gap: 11px;
  color: #121212;
  text-decoration: none;
}

.brand-mark {
  display: grid;
  place-items: center;
  width: 43px;
  height: 43px;
  color: #fff;
  background: #DC143C;
  border: 2px solid #121212;
  box-shadow: 4px 4px 0 #121212;
  font-size: 17px;
  font-weight: 1000;
  transform: skew(-5deg);
}

.brand-name {
  font-size: 19px;
  font-weight: 900;
  letter-spacing: -0.7px;
}

.brand-name strong {
  color: #DC143C;
}

.footer-brand > p {
  max-width: 235px;
  margin: 19px 0 17px;
  color: #555;
  font-size: 13px;
  line-height: 1.8;
}

.brand-stamp {
  display: inline-block;
  padding: 7px 10px;
  color: #DC143C;
  border: 2px solid #DC143C;
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 1.4px;
  transform: rotate(-3deg);
}

.footer-links {
  display: grid;
  grid-template-columns: repeat(4, minmax(105px, 1fr));
  gap: 30px;
  flex: 1;
}

.footer-column {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
}

.footer-column h3 {
  margin: 0 0 7px;
  padding-bottom: 8px;
  color: #121212;
  border-bottom: 3px solid #DC143C;
  font-size: 12px;
  font-weight: 1000;
  letter-spacing: 1.2px;
}

.footer-column a {
  color: #555;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.5;
  text-decoration: none;
  transition: color 0.2s, transform 0.2s;
}

.footer-column a:hover,
.footer-legal-links a:hover {
  color: #DC143C;
  transform: translateX(3px);
}

.footer-cta {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 25px;
  overflow: hidden;
  margin: 5px 0 32px;
  padding: 27px 32px;
  background: #fff;
  border: 2px solid #121212;
  box-shadow: 7px 7px 0 #121212;
}

.cta-copy {
  position: relative;
  z-index: 1;
}

.cta-kicker {
  color: #DC143C;
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 2px;
}

.cta-copy h2 {
  margin: 8px 0;
  color: #121212;
  font-size: 23px;
  font-weight: 1000;
  letter-spacing: -0.7px;
}

.cta-copy p {
  margin: 0;
  color: #666;
  font-size: 12px;
  line-height: 1.6;
}

.cta-actions {
  position: relative;
  z-index: 1;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.cta-primary,
.cta-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 42px;
  padding: 0 19px;
  border: 2px solid #121212;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 0.6px;
  text-decoration: none;
  transition: transform 0.2s, box-shadow 0.2s;
}

.cta-primary {
  color: #fff;
  background: #DC143C;
  box-shadow: 3px 3px 0 #121212;
}

.cta-secondary {
  color: #121212;
  background: #F5F4EE;
}

.cta-primary:hover,
.cta-secondary:hover {
  transform: translate(-2px, -2px);
  box-shadow: 5px 5px 0 #121212;
}

.cta-decoration {
  position: absolute;
  right: 20px;
  bottom: -23px;
  color: rgba(220, 20, 60, 0.07);
  font-size: 110px;
  font-weight: 1000;
  font-style: italic;
  line-height: 1;
  transform: rotate(-12deg);
  pointer-events: none;
}

.footer-legal {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 18px;
  padding-top: 20px;
  border-top: 2px solid #121212;
  color: #666;
  font-size: 10px;
  line-height: 1.7;
}

.footer-legal p {
  margin: 0;
}

.footer-legal-links {
  display: flex;
  align-items: center;
  gap: 10px;
  white-space: nowrap;
}

.footer-legal-links a {
  color: #555;
  font-weight: 700;
  text-decoration: none;
  transition: color 0.2s;
}

.footer-bottom {
  display: flex;
  justify-content: space-between;
  gap: 15px;
  margin-top: 17px;
  color: #777;
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 1.2px;
}

@media (max-width: 900px) {
  .footer-top {
    flex-direction: column;
    gap: 35px;
  }

  .footer-links {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 22px;
  }

  .footer-brand {
    flex-basis: auto;
  }
}

@media (max-width: 650px) {
  .manga-footer {
    padding: 35px 18px 22px;
  }

  .footer-links {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    row-gap: 28px;
  }

  .footer-cta {
    align-items: flex-start;
    flex-direction: column;
    padding: 23px 20px;
  }

  .cta-copy h2 {
    font-size: 19px;
  }

  .footer-legal,
  .footer-bottom {
    align-items: flex-start;
    flex-direction: column;
  }

  .footer-legal-links {
    white-space: normal;
  }
}

@media (max-width: 380px) {
  .cta-actions {
    align-items: stretch;
    flex-direction: column;
    width: 100%;
  }
}
</style>
