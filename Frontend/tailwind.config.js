import colors from 'tailwindcss/colors.js';

const paletteNames = [
  'slate', 'gray', 'red', 'orange', 'amber', 'yellow', 'lime', 'green', 'emerald', 'teal', 'blue', 'indigo', 'purple', 'pink',
];
const palettes = Object.fromEntries(paletteNames.map(name => [
  name,
  Object.fromEntries(Object.keys(colors[name])
    .filter(shade => /^\d+$/.test(shade))
    .map(shade => [shade, `rgb(var(--c-${name}-${shade}) / <alpha-value>)`])),
]));
const textPalettes = Object.fromEntries(paletteNames.map(name => [name,
  Object.fromEntries(Object.keys(colors[name]).filter(shade => /^\d+$/.test(shade))
    .map(shade => [shade, `rgb(var(--t-${name}-${shade}) / <alpha-value>)`])),
]));
const backgroundShades = [500,600,700,800,900,950];
const backgroundColors = Object.fromEntries(paletteNames.map(name => [name,
  Object.fromEntries(backgroundShades.map(shade => [shade, `rgb(var(--bg-${name}-${shade}) / <alpha-value>)`])),
]));
const surface = 'rgb(var(--c-surface) / <alpha-value>)';

export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {...palettes, white: surface, black: 'rgb(var(--c-black) / <alpha-value>)', raised: 'var(--raised)'},
      backgroundColor: {...backgroundColors, white: surface},
      borderColor: {white: surface},
      ringColor: {DEFAULT: '#3b82f6', white: surface},
      textColor: {...textPalettes, white: '#ffffff'},
    },
  },
  plugins: [],
};
