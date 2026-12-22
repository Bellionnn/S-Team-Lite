const apiProxyTarget = process.env.NUXT_API_PROXY_TARGET || 'http://localhost:8080'

// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  devServer: {
    port: 3000
  },

vite: {
    server: {
      allowedHosts: [
        'overcoat-brethren-rocklike.ngrok-free.dev',
        '.ngrok-free.dev'
      ]
    }
  },

  compatibilityDate: '2024-11-01',
  devtools: { enabled: false },

  experimental: {
    appManifest: false,
    // Token global (main.css) wajib hadir sebagai stylesheet klien, bukan hanya inline SSR.
    inlineSSRStyles: false
  },

  modules: [
    '@nuxtjs/tailwindcss',
    '@pinia/nuxt',
  ],

  css: ['~/assets/css/main.css', '~/assets/css/explore.css'],

  app: {
    head: {
      title: '[GS] Game Store - Digital Games Marketplace',
      htmlAttrs: {
        lang: 'id'
      },
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: '[GS] Game Store Online Store - Discover digital games, explore new releases, and find great deals at [GS] Game Store.' },
        { name: 'theme-color', content: '#F2E8D5' }
      ],
      link: [
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }
      ],
      style: [
        { children: 'html{background:#F2E8D5}' }
      ]
    }
  },

  routeRules: {
    '/**': {
      headers: {
        'X-Content-Type-Options': 'nosniff',
        'X-Frame-Options': 'DENY',
        'Referrer-Policy': 'strict-origin-when-cross-origin',
        'X-XSS-Protection': '1; mode=block',
        'Permissions-Policy': 'geolocation=(), microphone=(), camera=()'
      }
    },
    '/api/**': {
      proxy: `${apiProxyTarget}/api/**`
    }
  },

  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || '/api'
    }
  }
})
