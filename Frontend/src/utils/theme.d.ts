import type {Ref} from 'vue';
export type ThemeChoice = 'system' | 'light' | 'dark';
export const THEME_STORAGE_KEY: string;
export const THEME_CHOICES: ThemeChoice[];
export const themeChoice: Ref<ThemeChoice>;
export const resolvedTheme: Ref<'light' | 'dark'>;
export function normalizeTheme(value: unknown): ThemeChoice;
export function resolveTheme(choice: unknown, prefersDark?: boolean): 'light' | 'dark';
export function setTheme(choice: unknown): void;
