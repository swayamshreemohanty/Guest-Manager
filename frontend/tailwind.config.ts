import type { Config } from 'tailwindcss'
import animate from 'tailwindcss-animate'

export default {
  darkMode: ['class'],
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    container: { center: true, padding: '1.5rem', screens: { '2xl': '1400px' } },
    extend: {
      colors: {
        maroon: { DEFAULT: '#7A1F2B', 50: '#FBEFF1', 100: '#F3D6DA', 600: '#8E2633', 700: '#7A1F2B', 800: '#5E1721', 900: '#431018' },
        gold: { DEFAULT: '#C9A227', 50: '#FBF6E4', 100: '#F3E7B8', 300: '#E0C665', 500: '#C9A227', 700: '#9A7A17' },
        ivory: { DEFAULT: '#FFF8EC', 50: '#FFFCF6', 100: '#FFF8EC', 200: '#F8EBD3' },
        marigold: { DEFAULT: '#F4A300', 100: '#FDEBC2', 500: '#F4A300', 700: '#B87900' },
        leaf: { DEFAULT: '#2F6B3A', 100: '#D9EBDC', 500: '#2F6B3A', 700: '#214C29' },
        border: 'hsl(var(--border))',
        input: 'hsl(var(--input))',
        ring: 'hsl(var(--ring))',
        background: 'hsl(var(--background))',
        foreground: 'hsl(var(--foreground))',
        primary: { DEFAULT: 'hsl(var(--primary))', foreground: 'hsl(var(--primary-foreground))' },
        secondary: { DEFAULT: 'hsl(var(--secondary))', foreground: 'hsl(var(--secondary-foreground))' },
        destructive: { DEFAULT: 'hsl(var(--destructive))', foreground: 'hsl(var(--destructive-foreground))' },
        muted: { DEFAULT: 'hsl(var(--muted))', foreground: 'hsl(var(--muted-foreground))' },
        accent: { DEFAULT: 'hsl(var(--accent))', foreground: 'hsl(var(--accent-foreground))' },
        popover: { DEFAULT: 'hsl(var(--popover))', foreground: 'hsl(var(--popover-foreground))' },
        card: { DEFAULT: 'hsl(var(--card))', foreground: 'hsl(var(--card-foreground))' },
      },
      fontFamily: {
        display: ['"Playfair Display"', 'Georgia', 'serif'],
        script: ['"Great Vibes"', 'cursive'],
        sans: ['Inter', '"Noto Sans Oriya"', 'system-ui', 'sans-serif'],
        oriya: ['"Noto Sans Oriya"', 'Inter', 'sans-serif'],
      },
      borderRadius: {
        lg: 'var(--radius)',
        md: 'calc(var(--radius) - 2px)',
        sm: 'calc(var(--radius) - 4px)',
      },
      boxShadow: {
        card: '0 1px 2px rgba(122,31,43,0.06), 0 8px 24px -12px rgba(122,31,43,0.18)',
      },
    },
  },
  plugins: [animate],
} satisfies Config
