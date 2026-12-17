// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  devServer: {
    port: 3000
  },

  vite: {
    server: {
      allowedHosts: ['overcoat-brethren-rocklike.ngrok-free.dev']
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

  css: ['~/assets/css/main.css'],

  app: {
    head: {
      title: '[GS] Game Store - Digital Games Marketplace',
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
    '/api/**': {
      proxy: 'http://localhost:8080/api/**'
    }
  },

  runtimeConfig: {
    public: {
      apiBase: '/api'
    }
  }
})
