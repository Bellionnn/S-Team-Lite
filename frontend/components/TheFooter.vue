
<template>
  <footer class="steam-footer">
    <div class="footer-inner">
      <div class="footer-divider"></div>

      <div class="footer-main">
        <div class="footer-brand">
          <NuxtLink to="/" class="brand-logo">
            <span class="brand-mark">D</span>
            <span>DUKAMARKET</span>
          </NuxtLink>

          <p class="brand-description">
            Your destination for discovering and exploring digital games.
          </p>
        </div>

        <div class="footer-links">
          <div class="footer-column">
            <h3>STORE</h3>
            <NuxtLink to="/">Home</NuxtLink>
            <NuxtLink to="/games">Browse Games</NuxtLink>
            <NuxtLink to="/games?sort=latest">New Releases</NuxtLink>
          </div>

          <div class="footer-column">
            <h3>ACCOUNT</h3>
            <NuxtLink to="/login">Sign In</NuxtLink>
            <NuxtLink to="/register">Create Account</NuxtLink>
          </div>

          <div class="footer-column">
            <h3>DUKAMARKET</h3>
            <span>Digital Game Store</span>
            <span>Discover New Games</span>
            <span>Explore Your Collection</span>
          </div>
        </div>
      </div>

      <div class="footer-divider"></div>

      <div class="footer-bottom">
        <p>
          © {{ currentYear }} DukaMarket. All rights reserved.
        </p>

        <p class="footer-disclaimer">
          DukaMarket is an independent digital game marketplace.
        </p>
      </div>
    </div>
  </footer>
</template>

<script setup>
const currentYear = new Date().getFullYear()
</script>

<style scoped>
.steam-footer {
  width: 100%;
  background: #171a21;
  color: #8f98a0;
  padding: 42px 24px 28px;
  font-family: Arial, Helvetica, sans-serif;
}

.footer-inner {
  max-width: 940px;
  margin: 0 auto;
}

.footer-divider {
  height: 1px;
  background: #363c44;
  margin: 0 0 28px;
}

.footer-main {
  display: flex;
  justify-content: space-between;
  gap: 48px;
  padding: 4px 0 30px;
}

.footer-brand {
  max-width: 260px;
}

.brand-logo {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  color: #c7d5e0;
  text-decoration: none;
  font-size: 19px;
  font-weight: 800;
  letter-spacing: 1px;
}

.brand-mark {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 5px;
  background: linear-gradient(135deg, #66c0f4, #1a9fff);
  color: #171a21;
  font-size: 22px;
}

.brand-description {
  margin-top: 14px;
  color: #8f98a0;
  font-size: 13px;
  line-height: 1.7;
}

.footer-links {
  display: flex;
  gap: 58px;
}

.footer-column {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 110px;
}

.footer-column h3 {
  margin-bottom: 5px;
  color: #c7d5e0;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 1px;
}

.footer-column a,
.footer-column span {
  color: #8f98a0;
  font-size: 12px;
  text-decoration: none;
  transition: color 0.2s;
}

.footer-column a:hover {
  color: #66c0f4;
}

.footer-bottom {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  color: #626b73;
  font-size: 11px;
  line-height: 1.6;
}

.footer-disclaimer {
  text-align: right;
}

@media (max-width: 700px) {
  .steam-footer {
    padding: 32px 20px 24px;
  }

  .footer-main {
    flex-direction: column;
    gap: 30px;
  }

  .footer-links {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 28px;
  }

  .footer-bottom {
    flex-direction: column;
    gap: 8px;
  }

  .footer-disclaimer {
    text-align: left;
  }
}
</style>
