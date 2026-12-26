import { ref } from 'vue';

export const THEME_STORAGE_KEY = 'araneae-theme';
export const THEME_CHOICES = ['system', 'light', 'dark'];

export function normalizeTheme(value) {
  return THEME_CHOICES.includes(value) ? value : 'system';
}

export function resolveTheme(choice, prefersDark = false) {
  const normalized = normalizeTheme(choice);
  return normalized === 'system' ? (prefersDark ? 'dark' : 'light') : normalized;
}

function readStoredTheme() {
  try { return normalizeTheme(window.localStorage.getItem(THEME_STORAGE_KEY)); }
  catch { return 'system'; }
}

export const themeChoice = ref(typeof window === 'undefined' ? 'system' : readStoredTheme());
const media = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  ? window.matchMedia('(prefers-color-scheme: dark)') : null;
export const resolvedTheme = ref(resolveTheme(themeChoice.value, Boolean(media?.matches)));

function applyTheme() {
  if (typeof document === 'undefined') return;
  const resolved = resolveTheme(themeChoice.value, Boolean(media?.matches));
  resolvedTheme.value = resolved;
  const root = document.documentElement;
  root.classList.toggle('dark', resolved === 'dark');
  root.style.colorScheme = resolved;
  root.style.backgroundColor = resolved === 'dark' ? '#0f1720' : '#ffffff';
  const meta = document.querySelector('meta[name=theme-color]');
  if (meta) meta.content = resolved === 'dark' ? '#0f1720' : '#ffffff';
}

export function setTheme(choice) {
  themeChoice.value = normalizeTheme(choice);
  try { window.localStorage.setItem(THEME_STORAGE_KEY, themeChoice.value); } catch { /* storage can be blocked */ }
  applyTheme();
}

if (typeof window !== 'undefined') {
  applyTheme();
  const onSystemChange = () => { if (themeChoice.value === 'system') applyTheme(); };
  media?.addEventListener?.('change', onSystemChange);
  if (media && !media.addEventListener) media.addListener(onSystemChange);
  window.addEventListener('storage', event => {
    if (event.key !== THEME_STORAGE_KEY && event.key !== null) return;
    themeChoice.value = normalizeTheme(event.key === null ? null : event.newValue);
    applyTheme();
  });
}
