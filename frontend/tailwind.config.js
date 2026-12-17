/** @type {import('tailwindcss').Config} */
export default {
  content: [
    './components/**/*.{js,vue,ts}',
    './layouts/**/*.vue',
    './pages/**/*.vue',
    './plugins/**/*.{js,ts}',
    './app.vue',
    './error.vue'
  ],
  theme: {
    extend: {
      colors: {
        // Konfigurasi otoritatif yang dimuat @nuxtjs/tailwindcss (lihat
        // .nuxt/tailwind/postcss.mjs). Palet Warm Light Forest & Burgundy.
        manga: {
          paper: '#F2E8D5',
          white: '#FFF9EC',
          ink: '#2A2B2E',
          crimson: '#6B1F33',
          screentone: 'rgba(143, 191, 164, 0.22)',
          gold: '#8FBFA4',
          onAccent: '#F2E8D5',
        },
        primary: {
          DEFAULT: '#0F3D2E',
          dark: '#0A2E22',
        },
        gs: {
          forest: '#0F3D2E',
          burgundy: '#6B1F33',
          sage: '#8FBFA4',
          cream: '#F2E8D5',
          charcoal: '#2A2B2E',
          primary: '#0F3D2E',
          accent: '#6B1F33',
          secondary: '#8FBFA4',
          background: '#F2E8D5',
          surface: '#F8F1E3',
          'surface-raised': '#FFF9EC',
          'surface-muted': '#E9DEC9',
          text: '#2A2B2E',
          'text-muted': '#5A5C60',
          'text-on-accent': '#F2E8D5',
          border: 'rgba(42, 43, 46, 0.18)',
          focus: '#0F3D2E',
          success: '#2E6B4F',
          warning: '#8A6D1F',
          danger: '#6B1F33',
        }
      },
      fontFamily: {
        display: ['Impact', 'Arial Narrow', 'Arial Black', 'sans-serif'],
        heading: ['Arial Narrow', 'Impact', 'Arial Black', 'sans-serif'],
      },
      boxShadow: {
        'gs-card': '0 18px 40px rgba(42, 43, 46, 0.12)',
        'gs-pop': '2px 2px 0 #2A2B2E',
        'gs-pop-lg': '3px 3px 0 #2A2B2E',
      },
    },
  },
  plugins: [],
}
