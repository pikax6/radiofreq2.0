/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,ts,tsx,js,jsx}'],
  theme: {
    extend: {
      fontFamily: {
        body: ['Rajdhani', 'Microsoft YaHei', 'sans-serif'],
        display: ['Orbitron', 'Rajdhani', 'sans-serif'],
      },
      colors: {
        'radio-cyan': '#18b8d8',
        'radio-sky': '#86dfff',
        'radio-ink': '#0b1f2f',
      },
      boxShadow: {
        glow: '0 0 0 1px rgba(24, 184, 216, 0.4), 0 0 22px rgba(24, 184, 216, 0.18)',
      },
    },
  },
  plugins: [],
}

