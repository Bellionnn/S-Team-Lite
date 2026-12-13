import type { Config } from 'tailwindcss'

export default <Partial<Config>>{
  content: [
    "./components/**/*.{js,vue,ts}",
    "./layouts/**/*.vue",
    "./pages/**/*.vue",
    "./plugins/**/*.{js,ts}",
    "./app.vue",
    "./error.vue"
  ],
  theme: {
    extend: {
      colors: {
        manga: {
          paper: '#F5F4EE',
          white: '#FFFFFF',
          ink: '#121212',
          crimson: '#E60012',
          screentone: '#D8D8D8',
          gold: '#E5B52B',
        },
        duka: {
          blue: '#233a95',
          'blue-dark': '#1e3282',
          'blue-deep': '#162356',
          'blue-light': '#2f49b8',
          yellow: '#fcbe00',
          'yellow-hover': '#e0a800',
          green: '#00a651',
          dark: '#212529',
          'dark-footer': '#1a1d24',
          gray: '#64748b',
          'bg-gray': '#f8fafc',
          border: '#e2e8f0'
        },
        primary: {
          DEFAULT: '#E60012',
          dark: '#B9000E',
          light: '#FF3344'
        },
        accent: {
          yellow: '#E5B52B',
          green: '#00a651'
        }
      },
      fontFamily: {
        manga: ['Impact', 'Arial Black', 'sans-serif'],
        body: ['Arial', 'sans-serif'],
      },
      borderColor: {
        manga: '#121212',
      },
    },
  },
  plugins: [],
}