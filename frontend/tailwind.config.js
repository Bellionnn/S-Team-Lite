/** @type {import('tailwindcss').Config} */
export default {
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
          DEFAULT: '#233a95',
          dark: '#1e3282',
          light: '#2f49b8'
        },
        accent: {
          yellow: '#fcbe00',
          green: '#00a651'
        }
      }
    },
  },
  plugins: [],
}
